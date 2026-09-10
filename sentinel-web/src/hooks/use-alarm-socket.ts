/**
 * @file use-alarm-socket.ts
 * @description WebSocket 遙測數據監聽與 LERP 平滑插值 Hook / WebSocket Telemetry and LERP Interpolation Hook
 * @description_en Connects to telemetry stream, parses AI/thermal payloads, and applies LERP smoothing
 * @description_zh 負責連線 WebSocket 遙測頻道、心跳維護、斷線重連，並以 LERP 線性插值平滑十字游標與目標框
 */

import { useEffect, useRef, useState, useCallback } from 'react';
import {
  TelemetryFrame,
  InterpolatedState,
  MaxTempPoint,
  DetectionItem,
} from '@/types/telemetry';
import {
  DEFAULT_WS_TELEMETRY_URL,
  WS_MAX_RECONNECT_INTERVAL_MS,
  WS_INITIAL_RECONNECT_DELAY_MS,
  LERP_ALPHA_COORDINATE,
  LERP_ALPHA_TEMPERATURE,
  LERP_ALPHA_BBOX,
} from '@/constants/config';

// ========================================
// 狀態與選項型別 / Types
// ========================================

export type SocketConnectionStatus = 'connecting' | 'connected' | 'reconnecting' | 'disconnected';

export interface UseAlarmSocketOptions {
  url?: string;
  onFrameReceived?: (frame: TelemetryFrame) => void;
}

export interface UseAlarmSocketReturn {
  status: SocketConnectionStatus;
  rawFrame: TelemetryFrame | null;
  interpolatedState: InterpolatedState;
  reconnect: () => void;
  disconnect: () => void;
}

// ========================================
// 初始狀態常量 / Initial Defaults
// ========================================

const INITIAL_MAX_TEMP: MaxTempPoint = {
  x: 0.5,
  y: 0.5,
  temp: 28.5,
};

const INITIAL_STATE: InterpolatedState = {
  maxTempPoint: INITIAL_MAX_TEMP,
  detections: [],
  timestamp: Date.now(),
};

// ========================================
// 輔助 LERP 運算函數 / LERP Helper Functions
// ========================================

/** 單維度線性插值 / 1D Linear Interpolation */
const lerp = (start: number, end: number, alpha: number): number => {
  return start + (end - start) * alpha;
};

// ========================================
// 主 Hook 實作 / Main Hook Implementation
// ========================================

