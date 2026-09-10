/**
 * @file homography.go
 * @description 雙光 4 點空間單應性矩陣解算器 / Dual-spectrum 4-point spatial homography solver
 * @description_en Implements DLT with SVD homography solver, geometric degeneracy safeguards, normalization, and reprojection error validation
 * @description_zh 採用 DLT 結合 SVD 求解 3x3 單應性矩陣，實作共線退化幾何防護、h33 歸一化與反投影誤差檢驗
 */

package homography

import (
	"errors"
	"fmt"
	"math"

	"gonum.org/v1/gonum/mat"
)

// ========================================
// 錯誤定義 / Error Definitions
// ========================================

var (
	// ErrInsufficientPoints 點數量不足 4 點
	ErrInsufficientPoints = errors.New("exactly 4 point pairs are required for homography calculation")
	// ErrCollinearDegeneracy 幾何防護：任意 3 點共線退化
	ErrCollinearDegeneracy = errors.New("collinear degeneracy detected: triangle area of 3 points is less than 1e-4")
	// ErrHighReprojectionError 反投影誤差超過 5.0% 門檻
	ErrHighReprojectionError = errors.New("reprojection error exceeds tolerance threshold of 5.0%")
	// ErrDegenerateMatrix 矩陣奇異或退化，無法歸一化 h33
	ErrDegenerateMatrix = errors.New("degenerate homography matrix: cannot normalize with h33=0")
)

// ========================================
// 數據結構 / Data Structures
// ========================================

// Point 二維座標點
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Matrix3x3 3x3 空間變換單應性矩陣
type Matrix3x3 [3][3]float64

// CalibrationResult 空間標定計算結果
type CalibrationResult struct {
	HomographyMatrix         Matrix3x3 `json:"homography_matrix"`
	ReprojectionErrorPercent float64   `json:"reprojection_error_percent"`
	Verified                 bool      `json:"verified"`
}

// ========================================
// 單應性矩陣解算核心 / Homography Solver Core
// ========================================

// SolveHomography 採用 DLT 結合 SVD 求解 4 點單應性矩陣 (Thermal -> Visible)
// thermalPoints: 熱成像 4 個特徵點 (Source)
// visiblePoints: 可見光 4 個特徵點 (Destination)
func SolveHomography(thermalPoints []Point, visiblePoints []Point) (*CalibrationResult, error) {
	if len(thermalPoints) != 4 || len(visiblePoints) != 4 {
		return nil, ErrInsufficientPoints
	}

	// 1. 幾何防護：檢查兩組點中是否有任意 3 點共線退化
	if err := checkCollinearity(thermalPoints); err != nil {
		return nil, fmt.Errorf("thermal points check: %w", err)
	}
	if err := checkCollinearity(visiblePoints); err != nil {
		return nil, fmt.Errorf("visible points check: %w", err)
	}

	// 2. 構建 DLT 係數矩陣 A (8x9)
	// 每個點對產生 2 條線性約束：
	// [-x, -y, -1,  0,  0,  0,  u*x, u*y, u]
	// [ 0,  0,  0, -x, -y, -1,  v*x, v*y, v]
	aData := make([]float64, 8*9)
	for i := 0; i < 4; i++ {
		x := thermalPoints[i].X
		y := thermalPoints[i].Y
		u := visiblePoints[i].X
		v := visiblePoints[i].Y

		row1 := i * 2
		row2 := i*2 + 1

		// Row 1
		aData[row1*9+0] = -x
		aData[row1*9+1] = -y
		aData[row1*9+2] = -1.0
		aData[row1*9+3] = 0.0
		aData[row1*9+4] = 0.0
		aData[row1*9+5] = 0.0
		aData[row1*9+6] = u * x
		aData[row1*9+7] = u * y
		aData[row1*9+8] = u

		// Row 2
		aData[row2*9+0] = 0.0
		aData[row2*9+1] = 0.0
		aData[row2*9+2] = 0.0
		aData[row2*9+3] = -x
		aData[row2*9+4] = -y
		aData[row2*9+5] = -1.0
		aData[row2*9+6] = v * x
		aData[row2*9+7] = v * y
		aData[row2*9+8] = v
	}

	matA := mat.NewDense(8, 9, aData)

	// 3. SVD 分解求解 A * h = 0
	var svd mat.SVD
	ok := svd.Factorize(matA, mat.SVDFull)
	if !ok {
		return nil, errors.New("SVD factorization of DLT matrix failed")
	}

	// 取 V 的最後一行（對應最小奇異值之右奇異向量）
	var matV mat.Dense
	svd.VTo(&matV)

	// Gonum SVD 奇異值由大到小排序，最後一欄 (column 8) 為解向量
	var hRaw [9]float64
	for i := 0; i < 9; i++ {
		hRaw[i] = matV.At(i, 8)
	}

	// 4. 重塑為 3x3 矩陣並進行 h33 歸一化
	var H Matrix3x3
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			H[r][c] = hRaw[r*3+c]
		}
	}

	h33 := H[2][2]
	if math.Abs(h33) < 1e-12 {
		return nil, ErrDegenerateMatrix
	}

	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			H[r][c] /= h33
		}
	}
	H[2][2] = 1.0 // 嚴格保證 h_33 = 1.0

	// 5. 誤差檢驗：計算 4 點反投影均方根誤差 (RMSE)
	errorPercent, err := ValidateCalibration(H, thermalPoints, visiblePoints)
	if err != nil {
		return &CalibrationResult{
			HomographyMatrix:         H,
			ReprojectionErrorPercent: errorPercent,
			Verified:                 false,
		}, err
	}

	return &CalibrationResult{
		HomographyMatrix:         H,
		ReprojectionErrorPercent: errorPercent,
		Verified:                 true,
	}, nil
}

