/**
 * @file homography_test.go
 * @description 單應性解算器單元測試 / Homography Solver Unit Tests
 * @description_en Tests DLT SVD solver, collinearity safeguards, h33 normalization, RMSE thresholds, and point transformation
 * @description_zh 測試 DLT SVD 解算器、共線退化幾何防護、h33 歸一化、RMSE 誤差門檻與座標映射
 */

package homography

import (
	"errors"
	"math"
	"testing"
)

// ========================================
// 標準測試套件別名 / Standard Test Suite Aliases
// ========================================

func TestComputeHomography_Standard(t *testing.T) {
	TestSolveHomography_Success(t)
}

func TestComputeHomography_CollinearDegeneracy(t *testing.T) {
	TestSolveHomography_CollinearSafeguard(t)
}

func TestComputeHomography_ThresholdValidation(t *testing.T) {
	TestValidateCalibration_HighErrorRejection(t)
}

func TestTransformPoint(t *testing.T) {
	H := Matrix3x3{
		{1.0, 0.0, 0.05},
		{0.0, 1.0, 0.05},
		{0.0, 0.0, 1.0},
	}
	src := Point{X: 0.5, Y: 0.5}
	dst := TransformPoint(H, src)
	if math.Abs(dst.X-0.55) > 1e-6 || math.Abs(dst.Y-0.55) > 1e-6 {
		t.Errorf("expected (0.55, 0.55), got (%.4f, %.4f)", dst.X, dst.Y)
	}
}

// ========================================
// 正常單應性求解與映射驗證 / Normal Solver & Mapping Verification
// ========================================

func TestSolveHomography_Success(t *testing.T) {
	// 4 對模擬特徵點（熱成像 -> 可見光，輕微平移與縮放）
	thermalPoints := []Point{
		{X: 0.1, Y: 0.1},
		{X: 0.8, Y: 0.1},
		{X: 0.8, Y: 0.8},
		{X: 0.1, Y: 0.8},
	}

	// 假設可見光視角稍微向右下位移，並輕微梯形旋轉
	visiblePoints := []Point{
		{X: 0.12, Y: 0.13},
		{X: 0.84, Y: 0.12},
		{X: 0.85, Y: 0.83},
		{X: 0.11, Y: 0.82},
	}

	result, err := SolveHomography(thermalPoints, visiblePoints)
	if err != nil {
		t.Fatalf("SolveHomography failed: %v", err)
	}

	if !result.Verified {
		t.Errorf("expected Verified=true, got false")
	}

	// 驗證 h_33 必須嚴格歸一化為 1.0
	h33 := result.HomographyMatrix[2][2]
	if math.Abs(h33-1.0) > 1e-9 {
		t.Errorf("expected h_33 == 1.0, got %f", h33)
	}

	// 驗證反投影誤差必須小於 5.0%
	if result.ReprojectionErrorPercent > 5.0 {
		t.Errorf("reprojection error %.2f%% exceeds 5.0%%", result.ReprojectionErrorPercent)
	}

	// 測試 TransformPoint 映射各點
	for i := 0; i < 4; i++ {
		pred := TransformPoint(result.HomographyMatrix, thermalPoints[i])
		dx := math.Abs(pred.X - visiblePoints[i].X)
		dy := math.Abs(pred.Y - visiblePoints[i].Y)
		if dx > 0.05 || dy > 0.05 {
			t.Errorf("point %d mapping error too large: pred=(%.3f, %.3f), actual=(%.3f, %.3f)",
				i, pred.X, pred.Y, visiblePoints[i].X, visiblePoints[i].Y)
		}
	}
}

// ========================================
// 幾何共線退化防護測試 / Collinear Degeneracy Safeguard Tests
// ========================================

func TestSolveHomography_CollinearSafeguard(t *testing.T) {
	// 前 3 個點在同一直線上 y = 0.1，三角形面積為 0 (< 1e-4)
	collinearThermal := []Point{
		{X: 0.1, Y: 0.1},
		{X: 0.4, Y: 0.1},
		{X: 0.8, Y: 0.1},
		{X: 0.5, Y: 0.8},
	}

	normalVisible := []Point{
		{X: 0.1, Y: 0.1},
		{X: 0.8, Y: 0.1},
		{X: 0.8, Y: 0.8},
		{X: 0.1, Y: 0.8},
	}

	_, err := SolveHomography(collinearThermal, normalVisible)
	if err == nil {
		t.Fatalf("expected error for collinear points, but got nil")
	}

	if !errors.Is(err, ErrCollinearDegeneracy) {
		t.Errorf("expected ErrCollinearDegeneracy, got: %v", err)
	}
}

// ========================================
// 點數不足測試 / Insufficient Points Tests
// ========================================

func TestSolveHomography_InsufficientPoints(t *testing.T) {
	threePoints := []Point{
		{X: 0.1, Y: 0.1},
		{X: 0.8, Y: 0.1},
		{X: 0.8, Y: 0.8},
	}

	_, err := SolveHomography(threePoints, threePoints)
	if !errors.Is(err, ErrInsufficientPoints) {
		t.Errorf("expected ErrInsufficientPoints, got: %v", err)
	}
}

// ========================================
// 超過 5.0% 誤差拒絕測試 / High Reprojection Error Rejection Tests
// ========================================

func TestValidateCalibration_HighErrorRejection(t *testing.T) {
	// 構造一組已知誤差超過 5.0% 的點對與矩陣
	identityH := Matrix3x3{
		{1, 0, 0},
		{0, 1, 0},
		{0, 0, 1},
	}

	thermalPoints := []Point{
		{X: 0.1, Y: 0.1},
		{X: 0.8, Y: 0.1},
		{X: 0.8, Y: 0.8},
		{X: 0.1, Y: 0.8},
	}

	// 目標點大幅偏移 (例如偏移 0.1，相當於 10% 誤差)
	offsetVisible := []Point{
		{X: 0.2, Y: 0.2},
		{X: 0.9, Y: 0.2},
		{X: 0.9, Y: 0.9},
		{X: 0.2, Y: 0.9},
	}

	errorPercent, err := ValidateCalibration(identityH, thermalPoints, offsetVisible)
	if err == nil {
		t.Fatalf("expected high error rejection, but got nil err (errorPercent=%.2f%%)", errorPercent)
	}

	if !errors.Is(err, ErrHighReprojectionError) {
		t.Errorf("expected ErrHighReprojectionError, got: %v", err)
	}

	if errorPercent <= 5.0 {
		t.Errorf("expected errorPercent > 5.0%%, got %.2f%%", errorPercent)
	}
}