export const useAlarmSocket = ({
  url = DEFAULT_WS_TELEMETRY_URL,
  onFrameReceived,
}: UseAlarmSocketOptions = {}): UseAlarmSocketReturn => {
  const [status, setStatus] = useState<SocketConnectionStatus>('connecting');
  const [rawFrame, setRawFrame] = useState<TelemetryFrame | null>(null);
  const [interpolatedState, setInterpolatedState] = useState<InterpolatedState>(INITIAL_STATE);

  // WebSocket 引用
  const socketRef = useRef<WebSocket | null>(null);

  // 平滑插值目標與當前緩存
  const targetStateRef = useRef<InterpolatedState>(INITIAL_STATE);
  const currentInterpRef = useRef<InterpolatedState>(INITIAL_STATE);
  const hasReceivedFirstFrameRef = useRef<boolean>(false);
  const animationFrameIdRef = useRef<number | null>(null);

  // ========================================
  // 60fps LERP 插值運算循環 / 60fps LERP Animation Loop
  // ========================================
  useEffect(() => {
    const updateInterpolation = () => {
      const target = targetStateRef.current;
      const current = currentInterpRef.current;

      // 1. 最高溫十字游標座標與溫度插值 (熱成像空間)
      const smoothX = lerp(current.maxTempPoint.x, target.maxTempPoint.x, LERP_ALPHA_COORDINATE);
      const smoothY = lerp(current.maxTempPoint.y, target.maxTempPoint.y, LERP_ALPHA_COORDINATE);
      const smoothTemp = lerp(current.maxTempPoint.temp, target.maxTempPoint.temp, LERP_ALPHA_TEMPERATURE);

      // 1.1 可見光雙光單應性映射點位平滑插值 (可見光空間)
      let smoothVisPoint = target.maxTempPointVisible;
      if (target.maxTempPointVisible && current.maxTempPointVisible) {
        smoothVisPoint = {
          x: lerp(current.maxTempPointVisible.x, target.maxTempPointVisible.x, LERP_ALPHA_COORDINATE),
          y: lerp(current.maxTempPointVisible.y, target.maxTempPointVisible.y, LERP_ALPHA_COORDINATE),
          temp: Number(lerp(current.maxTempPointVisible.temp, target.maxTempPointVisible.temp, LERP_ALPHA_TEMPERATURE).toFixed(1)),
        };
      }

      // 2. AI 檢測框平滑插值 (按 track_id 或索引比對)
      const smoothedDetections: DetectionItem[] = target.detections.map((targetDet, index) => {
        const prevDet = current.detections[index];
        if (!prevDet) {
          return targetDet;
        }

        return {
          ...targetDet,
          confidence: lerp(prevDet.confidence, targetDet.confidence, LERP_ALPHA_BBOX),
          bbox: {
            x: lerp(prevDet.bbox.x, targetDet.bbox.x, LERP_ALPHA_BBOX),
            y: lerp(prevDet.bbox.y, targetDet.bbox.y, LERP_ALPHA_BBOX),
            w: lerp(prevDet.bbox.w, targetDet.bbox.w, LERP_ALPHA_BBOX),
            h: lerp(prevDet.bbox.h, targetDet.bbox.h, LERP_ALPHA_BBOX),
          },
        };
      });

      const nextState: InterpolatedState = {
        maxTempPoint: {
          x: smoothX,
          y: smoothY,
          temp: Number(smoothTemp.toFixed(1)),
        },
        maxTempPointVisible: smoothVisPoint,
        detections: smoothedDetections,
        timestamp: Date.now(),
      };

      currentInterpRef.current = nextState;
      setInterpolatedState(nextState);

      animationFrameIdRef.current = requestAnimationFrame(updateInterpolation);
    };

    animationFrameIdRef.current = requestAnimationFrame(updateInterpolation);

    return () => {
      if (animationFrameIdRef.current) {
        cancelAnimationFrame(animationFrameIdRef.current);
      }
    };
  }, []);

  // 回調保存於 Ref 避免閉包刷新
  const onFrameReceivedRef = useRef(onFrameReceived);
  onFrameReceivedRef.current = onFrameReceived;

  // ========================================
  // 連線管理與生命週期 / Connection Lifecycle
  // ========================================
  useEffect(() => {
    let isMounted = true;
    let wsInstance: WebSocket | null = null;
    let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
    let reconnectDelay = WS_INITIAL_RECONNECT_DELAY_MS;

    const establishConnection = () => {
      if (!isMounted) return;

      setStatus('connecting');

      try {
        wsInstance = new WebSocket(url);
        socketRef.current = wsInstance;

        wsInstance.onopen = () => {
          if (!isMounted) {
            wsInstance?.close();
            return;
          }
          setStatus('connected');
          reconnectDelay = WS_INITIAL_RECONNECT_DELAY_MS;
        };

        wsInstance.onmessage = (event: MessageEvent) => {
          if (!isMounted) return;
          try {
            const rawPayload = typeof event.data === 'string' ? event.data : '';
            // 支援以換行分隔之 NDJSON 多幀粘包防護
            const lines = rawPayload.split('\n').map((l) => l.trim()).filter(Boolean);

            for (const line of lines) {
              const rawData = JSON.parse(line);

              // 遙測數據幀解析
              if (rawData.max_temp_point || rawData.detections !== undefined) {
                const frame: TelemetryFrame = {
                  camera_id: rawData.camera_id || 'cam-001',
                  channel_id: rawData.channel_id ?? 1,
                  timestamp: rawData.timestamp || new Date().toISOString(),
                  pts_ms: rawData.pts_ms,
                  max_temp_point: {
                    x: rawData.max_temp_point?.x ?? 0.5,
                    y: rawData.max_temp_point?.y ?? 0.5,
                    temp: rawData.max_temp ?? 0,
                  },
                  max_temp_point_visible: rawData.max_temp_point_visible
                    ? {
                        x: rawData.max_temp_point_visible.x,
                        y: rawData.max_temp_point_visible.y,
                        temp: rawData.max_temp ?? 0,
                      }
                    : undefined,
                  min_temp: rawData.min_temp,
                  avg_temp: rawData.avg_temp,
                  detections: rawData.detections || [],
                  roi_regions: rawData.roi_regions || [],
                  alert_active: rawData.alert_active || false,
                };

                setRawFrame(frame);
                if (onFrameReceivedRef.current) {
                  onFrameReceivedRef.current(frame);
                }

                // 更新 LERP 目標值
                targetStateRef.current = {
                  maxTempPoint: frame.max_temp_point,
                  maxTempPointVisible: frame.max_temp_point_visible,
                  detections: frame.detections,
                  timestamp: Date.now(),
                };

                // 首次接收數據時直接瞬態對齊，避免從預設 (0.5, 0.5) 緩慢插值導致游標卡在中間藍色區域
                if (!hasReceivedFirstFrameRef.current) {
                  hasReceivedFirstFrameRef.current = true;
                  currentInterpRef.current = {
                    maxTempPoint: frame.max_temp_point,
                    maxTempPointVisible: frame.max_temp_point_visible,
                    detections: frame.detections,
                    timestamp: Date.now(),
                  };
                  setInterpolatedState(currentInterpRef.current);
                }
              }
            }
          } catch (err: unknown) {
            console.warn('[Telemetry Socket] Failed to parse payload chunk:', err);
          }
        };

        wsInstance.onclose = () => {
          if (!isMounted) return;
          setStatus('reconnecting');

          // 指數退避重連 (1s, 2s, 4s, 上限 10s)
          const delay = reconnectDelay;
          reconnectDelay = Math.min(reconnectDelay * 2, WS_MAX_RECONNECT_INTERVAL_MS);

          reconnectTimer = setTimeout(() => {
            establishConnection();
          }, delay);
        };

        wsInstance.onerror = (err: Event) => {
          if (!isMounted) return;
          console.warn('[Telemetry Socket] Error event:', err);
        };

      } catch (err: unknown) {
        console.error('[Telemetry Socket] Connect exception:', err);
        if (isMounted) {
          setStatus('disconnected');
        }
      }
    };

    establishConnection();

    return () => {
      isMounted = false;
      if (reconnectTimer) {
        clearTimeout(reconnectTimer);
      }
      if (wsInstance) {
        const targetWs = wsInstance;
        targetWs.onopen = null;
        targetWs.onmessage = null;
        targetWs.onerror = null;
        targetWs.onclose = null;
        if (targetWs.readyState === WebSocket.OPEN) {
          targetWs.close();
        } else if (targetWs.readyState === WebSocket.CONNECTING) {
          targetWs.onopen = () => {
            targetWs.close();
          };
        }
      }
    };
  }, [url]);

  const disconnect = useCallback(() => {
    if (socketRef.current) {
      socketRef.current.close();
    }
    setStatus('disconnected');
  }, []);

  return {
    status,
    rawFrame,
    interpolatedState,
    reconnect: () => {
      if (socketRef.current) {
        socketRef.current.close();
      }
    },
    disconnect,
  };
};
