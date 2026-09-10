/**
 * @file camera.ts
 * @description 相機設備與串流型別定義 / Camera Device and Stream Type Definitions
 * @description_en Types for dual-spectrum camera device, RTSP/WHEP channels, and layout modes
 * @description_zh 定義雙光相機設備、RTSP/WHEP 雙通道與戰情畫布版面佈局型別
 */

// ========================================
// 相機通道與串流類型 / Camera Channel & Stream Types
// ========================================

/** 串流通道代碼 / Stream Channel Enum */
export type StreamType = 'visible_main' | 'visible_sub' | 'thermal_main' | 'thermal_sub';

/** 相機在線連線狀態 / Camera Connection Status */
export type CameraStatus = 'online' | 'offline' | 'reconnecting' | 'trouble';

/** 雙光戰情視圖模式 / Dual-Spectrum Layout Modes */
export type ViewLayoutMode = 'single' | 'side-by-side' | 'pip';

/** 相機通道資訊 / Camera Channel Details */
export interface CameraChannel {
  channelId: number;
  name: string;
  streamType: StreamType;
  whepUrl: string;
  resolution: string;
  fps: number;
  bitrateKbps: number;
}

/** 相機實體資訊 / Camera Entity */
export interface CameraDevice {
  id: string;
  name: string;
  ip: string;
  port: number;
  brand: 'hikvision' | 'dahua' | 'onvif' | 'generic';
  status: CameraStatus;
  channels: CameraChannel[];
}
