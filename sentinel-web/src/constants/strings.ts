/**
 * @file strings.ts
 * @description UI 介面文字常數字典 / UI Text Constant Dictionary
 * @description_en Avoids hardcoding strings throughout the frontend application
 * @description_zh 統一管理戰情控制台所有繁體中文與英文介面字串，嚴格避免硬編碼
 */

// ========================================
// 戰情中心介面文字 / Live War Room UI Strings
// ========================================

export const STRINGS = {
  APP_TITLE: 'Sentinel 智慧雙光火災與煙霧預警系統',
  WAR_ROOM_HEADER: '即時戰情中心 (Live War Room)',
  CAMERA_ONLINE: '在線 (Online)',
  CAMERA_OFFLINE: '離線 (Offline)',
  CAMERA_RECONNECTING: '重連中 (Reconnecting)',
  CAMERA_TROUBLE: '異常 (Trouble)',

  // 串流標籤
  VISIBLE_LIGHT: '可見光主串流 (Visible Stream)',
  THERMAL_INFRARED: '熱成像副串流 (Thermal Stream)',
  WEBRTC_WHEP_STREAM: 'WebRTC WHEP 低延遲視訊',

  // 狀態欄
  STATUS_MAX_TEMP: '即時最高溫',
  STATUS_NFPA_STATE: 'NFPA 72 狀態',
  STATUS_LATENCY: '低延遲通訊',
  SUB_300MS: '< 300ms',

  // NFPA 72 狀態文字
  NFPA_NORMAL: '待機正常 (NORMAL)',
  NFPA_SUPERVISORY: '高溫預警 (SUPERVISORY)',
  NFPA_TROUBLE: '設備故障 (TROUBLE)',
  NFPA_ALARM: '火警警報 (ALARM)',
  NFPA_LATCHED: '硬體鎖存 (LATCHED)',

  // 佈局切換
  LAYOUT_SINGLE: '單畫面',
  LAYOUT_SIDE_BY_SIDE: '雙光並排',
  LAYOUT_PIP: '子母畫面 (PIP)',

  // 控制按鈕與開關
  TOGGLE_AI_BOX: 'AI 檢測框',
  TOGGLE_TEMP_CURSOR: '最高溫追蹤',
  TOGGLE_ROI: 'ROI 測溫規則',
  TOGGLE_SIMULATE: '遙測模擬器',
  RECONNECT_STREAM: '重新連線',
  STREAM_CONNECTING: 'WebRTC WHEP 建立中...',
  STREAM_ERROR: '串流連線失敗，點擊重新嘗試',
  FALLBACK_PLACEHOLDER: '等待串流就緒或無可見光輸入...',

  // AI 標註文字
  LABEL_FLAME: 'Flame',
  LABEL_SMOKE: 'Smoke',
  LABEL_MAX_TEMP_PREFIX: '🔥',
} as const;
