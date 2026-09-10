/**
 * @file fusion_evaluator.go
 * @description 雙光多模態時空融合決策服務 / Dual-Spectrum Multi-Modal Spatiotemporal Fusion Evaluator
 * @description_en Evaluates multi-modal telemetry combining visible YOLO detections, thermal radiometry, and homography projection
 * @description_zh 結合可見光 YOLO 偵測框 (顫動特徵)、熱成像遙測溫度 (溫升率) 與單應性空間投影，實作三階火警判定與光學假目標抑制
 */

package service

import (
	"errors"
	"math"
	"time"

	"github.com/sentinel/sentinel-core/pkg/camera/homography"
)

// ========================================
// 警報等級與列舉 / Alarm Levels & Enums
// ========================================

// AlarmLevel 消防安全警報分級 (NFPA 72)
type AlarmLevel string

const (
	AlarmLevelNormal      AlarmLevel = "NORMAL"      // Level 0: 正常狀態 / 假目標抑制
	AlarmLevelSupervisory AlarmLevel = "SUPERVISORY" // Level 2: 監視/預警狀態 (煙霧或溫升)
	AlarmLevelFireAlarm   AlarmLevel = "FIRE_ALARM"   // Level 1: 火災確警狀態 (雙光確警)
)

// 判定閾值常數
const (
	FlameConfThreshold    = 0.70  // YOLO 火焰置信度閾值 >= 0.70
	ThermalFireTempThresh = 90.0  // 火災確警溫度閾值 >= 90.0°C
	SpatialOverlapIoU     = 0.10  // 空間投影交疊 IoU 閾值 > 0.10
	SmokeDurationThresh   = 3.0   // 煙霧擴散時間閾值 >= 3.0 秒
	RoRSupervisoryThresh  = 10.0  // 溫升率預警閾值 >= 10.0°C/min
	SuppressionTempThresh = 45.0  // 假目標壓制溫度閾值 < 45.0°C
	SuppressionRoRThresh  = 0.0   // 假目標壓制溫升率閾值 <= 0.0°C/min
)

var (
	ErrSingularMatrix = errors.New("homography matrix is singular and cannot be inverted")
)

// ========================================
// 數據結構定義 / Data Structures
// ========================================

// Rect 矩形區域 (歸一化座標 0.0 ~ 1.0)
type Rect struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// YOLODetection 可見光 YOLO 目標偵測結果
type YOLODetection struct {
	Class       string  `json:"class"`        // 類別: "flame" (火焰), "smoke" (煙霧)
	Confidence  float64 `json:"confidence"`   // 置信度 (0.0 ~ 1.0)
	BBox        Rect    `json:"bbox"`         // 歸一化檢測框 [x, y, w, h]
	HasFlicker  bool    `json:"has_flicker"`  // 是否具備 8~15Hz 火焰邊界顫動特徵
	DurationSec float64 `json:"duration_sec"` // 目標持續出現時間 (秒)
	TrackID     int64   `json:"track_id"`     // 全局追蹤軌跡 ID
}

// ThermalFrame 熱成像遙測資料訊框
type ThermalFrame struct {
	MaxTemp      float64          `json:"max_temp"`       // 全景或區域最高溫 (°C)
	MinTemp      float64          `json:"min_temp"`       // 全景或區域最低溫 (°C)
	AvgTemp      float64          `json:"avg_temp"`       // 全景或區域平均溫 (°C)
	MaxTempPoint homography.Point `json:"max_temp_point"` // 最高溫座標點 (歸一化 x, y)
	RoR          float64          `json:"ror"`            // 溫升率 Rate of Rise (°C/min)
	HotSpotROI   *Rect            `json:"hot_spot_roi"`   // 熱斑測溫區域 (可為空)
	TimestampMs  int64            `json:"timestamp_ms"`   // 毫秒時間戳
}

// FusionDecision 時空融合評估決策報告
type FusionDecision struct {
	AlarmLevel      AlarmLevel `json:"alarm_level"`       // 最終裁定之警報等級
	IsFalsePositive bool       `json:"is_false_positive"` // 是否為光學假目標 (抑制狀態)
	Confidence      float64    `json:"confidence"`        // 融合決策綜合信心度
	ProjectedBBox   Rect       `json:"projected_bbox"`    // 投影至熱像平面之檢測框
	OverlapIoU      float64    `json:"overlap_iou"`       // 投影框與熱源區域之空間交疊 IoU
	Reason          string     `json:"reason"`            // 決策裁定理由說明
	EvaluatedAt     time.Time  `json:"evaluated_at"`      // 評估完成時間
}

// ========================================
// 融合評估服務介面與實作 / Fusion Evaluator Implementation
// ========================================

// FusionEvaluator 雙光時空融合決策評估器
type FusionEvaluator struct{}

// NewFusionEvaluator 建立融合評估服務實例
func NewFusionEvaluator() *FusionEvaluator {
	return &FusionEvaluator{}
}

