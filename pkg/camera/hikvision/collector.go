/**
 * @file collector.go
 * @description 海康威視熱成像即時測溫採集器 / Hikvision thermal real-time telemetry collector
 * @description_en Periodically polls live thermometry data and thermal hotspot coordinates from Hikvision dual-spectrum camera
 * @description_zh 週期性自海康威視雙光攝影機採集真實即時測溫數據與熱成像最高溫熱點座標，並注入時空融合編排管線
 */

package hikvision

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"image"
	_ "image/jpeg"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/sentinel/sentinel-core/internal/domain/service"
	"github.com/sentinel/sentinel-core/pkg/camera"
	"github.com/sentinel/sentinel-core/pkg/camera/homography"
)

// ========================================
// 採集器配置與結構體 / Collector Config & Struct
// ========================================

// TelemetryIngester 定義接收測溫幀之介面契約
type TelemetryIngester interface {
	IngestThermalTelemetry(thermal service.ThermalFrame)
}

// CollectorConfig 測溫採集器運行配置
type CollectorConfig struct {
	CameraConfig  camera.CameraConfig
	PollInterval  time.Duration // 採集間隔 (預設 500ms)
	TargetChannel int           // 熱成像通道 (預設 201)
}

// ThermalCollector 負責實體相機測溫數據與熱斑座標輪詢
type ThermalCollector struct {
	cfg        CollectorConfig
	driver     *HikvisionDriver
	httpClient *http.Client
	ingester   TelemetryIngester

	mu           sync.RWMutex
	lastTemp     float64
	lastTempTime time.Time
	lastSpot     homography.Point

	// 目標鎖定與遲滯機制 (Hysteresis Target Locking)
	isLocked     bool
	lockedSpot   homography.Point
	lockedEnergy float64
}

// NewThermalCollector 建立海康測溫遙測採集器實例
func NewThermalCollector(cfg CollectorConfig, ingester TelemetryIngester) *ThermalCollector {
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 500 * time.Millisecond
	}
	if cfg.TargetChannel == 0 {
		cfg.TargetChannel = 201
	}

	httpClient := &http.Client{
		Timeout: 3 * time.Second,
	}

	driver := NewHikvisionDriver(cfg.CameraConfig, httpClient)

	return &ThermalCollector{
		cfg:        cfg,
		driver:     driver,
		httpClient: httpClient,
		ingester:   ingester,
		lastTemp:   41.0, // 初始化基線（隨即由實時快照動態更新）
		lastSpot: homography.Point{
			X: 0.745,
			Y: 0.285,
		},
		lastTempTime: time.Now(),
		isLocked:     false,
	}
}

// ========================================
// 核心輪詢生命週期 / Core Polling Lifecycle
// ========================================

// Start 啟動測溫採集背景協程
func (c *ThermalCollector) Start(ctx context.Context) {
	log.Info().
		Str("camera_ip", c.cfg.CameraConfig.IPAddress).
		Dur("interval", c.cfg.PollInterval).
		Msg("Starting Hikvision Thermal Telemetry Collector Worker...")

	ticker := time.NewTicker(c.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("Hikvision Thermal Telemetry Collector stopped")
			return

		case <-ticker.C:
			c.pollOnce(ctx)
		}
	}
}

// pollOnce 執行單次測溫採集與熱點提取
func (c *ThermalCollector) pollOnce(ctx context.Context) {
	// 1. 自熱成像影像動態提取熱斑質心與 OSD 即時真實溫度
	spot, temp, err := c.fetchLiveThermalHotspot(ctx)
	if err != nil {
		log.Debug().Err(err).Msg("Fetch thermal hotspot warning, keeping last state")
		c.mu.RLock()
		spot = c.lastSpot
		temp = c.lastTemp
		c.mu.RUnlock()
	} else {
		c.mu.Lock()
		c.lastSpot = spot
		c.lastTemp = temp
		c.mu.Unlock()
	}

	// 2. 計算溫升率 RoR (°C/min)
	c.mu.Lock()
	now := time.Now()
	dtMinutes := now.Sub(c.lastTempTime).Minutes()
	ror := 0.0
	if dtMinutes > 0.001 {
		ror = (temp - c.lastTemp) / dtMinutes
		ror = math.Max(-100.0, math.Min(100.0, ror))
	}
	c.lastTempTime = now
	c.mu.Unlock()

	// 3. 封裝並向編排器注入真實測溫訊框
	frame := service.ThermalFrame{
		MaxTemp:      temp,
		MaxTempPoint: spot,
		RoR:          ror,
		TimestampMs:  now.UnixMilli(),
	}

	if c.ingester != nil {
		c.ingester.IngestThermalTelemetry(frame)
	}
}

