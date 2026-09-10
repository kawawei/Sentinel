/**
 * @file fusion_evaluator_test.go
 * @description 雙光多模態時空融合決策服務單元測試 / Dual-Spectrum Fusion Evaluator Unit Tests
 * @description_en Comprehensive unit tests covering Level 1 Fire Alarm, Level 2 Supervisory, and Level 0 False Positive suppression
 * @description_zh 涵蓋 Level 1 火警確警、Level 2 煙霧與溫升預警、Level 0 光學假目標抑制與空間單應性投影單元測試
 */

package service

import (
	"math"
	"testing"

	"github.com/sentinel/sentinel-core/pkg/camera/homography"
)

// helperIdentityMatrix 建立單位矩陣供基準測試使用
func helperIdentityMatrix() homography.Matrix3x3 {
	return homography.Matrix3x3{
		{1.0, 0.0, 0.0},
		{0.0, 1.0, 0.0},
		{0.0, 0.0, 1.0},
	}
}

// ========================================
// 單元測試案例 / Unit Test Cases
// ========================================

func TestEvaluateLevel1FireAlarm(t *testing.T) {
	evaluator := NewFusionEvaluator()
	H := helperIdentityMatrix()

	detections := []YOLODetection{
		{
			Class:      "flame",
			Confidence: 0.92,
			BBox:       Rect{X: 0.45, Y: 0.45, Width: 0.15, Height: 0.15},
			HasFlicker: true,
			TrackID:    1,
		},
	}

	thermal := ThermalFrame{
		MaxTemp:      96.5,
		MaxTempPoint: homography.Point{X: 0.50, Y: 0.50},
		RoR:          15.0,
	}

	decision := evaluator.Evaluate(detections, thermal, H)

	if decision.AlarmLevel != AlarmLevelFireAlarm {
		t.Fatalf("expected alarm level %s, got %s (reason: %s)", AlarmLevelFireAlarm, decision.AlarmLevel, decision.Reason)
	}
	if decision.IsFalsePositive {
		t.Errorf("expected is_false_positive to be false, got true")
	}
	if decision.OverlapIoU <= SpatialOverlapIoU {
		t.Errorf("expected overlap IoU > %.2f, got %.4f", SpatialOverlapIoU, decision.OverlapIoU)
	}
}

func TestEvaluateLevel2Supervisory_Smoke(t *testing.T) {
	evaluator := NewFusionEvaluator()
	H := helperIdentityMatrix()

	detections := []YOLODetection{
		{
			Class:       "smoke",
			Confidence:  0.81,
			BBox:        Rect{X: 0.20, Y: 0.20, Width: 0.30, Height: 0.40},
			DurationSec: 3.8, // 超過 3.0 秒閾值
			TrackID:     2,
		},
	}

	thermal := ThermalFrame{
		MaxTemp:      42.0, // 常溫無明火高溫
		MaxTempPoint: homography.Point{X: 0.25, Y: 0.25},
		RoR:          2.0,
	}

	decision := evaluator.Evaluate(detections, thermal, H)

	if decision.AlarmLevel != AlarmLevelSupervisory {
		t.Fatalf("expected alarm level %s, got %s (reason: %s)", AlarmLevelSupervisory, decision.AlarmLevel, decision.Reason)
	}
}

func TestEvaluateLevel2Supervisory_RoR(t *testing.T) {
	evaluator := NewFusionEvaluator()
	H := helperIdentityMatrix()

	// 無可見光檢測框
	detections := []YOLODetection{}

	// 但熱成像溫升率急遽上升 (14.2°C/min >= 10.0°C/min)
	thermal := ThermalFrame{
		MaxTemp:      75.0,
		MaxTempPoint: homography.Point{X: 0.60, Y: 0.60},
		RoR:          14.2,
	}

	decision := evaluator.Evaluate(detections, thermal, H)

	if decision.AlarmLevel != AlarmLevelSupervisory {
		t.Fatalf("expected alarm level %s, got %s (reason: %s)", AlarmLevelSupervisory, decision.AlarmLevel, decision.Reason)
	}
}

func TestEvaluateLevel0FalsePositiveSuppression(t *testing.T) {
	evaluator := NewFusionEvaluator()
	H := helperIdentityMatrix()

	// 視覺模型檢測到高置信度火焰且具顫動 (如夕陽反光、紅色工服、車燈)
	detections := []YOLODetection{
		{
			Class:      "flame",
			Confidence: 0.95,
			BBox:       Rect{X: 0.40, Y: 0.40, Width: 0.20, Height: 0.20},
			HasFlicker: true,
			TrackID:    3,
		},
	}

	// 但熱像對應溫度僅 31.5°C (<45°C) 且無溫升現象 (RoR <= 0)
	thermal := ThermalFrame{
		MaxTemp:      31.5,
		MaxTempPoint: homography.Point{X: 0.45, Y: 0.45},
		RoR:          -0.5,
	}

	decision := evaluator.Evaluate(detections, thermal, H)

	if decision.AlarmLevel != AlarmLevelNormal {
		t.Fatalf("expected suppressed level %s, got %s", AlarmLevelNormal, decision.AlarmLevel)
	}
	if !decision.IsFalsePositive {
		t.Fatalf("expected is_false_positive to be true for optical noise suppression")
	}
}

func TestEvaluateNormalScene(t *testing.T) {
	evaluator := NewFusionEvaluator()
	H := helperIdentityMatrix()

	detections := []YOLODetection{}
	thermal := ThermalFrame{
		MaxTemp:      28.0,
		MaxTempPoint: homography.Point{X: 0.1, Y: 0.1},
		RoR:          0.0,
	}

	decision := evaluator.Evaluate(detections, thermal, H)

	if decision.AlarmLevel != AlarmLevelNormal {
		t.Fatalf("expected normal level %s, got %s", AlarmLevelNormal, decision.AlarmLevel)
	}
	if decision.IsFalsePositive {
		t.Errorf("normal scene should not be marked as false positive")
	}
}

func TestInvertMatrix3x3AndProject(t *testing.T) {
	// 構造平移+縮放單應性矩陣
	// [ 1.1  0.0  0.05 ]
	// [ 0.0  1.1  0.05 ]
	// [ 0.0  0.0  1.0  ]
	H := homography.Matrix3x3{
		{1.1, 0.0, 0.05},
		{0.0, 1.1, 0.05},
		{0.0, 0.0, 1.0},
	}

	invH, err := InvertMatrix3x3(H)
	if err != nil {
		t.Fatalf("InvertMatrix3x3 failed: %v", err)
	}

	// 驗證 H * invH 近似單位矩陣
	var identity homography.Matrix3x3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			for k := 0; k < 3; k++ {
				identity[i][j] += H[i][k] * invH[k][j]
			}
		}
	}

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			expected := 0.0
			if i == j {
				expected = 1.0
			}
			if math.Abs(identity[i][j]-expected) > 1e-6 {
				t.Errorf("matrix inversion error at [%d][%d]: expected %.4f, got %.4f", i, j, expected, identity[i][j])
			}
		}
	}

	// 投影可見光矩形並驗證外接框
	srcRect := Rect{X: 0.2, Y: 0.2, Width: 0.2, Height: 0.2}
	projected := ProjectRectToThermal(invH, srcRect)

	if projected.Width <= 0 || projected.Height <= 0 {
		t.Errorf("projected rect should have positive dimensions, got %+v", projected)
	}
}