// Evaluate 執行雙光時空融合決策矩陣判定
// detections: 可見光目標偵測清單
// thermal: 熱成像遙測資料
// H: 單應性變換矩陣 (Thermal -> Visible)
func (e *FusionEvaluator) Evaluate(
	detections []YOLODetection,
	thermal ThermalFrame,
	H homography.Matrix3x3,
) FusionDecision {
	now := time.Now().UTC()

	// 1. 矩陣逆運算以將可見光座標投影至熱像座標
	invH, err := InvertMatrix3x3(H)
	useIdentityFallback := (err != nil)

	var (
		hasFlameCandidate bool
		flameDet          YOLODetection
		smokeDet          *YOLODetection
		projectedBBox     Rect
		maxIoU            float64
	)

	// 分類篩選檢測目標
	for _, det := range detections {
		switch det.Class {
		case "flame":
			if det.Confidence > flameDet.Confidence {
				flameDet = det
				hasFlameCandidate = true
			}
		case "smoke":
			if smokeDet == nil || det.DurationSec > smokeDet.DurationSec {
				tmp := det
				smokeDet = &tmp
			}
		}
	}

	// 構建熱成像熱源感應區域 (若未提供 ROI，則以最高溫點構建適應性熱斑)
	thermalHotROI := computeThermalHotROI(thermal)

	// 若存在火焰候選框，將其由可見光空間投影至熱成像感測器平面
	if hasFlameCandidate {
		if useIdentityFallback {
			projectedBBox = flameDet.BBox
		} else {
			projectedBBox = ProjectRectToThermal(invH, flameDet.BBox)
		}
		maxIoU = CalculateIoU(projectedBBox, thermalHotROI)
	}

	// ========================================
	// 決策矩陣 1: 光學假目標抑制 (Level 0 - NORMAL)
	// 若檢出火焰但熱像溫度 < 45°C 且無溫升 (RoR <= 0)，強制判定為假目標
	// ========================================
	if hasFlameCandidate {
		if thermal.MaxTemp < SuppressionTempThresh && thermal.RoR <= SuppressionRoRThresh {
			return FusionDecision{
				AlarmLevel:      AlarmLevelNormal,
				IsFalsePositive: true,
				Confidence:      0.99,
				ProjectedBBox:   projectedBBox,
				OverlapIoU:      maxIoU,
				Reason:          "光學假目標抑制: 視覺檢出火焰，但熱像溫度過低 (<45°C) 且無溫升現象 (RoR<=0°C/min)",
				EvaluatedAt:     now,
			}
		}
	}

	// ========================================
	// 決策矩陣 2: Level 1 火警確警 (FIRE_ALARM)
	// 條件: YOLO 火焰 conf >= 0.70 且具顫動 + 熱成像最高溫 >= 90°C + 空間交疊 IoU > 0.1
	// ========================================
	if hasFlameCandidate &&
		flameDet.Confidence >= FlameConfThreshold &&
		flameDet.HasFlicker &&
		thermal.MaxTemp >= ThermalFireTempThresh &&
		maxIoU > SpatialOverlapIoU {

		return FusionDecision{
			AlarmLevel:      AlarmLevelFireAlarm,
			IsFalsePositive: false,
			Confidence:      flameDet.Confidence,
			ProjectedBBox:   projectedBBox,
			OverlapIoU:      maxIoU,
			Reason:          "雙光火警確警 (Level 1): YOLO 火焰置信度與顫動確認，熱成像高溫突破 90°C 且空間高度交疊",
			EvaluatedAt:     now,
		}
	}

	// ========================================
	// 決策矩陣 3: Level 2 監視/預警 (SUPERVISORY)
	// 條件: 煙霧擴散時間 >= 3.0s 或 溫升率 RoR >= 10.0°C/min
	// ========================================
	if (smokeDet != nil && smokeDet.DurationSec >= SmokeDurationThresh) ||
		thermal.RoR >= RoRSupervisoryThresh {

		var reason string
		if smokeDet != nil && smokeDet.DurationSec >= SmokeDurationThresh && thermal.RoR >= RoRSupervisoryThresh {
			reason = "雙重預警 (Level 2): 煙霧持續擴散超過 3 秒且溫升率超過 10°C/min"
		} else if smokeDet != nil && smokeDet.DurationSec >= SmokeDurationThresh {
			reason = "陰燃煙霧預警 (Level 2): 偵測到煙霧擴散羽流持續時間達標 (>=3.0s)"
		} else {
			reason = "熱輻射劇增預警 (Level 2): 溫升率急遽上升 (RoR>=10.0°C/min)"
		}

		return FusionDecision{
			AlarmLevel:      AlarmLevelSupervisory,
			IsFalsePositive: false,
			Confidence:      0.85,
			ProjectedBBox:   projectedBBox,
			OverlapIoU:      maxIoU,
			Reason:          reason,
			EvaluatedAt:     now,
		}
	}

	// ========================================
	// 決策矩陣 4: 常態監控 (Level 0 - NORMAL)
	// ========================================
	return FusionDecision{
		AlarmLevel:      AlarmLevelNormal,
		IsFalsePositive: false,
		Confidence:      1.0,
		ProjectedBBox:   projectedBBox,
		OverlapIoU:      maxIoU,
		Reason:          "場景正常: 各項雙光指標均在安全閥值之內",
		EvaluatedAt:     now,
	}
}

