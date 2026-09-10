/**
 * @file telemetry.ts
 * @description 測溫與 AI 遙測數據結構定義 / Telemetry and AI Detection Type Definitions
 * @description_en Strict TypeScript interfaces for WebSocket telemetry stream, ROI rules, and LERP interpolation
 * @description_zh 定義 WebSocket 遙測數據流、測溫 ROI 規則、AI 火煙識別框與 LERP 平滑插值型別
 */

// ========================================
// 幾何座標與點位 / Geometry & Coordinates
// ========================================

/** 歸一化二維座標點 [0.0, 1.0] / Normalized 2D coordinate point */
export interface Point2D {
  x: number;
  y: number;
}

/** 最高溫即時點位 (含溫度數值) / Maximum temperature point */
export interface MaxTempPoint {
  x: number;
  y: number;
  temp: number;
}

/** 歸一化檢測矩形框 / Normalized bounding box */
export interface BoundingBox {
  x: number;
  y: number;
  w: number;
  h: number;
}

// ========================================
// AI 識別目標 / AI Detection Entities
// ========================================

/** 檢測類別：火焰或煙霧 / Detection class: fire or smoke */
export type DetectionClass = 'fire' | 'smoke';

/** 單一 AI 識別框 / Single AI detection item */
export interface DetectionItem {
  class: DetectionClass;
  confidence: number;
  track_id?: number;
  bbox: BoundingBox;
}

// ========================================
// 測溫規則區域 (ROI) / Temperature ROI Regions
// ========================================

/** 測溫規則幾何型別 / ROI Rule geometry type */
export type RoiType = 'point' | 'line' | 'polygon';

/** 測溫規則框實體 / ROI Rule Region */
export interface RoiRegion {
  id: string;
  name: string;
  type: RoiType;
  points: Point2D[];
  warningTemp: number;
  alarmTemp: number;
  currentMaxTemp?: number;
  alarmActive?: boolean;
}

// ========================================
// 遙測幀實體 / Telemetry Frame Schema
// ========================================

/** WebSocket 遙測即時幀 / Telemetry Frame over WebSocket */
export interface TelemetryFrame {
  camera_id: string;
  channel_id?: number;
  timestamp: string;
  pts_ms?: number;
  max_temp_point: MaxTempPoint;
  max_temp_point_visible?: MaxTempPoint;
  min_temp?: number;
  avg_temp?: number;
  detections: DetectionItem[];
  roi_regions?: RoiRegion[];
  alert_active?: boolean;
}

// ========================================
// 平滑插值狀態 / Interpolated States for LERP
// ========================================

/** LERP 線性插值計算後之平滑狀態 / Smooth state produced by LERP */
export interface InterpolatedState {
  maxTempPoint: MaxTempPoint;
  maxTempPointVisible?: MaxTempPoint;
  detections: DetectionItem[];
  timestamp: number;
}
