/**
 * @file config.ts
 * @description 系統全域連線配置常數 / Global System Connection Config Constants
 * @description_en Default endpoints for WHEP streaming, WebSocket telemetry, and fallback values
 * @description_zh 定義 WHEP WebRTC 串流端點、WebSocket 遙測位址、心跳頻率與重連機制常數
 */

// ========================================
// 預設服務網路端點 / Default Endpoints
// ========================================

export const DEFAULT_API_BASE_URL = 
  import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080';

export const DEFAULT_WHEP_BASE_URL = 
  import.meta.env.VITE_WHEP_BASE_URL || 'http://localhost:1984/api/webrtc';

export const DEFAULT_WS_TELEMETRY_URL = 
  import.meta.env.VITE_WS_TELEMETRY_URL || 'ws://localhost:8080/ws/telemetry';

export const DEFAULT_STREAM_VISIBLE = 
  import.meta.env.VITE_DEFAULT_STREAM_VISIBLE || 'cam_visible_main';

export const DEFAULT_STREAM_THERMAL = 
  import.meta.env.VITE_DEFAULT_STREAM_THERMAL || 'cam_thermal_main';

// ========================================
// WebSocket 心跳與重連參數 / Socket Heartbeat & Reconnect
// ========================================

/** 心跳間隔 (毫秒) - 每 5 秒發送 ping / Ping Interval: 5s */
export const WS_HEARTBEAT_INTERVAL_MS = 5000;

/** 心跳逾時判定 (毫秒) - 15 秒未收到 pong 主動重連 / Pong Timeout: 15s */
export const WS_PONG_TIMEOUT_MS = 15000;

/** 最大重連間隔 (毫秒) - 指數退避上限 10 秒 / Max backoff interval: 10s */
export const WS_MAX_RECONNECT_INTERVAL_MS = 10000;

/** 初始重連延遲 (毫秒) / Initial reconnect delay: 1s */
export const WS_INITIAL_RECONNECT_DELAY_MS = 1000;

// ========================================
// LERP 平滑插值係數 / LERP Smoothing Factors
// ========================================

/** 座標平滑因子 (0.0~1.0, 數值越小越平滑) / Coordinate smooth alpha */
export const LERP_ALPHA_COORDINATE = 0.18;

/** 溫度變化平滑因子 / Temperature smooth alpha */
export const LERP_ALPHA_TEMPERATURE = 0.12;

/** 標註框平滑因子 / Bounding box smooth alpha */
export const LERP_ALPHA_BBOX = 0.22;