// ========================================
// 幾何變換與空間運算 / Geometric Transformations & Helpers
// ========================================

// computeThermalHotROI 由最高溫點或指定 ROI 獲取熱源空間矩形
func computeThermalHotROI(thermal ThermalFrame) Rect {
	if thermal.HotSpotROI != nil && thermal.HotSpotROI.Width > 0 && thermal.HotSpotROI.Height > 0 {
		return *thermal.HotSpotROI
	}

	// 預設以最高溫點為中心，建立 0.12 x 0.12 尺寸之熱源等效 ROI
	const halfSize = 0.06
	x := math.Max(0.0, thermal.MaxTempPoint.X-halfSize)
	y := math.Max(0.0, thermal.MaxTempPoint.Y-halfSize)
	w := math.Min(1.0-x, halfSize*2.0)
	h := math.Min(1.0-y, halfSize*2.0)

	return Rect{X: x, Y: y, Width: w, Height: h}
}

// ProjectRectToThermal 使用逆單應性矩陣將可見光 BBox 投影至熱像平面並計算其 AABB 外接框
func ProjectRectToThermal(invH homography.Matrix3x3, r Rect) Rect {
	// 取得矩形 4 個角點
	pts := []homography.Point{
		{X: r.X, Y: r.Y},
		{X: r.X + r.Width, Y: r.Y},
		{X: r.X + r.Width, Y: r.Y + r.Height},
		{X: r.X, Y: r.Y + r.Height},
	}

	minX := 1.0
	minY := 1.0
	maxX := 0.0
	maxY := 0.0

	for _, pt := range pts {
		// 調用 Phase 1 實作之 TransformPoint 進行座標投影
		pTrans := homography.TransformPoint(invH, pt)
		if pTrans.X < minX {
			minX = pTrans.X
		}
		if pTrans.X > maxX {
			maxX = pTrans.X
		}
		if pTrans.Y < minY {
			minY = pTrans.Y
		}
		if pTrans.Y > maxY {
			maxY = pTrans.Y
		}
	}

	// 座標限制在 [0, 1] 歸一化空間
	minX = math.Max(0.0, math.Min(1.0, minX))
	minY = math.Max(0.0, math.Min(1.0, minY))
	maxX = math.Max(0.0, math.Min(1.0, maxX))
	maxY = math.Max(0.0, math.Min(1.0, maxY))

	width := math.Max(0.0, maxX-minX)
	height := math.Max(0.0, maxY-minY)

	return Rect{
		X:      minX,
		Y:      minY,
		Width:  width,
		Height: height,
	}
}

// CalculateIoU 計算兩個歸一化矩形框之交併比 (Intersection over Union)
func CalculateIoU(a, b Rect) float64 {
	x1 := math.Max(a.X, b.X)
	y1 := math.Max(a.Y, b.Y)
	x2 := math.Min(a.X+a.Width, b.X+b.Width)
	y2 := math.Min(a.Y+a.Height, b.Y+b.Height)

	interW := math.Max(0.0, x2-x1)
	interH := math.Max(0.0, y2-y1)
	interArea := interW * interH

	areaA := a.Width * a.Height
	areaB := b.Width * b.Height
	unionArea := areaA + areaB - interArea

	if unionArea <= 1e-9 {
		return 0.0
	}

	return interArea / unionArea
}

// InvertMatrix3x3 計算 3x3 單應性矩陣之逆矩陣 (Adjugate / Cramer's Rule)
func InvertMatrix3x3(m homography.Matrix3x3) (homography.Matrix3x3, error) {
	// 計算 3x3 行列式 det
	det := m[0][0]*(m[1][1]*m[2][2]-m[1][2]*m[2][1]) -
		m[0][1]*(m[1][0]*m[2][2]-m[1][2]*m[2][0]) +
		m[0][2]*(m[1][0]*m[2][1]-m[1][1]*m[2][0])

	if math.Abs(det) < 1e-12 {
		return homography.Matrix3x3{}, ErrSingularMatrix
	}

	invDet := 1.0 / det

	var inv homography.Matrix3x3
	inv[0][0] = (m[1][1]*m[2][2] - m[1][2]*m[2][1]) * invDet
	inv[0][1] = (m[0][2]*m[2][1] - m[0][1]*m[2][2]) * invDet
	inv[0][2] = (m[0][1]*m[1][2] - m[0][2]*m[1][1]) * invDet

	inv[1][0] = (m[1][2]*m[2][0] - m[1][0]*m[2][2]) * invDet
	inv[1][1] = (m[0][0]*m[2][2] - m[0][2]*m[2][0]) * invDet
	inv[1][2] = (m[0][2]*m[1][0] - m[0][0]*m[1][2]) * invDet

	inv[2][0] = (m[1][0]*m[2][1] - m[1][1]*m[2][0]) * invDet
	inv[2][1] = (m[0][1]*m[2][0] - m[0][0]*m[2][1]) * invDet
	inv[2][2] = (m[0][0]*m[1][1] - m[0][1]*m[1][0]) * invDet

	return inv, nil
}
