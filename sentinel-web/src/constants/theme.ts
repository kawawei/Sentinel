/**
 * @file theme.ts
 * @description 安防工業風主題常數 / Security Industrial Theme Constants
 * @description_en Color tokens, font families, and visual thresholds for canvas overlays
 * @description_zh 定義深曜石黑戰情主題色碼、畫布覆蓋層繪圖顏色與警報閥值常數
 */

// ========================================
// 顏色色碼常數 / Color Tokens
// ========================================

export const COLOR_OBSIDIAN_BG = '#0B0F17';
export const COLOR_OBSIDIAN_SURFACE = '#111827';
export const COLOR_OBSIDIAN_BORDER = '#1E293B';
export const COLOR_OBSIDIAN_BORDER_LIGHT = '#334155';

export const COLOR_ALARM_RED = '#DC2626';     // 火警紅 Flame BBox & Critical
export const COLOR_ALARM_YELLOW = '#F59E0B';  // 警示黃 Smoke BBox & Supervisory
export const COLOR_ALARM_BLUE = '#2563EB';    // 故障藍 Trouble
export const COLOR_ALARM_GREEN = '#10B981';   // 正常綠 Normal

export const COLOR_TEMP_CYAN = '#0D9488';     // 測溫青 ROI & Normal Temp
export const COLOR_TEMP_ORANGE = '#EA580C';   // 高溫橙 Warning Temp
export const COLOR_TEMP_HOT = '#EF4444';      // 極熱紅 Critical Hot (>80°C)

// ========================================
// 溫度警告閥值常數 / Temperature Thresholds
// ========================================

export const TEMP_THRESHOLD_WARNING = 60.0; // 預警溫度 60°C
export const TEMP_THRESHOLD_ALARM = 80.0;   // 警報溫度 80°C

// ========================================
// 畫布動態渲染樣式常數 / Canvas Render Styles
// ========================================

export const CANVAS_FONT_FAMILY = 'JetBrains Mono, Fira Code, monospace, sans-serif';
export const CANVAS_FONT_SIZE_LABEL = 12;
export const CANVAS_FONT_SIZE_TEMP = 13;
export const CANVAS_CROSSHAIR_SIZE = 14;
export const CANVAS_BBOX_LINE_WIDTH = 2;