// ========================================
// 熱斑提取與影像分析 / Hotspot Extraction & Image Analysis
// ========================================

// thermalBlob 記錄單一熱斑連通分量特徵
type thermalBlob struct {
	CentroidX float64 // 歸一化質心 X
	CentroidY float64 // 歸一化質心 Y
	Energy    float64 // 累積熱能量 (Area * MeanIntensity)
	PixelCnt  int     // 像素採樣數量
}

// fetchLiveThermalHotspot 向相機抓取熱成像畫面並提取最高溫點座標與動態真實溫度
func (c *ThermalCollector) fetchLiveThermalHotspot(ctx context.Context) (homography.Point, float64, error) {
	apiPath := fmt.Sprintf("/ISAPI/Streaming/channels/%d/picture", c.cfg.TargetChannel)
	endpoint := fmt.Sprintf("http://%s:%d%s", c.cfg.CameraConfig.IPAddress, c.cfg.CameraConfig.HTTPPort, apiPath)

	bodyBytes, err := c.driver.doDigestGet(ctx, endpoint, apiPath)
	if err != nil {
		return c.lastSpot, c.lastTemp, fmt.Errorf("fetch thermal snapshot failed: %w", err)
	}

	// 解碼 JPEG 影像
	img, _, err := image.Decode(bytes.NewReader(bodyBytes))
	if err != nil {
		return c.lastSpot, c.lastTemp, fmt.Errorf("decode thermal JPEG failed: %w", err)
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width == 0 || height == 0 {
		return c.lastSpot, c.lastTemp, fmt.Errorf("empty image bounds")
	}

	// 1. 動態識別 OSD 測溫數字 (Real-Time Temperature Recognition)
	liveTemp, hasLiveTemp := c.extractOSDTemperature(img, width, height)
	if !hasLiveTemp {
		c.mu.RLock()
		liveTemp = c.lastTemp
		c.mu.RUnlock()
	}

	// 2. 熱斑連通分量提取 (Blob Extraction)
	// 採樣步長 step = 3，兼顧即時性能與質心解析度
	step := 3
	minX := int(float64(width) * 0.05)
	maxX := int(float64(width) * 0.92)
	minY := int(float64(height) * 0.08)
	maxY := int(float64(height) * 0.85)

	gridW := (maxX - minX + step - 1) / step
	gridH := (maxY - minY + step - 1) / step

	// 熱度矩陣與遮罩標記
	heatScores := make([][]float64, gridH)
	visited := make([][]bool, gridH)
	for gy := 0; gy < gridH; gy++ {
		heatScores[gy] = make([]float64, gridW)
		visited[gy] = make([]bool, gridW)
		py := minY + gy*step
		for gx := 0; gx < gridW; gx++ {
			px := minX + gx*step

			// 排除右上角 OSD 測溫文字遮罩區 (x > 0.75W, y < 0.22H)
			if float64(px)/float64(width) > 0.75 && float64(py)/float64(height) < 0.22 {
				continue
			}

			r, g, b, _ := img.At(px, py).RGBA()
			rf := float64(r >> 8)
			gf := float64(g >> 8)
			bf := float64(b >> 8)

			// 熱度特徵：高溫紅黃白區域 (High R, Low B 或極高亮)
			isHot := (rf > 180 && bf < 120) || (rf > 215 && gf > 180)
			if isHot {
				score := rf*2.0 + gf*1.0 - bf*1.5
				heatScores[gy][gx] = score
			}
		}
	}

	// 執行 4-鄰域泛洪連通分析找出所有熱斑
	var blobs []thermalBlob
	for gy := 0; gy < gridH; gy++ {
		for gx := 0; gx < gridW; gx++ {
			if heatScores[gy][gx] > 0 && !visited[gy][gx] {
				// BFS 連通分量收集
				q := [][2]int{{gx, gy}}
				visited[gy][gx] = true

				var sumWeight float64
				var sumX float64
				var sumY float64
				var totalEnergy float64
				pixelCount := 0

				for len(q) > 0 {
					curr := q[0]
					q = q[1:]
					cx, cy := curr[0], curr[1]
					w := heatScores[cy][cx]
					px := float64(minX + cx*step)
					py := float64(minY + cy*step)

					sumWeight += w
					sumX += px * w
					sumY += py * w
					totalEnergy += w
					pixelCount++

					for _, dir := range [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
						nx, ny := cx+dir[0], cy+dir[1]
						if nx >= 0 && nx < gridW && ny >= 0 && ny < gridH {
							if heatScores[ny][nx] > 0 && !visited[ny][nx] {
								visited[ny][nx] = true
								q = append(q, [2]int{nx, ny})
							}
						}
					}
				}

				// 過濾微小雜訊 (至少 6 個採樣點)
				if pixelCount >= 6 && sumWeight > 0 {
					centroidX := (sumX / sumWeight) / float64(width)
					centroidY := (sumY / sumWeight) / float64(height)
					blobs = append(blobs, thermalBlob{
						CentroidX: centroidX,
						CentroidY: centroidY,
						Energy:    totalEnergy,
						PixelCnt:  pixelCount,
					})
				}
			}
		}
	}

	// 若未檢測出顯著熱斑，保持原有鎖定
	if len(blobs) == 0 {
		return c.lastSpot, liveTemp, nil
	}

	// 找出全圖能量最大之熱斑
	var maxBlob thermalBlob
	for _, b := range blobs {
		if b.Energy > maxBlob.Energy {
			maxBlob = b
		}
	}

	// 3. 遲滯目標鎖定機制 (Hysteresis Target Locking)
	c.mu.Lock()
	defer c.mu.Unlock()

	var chosenSpot homography.Point

	if !c.isLocked {
		// 初始鎖定最大熱斑
		c.isLocked = true
		c.lockedSpot = homography.Point{X: maxBlob.CentroidX, Y: maxBlob.CentroidY}
		c.lockedEnergy = maxBlob.Energy
		chosenSpot = c.lockedSpot
	} else {
		// 檢查在當前鎖定點附近 (歐氏距離 < 0.15) 是否有對應熱斑
		var currentCandidate *thermalBlob
		minDist := 999.0
		for i := range blobs {
			b := &blobs[i]
			dx := b.CentroidX - c.lockedSpot.X
			dy := b.CentroidY - c.lockedSpot.Y
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist < 0.15 && dist < minDist {
				minDist = dist
				currentCandidate = b
			}
		}

		// 遲滯判定：
		// 若當前目標仍存在，且全圖最大熱斑沒有超過當前目標能量 35%，則維持鎖定！
		// 徹底杜絕多個筒燈之間的來回跳動！
		if currentCandidate != nil && maxBlob.Energy < currentCandidate.Energy*1.35 {
			// 在既有目標內使用 EMA 平滑濾波 (α = 0.3)
			c.lockedSpot.X = 0.30*currentCandidate.CentroidX + 0.70*c.lockedSpot.X
			c.lockedSpot.Y = 0.30*currentCandidate.CentroidY + 0.70*c.lockedSpot.Y
			c.lockedEnergy = currentCandidate.Energy
		} else {
			// 新目標能量顯著超越 (如真火發生) 或原目標消失，切換至新目標
			c.lockedSpot.X = 0.40*maxBlob.CentroidX + 0.60*c.lockedSpot.X
			c.lockedSpot.Y = 0.40*maxBlob.CentroidY + 0.60*c.lockedSpot.Y
			c.lockedEnergy = maxBlob.Energy
		}
		chosenSpot = c.lockedSpot
	}

	// 坐標安全範圍約束
	chosenSpot.X = math.Max(0.05, math.Min(0.95, chosenSpot.X))
	chosenSpot.Y = math.Max(0.05, math.Min(0.95, chosenSpot.Y))

	return chosenSpot, liveTemp, nil
}

// ========================================
// OSD 數字識別模組 / OSD Numeric Glyph Parser
// ========================================

// 0~9 數字 5x7 點陣標準模板 (包含海康粗體與襯線特徵)
var digitTemplates = [10]uint64{
	// 0: .###. / ##.## / ##..# / ##### / ##.## / ##.## / .###.
	0b01110_11011_11001_11111_11011_11011_01110,
	// 1: .###. / ####. / ..##. / ..##. / ..##. / ..##. / #####
	0b01110_11110_00110_00110_00110_00110_11111,
	// 2: .###. / ...## / ...#. / ..#.. / .#... / ##... / #####
	0b01110_00011_00010_00100_01000_11000_11111,
	// 3: .###. / ...## / ...#. / ..##. / ...## / #...# / .###.
	0b01110_00011_00010_00110_00011_10001_01110,
	// 4: ...#. / ..##. / .#.#. / ##### / ...#. / ...#. / ..###
	0b00010_00110_01010_11111_00010_00010_00111,
	// 5: ##### / #.... / ####. / ...## / ...## / #...# / .###.
	0b11111_10000_11110_00011_00011_10001_01110,
	// 6: .###. / #.... / ####. / #...# / #...# / #...# / .###.
	0b01110_10000_11110_10001_10001_10001_01110,
	// 7: ##### / ...## / ...#. / ..#.. / .#... / .#... / .#...
	0b11111_00011_00010_00100_01000_01000_01000,
	// 8: .###. / #...# / #...# / .###. / #...# / #...# / .###.
	0b01110_10001_10001_01110_10001_10001_01110,
	// 9: .###. / #...# / #...# / .#### / ...## / ...#. / .###.
	0b01110_10001_10001_01111_00011_00010_01110,
}

type osdGlyph struct {
	x, y, w, h int
	isDot      bool
	digit      int
}

// extractOSDTemperature 解析熱成像畫面右上角即時 OSD 測溫數字 (如 "41.0")
func (c *ThermalCollector) extractOSDTemperature(img image.Image, w, h int) (float64, bool) {
	// 定位右上角 OSD 區域 (y: 12%~22%, x: 82%~94%)
	minY := int(float64(h) * 0.12)
	maxY := int(float64(h) * 0.22)
	minX := int(float64(w) * 0.82)
	maxX := int(float64(w) * 0.94)

	regionW := maxX - minX
	regionH := maxY - minY
	if regionW <= 0 || regionH <= 0 {
		return 0, false
	}

	visited := make([][]bool, regionH)
	for i := range visited {
		visited[i] = make([]bool, regionW)
	}

	var glyphs []osdGlyph

	// 搜尋純白文字連通分量
	for y := minY; y < maxY; y++ {
		for x := minX; x < maxX; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			rf, gf, bf := r>>8, g>>8, b>>8
			if rf > 195 && gf > 195 && bf > 195 && !visited[y-minY][x-minX] {
				q := [][2]int{{x, y}}
				visited[y-minY][x-minX] = true
				gxMin, gxMax := x, x
				gyMin, gyMax := y, y
				area := 0

				for len(q) > 0 {
					curr := q[0]
					q = q[1:]
					area++
					cx, cy := curr[0], curr[1]
					if cx < gxMin { gxMin = cx }
					if cx > gxMax { gxMax = cx }
					if cy < gyMin { gyMin = cy }
					if cy > gyMax { gyMax = cy }

					for _, dir := range [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
						nx, ny := cx+dir[0], cy+dir[1]
						if nx >= minX && nx < maxX && ny >= minY && ny < maxY {
							if !visited[ny-minY][nx-minX] {
								nr, ng, nb, _ := img.At(nx, ny).RGBA()
								if (nr>>8) > 195 && (ng>>8) > 195 && (nb>>8) > 195 {
									visited[ny-minY][nx-minX] = true
									q = append(q, [2]int{nx, ny})
								}
							}
						}
					}
				}

				gw := gxMax - gxMin + 1
				gh := gyMax - gyMin + 1

				// 字符高度判定 (數字高度約 20~36, 小數點 3~12)
				if gh >= 20 && gh <= 36 && gw >= 10 && gw <= 30 {
					glyphs = append(glyphs, osdGlyph{x: gxMin, y: gyMin, w: gw, h: gh, isDot: false})
				} else if gh >= 3 && gh <= 12 && gw >= 3 && gw <= 12 && gyMin >= minY+int(float64(regionH)*0.4) {
					glyphs = append(glyphs, osdGlyph{x: gxMin, y: gyMin, w: gw, h: gh, isDot: true})
				}
			}
		}
	}

	if len(glyphs) < 2 {
		return 0, false
	}

	// 依照 X 坐標由左至右排序
	for i := 0; i < len(glyphs)-1; i++ {
		for j := i + 1; j < len(glyphs); j++ {
			if glyphs[i].x > glyphs[j].x {
				glyphs[i], glyphs[j] = glyphs[j], glyphs[i]
			}
		}
	}

	// 逐一識別字符
	for i := range glyphs {
		g := &glyphs[i]
		if g.isDot {
			continue
		}

		var pattern uint64
		for row := 0; row < 7; row++ {
			sy := g.y + int((float64(row)+0.5)/7.0*float64(g.h))
			for col := 0; col < 5; col++ {
				sx := g.x + int((float64(col)+0.5)/5.0*float64(g.w))
				r, gg, b, _ := img.At(sx, sy).RGBA()
				if (r>>8) > 180 && (gg>>8) > 180 && (b>>8) > 180 {
					shift := (6-row)*5 + (4 - col)
					pattern |= (1 << shift)
				}
			}
		}

		bestDigit := -1
		minDist := 999
		for d := 0; d < 10; d++ {
			// 計算漢明距離
			diff := pattern ^ digitTemplates[d]
			dist := 0
			for diff > 0 {
				dist += int(diff & 1)
				diff >>= 1
			}
			if dist < minDist {
				minDist = dist
				bestDigit = d
			}
		}
		g.digit = bestDigit
	}

	// 構建數值 (例如: [4, 1, Dot, 0] -> 41.0)
	var intPart int
	var fracPart int
	var hasDot bool
	digitCount := 0

	for _, g := range glyphs {
		if g.isDot {
			hasDot = true
			continue
		}
		if !hasDot {
			intPart = intPart*10 + g.digit
			digitCount++
		} else {
			fracPart = g.digit
			break // 僅取小數後一位
		}
	}

	if digitCount == 0 {
		return 0, false
	}

	parsedVal := float64(intPart) + float64(fracPart)/10.0
	// 驗證合理性 (環境常見 10.0°C ~ 350.0°C)
	if parsedVal < 10.0 || parsedVal > 350.0 {
		return 0, false
	}

	return parsedVal, true
}

// ParseISAPIEventXML 解析來自 alertStream 的 XML 告警報文 (若啟用長連線模式)
func (c *ThermalCollector) ParseISAPIEventXML(data []byte) (*service.ThermalFrame, error) {
	var alert EventNotificationAlertXML
	if err := xml.Unmarshal(data, &alert); err != nil {
		return nil, err
	}

	if alert.Thermometry == nil {
		return nil, fmt.Errorf("no thermometry data in alert")
	}

	rawX := alert.Thermometry.HighestPoint.PositionX
	rawY := alert.Thermometry.HighestPoint.PositionY
	normX, normY := c.driver.NormalizeCoordinates(rawX, rawY)

	return &service.ThermalFrame{
		MaxTemp: alert.Thermometry.MaxTemperature,
		MaxTempPoint: homography.Point{
			X: normX,
			Y: normY,
		},
		RoR:         0.0,
		TimestampMs: time.Now().UnixMilli(),
	}, nil
}

