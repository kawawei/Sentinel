/**
 * @file alarm.ts
 * @description NFPA 72 警報狀態型別定義 / NFPA 72 Alarm State Type Definitions
 * @description_en Defines 5-state machine for fire warning according to NFPA 72 standards
 * @description_zh 定義符合 NFPA 72 標準之五階火災警報狀態機與警報層級型別
 */

// ========================================
// NFPA 72 五階狀態 / NFPA 72 5-State Machine
// ========================================

export type NFPAState = 
  | 'NORMAL'       // 正常待機 / Green Normal
  | 'SUPERVISORY'  // 異常預警 / Yellow Supervisory
  | 'TROUBLE'      // 設備故障 / Blue Trouble
  | 'ALARM'        // 火警觸發 / Red Fire Alarm
  | 'LATCHED';     // 硬體鎖存 / Latched (Requires Reset)

/** 警報來源類型 / Alarm Trigger Source */
export type AlarmTriggerSource = 'temperature' | 'flame' | 'smoke' | 'roi' | 'manual';

/** 警報事件資料結構 / Alarm Event Item */
export interface AlarmEvent {
  id: string;
  cameraId: string;
  cameraName: string;
  state: NFPAState;
  source: AlarmTriggerSource;
  temperature?: number;
  confidence?: number;
  message: string;
  timestamp: string;
  acknowledged: boolean;
  silenced: boolean;
}