// ========================================
// 座標變換與幾何輔助 / Coordinate Transformation & Helpers
// ========================================

// TransformPoint 將熱成像空間座標經單應性矩陣變換映射至可見光空間座標
func TransformPoint(H Matrix3x3, thermalPoint Point) Point {
	x := thermalPoint.X
	y := thermalPoint.Y

	xPrime := H[0][0]*x + H[0][1]*y + H[0][2]
	yPrime := H[1][0]*x + H[1][1]*y + H[1][2]
	wPrime := H[2][0]*x + H[2][1]*y + H[2][2]

	if math.Abs(wPrime) < 1e-12 {
		return Point{X: 0, Y: 0}
	}

	return Point{
		X: xPrime / wPrime,
		Y: yPrime / wPrime,
	}
}

// ValidateCalibration 計算 4 點反投影誤差並驗證是否在 5.0% 閾值之內
func ValidateCalibration(H Matrix3x3, thermalPoints []Point, visiblePoints []Point) (float64, error) {
	rmse := computeRMSE(H, thermalPoints, visiblePoints)
	errorPercent := rmse * 100.0 // 歸一化座標轉為百分比
	if errorPercent > 5.0 {
		return errorPercent, fmt.Errorf("%w: %.2f%% > 5.0%%", ErrHighReprojectionError, errorPercent)
	}
	return errorPercent, nil
}

// computeRMSE 計算 4 點反投影之均方根誤差
func computeRMSE(H Matrix3x3, src []Point, dst []Point) float64 {
	var sumSqDist float64
	for i := 0; i < 4; i++ {
		pred := TransformPoint(H, src[i])
		dx := pred.X - dst[i].X
		dy := pred.Y - dst[i].Y
		sumSqDist += dx*dx + dy*dy
	}
	return math.Sqrt(sumSqDist / 4.0)
}

// checkCollinearity 幾何防護：檢查 4 點中任意 3 點組合所圍成三角形面積是否小於 1e-4
func checkCollinearity(pts []Point) error {
	combos := [][3]int{
		{0, 1, 2},
		{0, 1, 3},
		{0, 2, 3},
		{1, 2, 3},
	}

	const minAreaThreshold = 1e-4

	for _, idx := range combos {
		p1 := pts[idx[0]]
		p2 := pts[idx[1]]
		p3 := pts[idx[2]]

		// 向量叉積計算三角形面積：0.5 * |x1(y2 - y3) + x2(y3 - y1) + x3(y1 - y2)|
		area := 0.5 * math.Abs(p1.X*(p2.Y-p3.Y)+p2.X*(p3.Y-p1.Y)+p3.X*(p1.Y-p2.Y))
		if area < minAreaThreshold {
			return fmt.Errorf("%w: triangle (%d,%d,%d) area is %.6f (< 1e-4)",
				ErrCollinearDegeneracy, idx[0], idx[1], idx[2], area)
		}
	}

	return nil
}
