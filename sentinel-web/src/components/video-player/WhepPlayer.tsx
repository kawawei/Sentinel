/**
 * @file WhepPlayer.tsx
 * @description WebRTC WHEP 低延遲視訊播放器組件 / WebRTC WHEP Low-Latency Video Player Component
 * @description_en Low-latency (<300ms) video player utilizing WHEP protocol with auto-reconnect and muted autoplay
 * @description_zh 採用 IETF WHEP 協議之超低延遲視訊播放器，支援靜音自動播放、連線狀態指示與失敗重試
 */

import React, { useEffect, useRef } from 'react';
import { useWebrtcStream, WhepConnectionState } from '@/hooks/use-webrtc-stream';
import { STRINGS } from '@/constants/strings';
import { ActionButton } from '@/components/button';
import { AlertTriangle, RefreshCw, Video } from 'lucide-react';

// ========================================
// 組件屬性介面 / Component Props Interface
// ========================================

export interface WhepPlayerProps {
  streamUrl: string;
  streamName?: string;
  className?: string;
  muted?: boolean;
  autoPlay?: boolean;
  showOverlayStats?: boolean;
  onStateChange?: (state: WhepConnectionState) => void;
  children?: React.ReactNode;
}

// ========================================
// 主組件實作 / Main Player Component
// ========================================

export const WhepPlayer: React.FC<WhepPlayerProps> = ({
  streamUrl,
  streamName = STRINGS.VISIBLE_LIGHT,
  className = '',
  muted = true,
  autoPlay = true,
  showOverlayStats = true,
  onStateChange,
  children,
}) => {
  const videoRef = useRef<HTMLVideoElement | null>(null);

  const { streamState, mediaStream, restart } = useWebrtcStream({
    streamUrl,
    autoConnect: true,
  });

  // 綁定遠端 MediaStream 至 <video>
  useEffect(() => {
    if (videoRef.current) {
      if (mediaStream) {
        videoRef.current.srcObject = mediaStream;
        videoRef.current.play().catch((err: unknown) => {
          console.warn('[WhepPlayer] Autoplay prevented:', err);
        });
      } else {
        videoRef.current.srcObject = null;
      }
    }
  }, [mediaStream]);

  // 傳遞狀態變更回調
  useEffect(() => {
    if (onStateChange) {
      onStateChange(streamState);
    }
  }, [streamState, onStateChange]);

  return (
    <div className={`relative w-full h-full bg-[#0B0F17] overflow-hidden rounded-lg border border-slate-800 ${className}`}>
      {/* 底層視訊渲染標籤 / Video element */}
      <video
        ref={videoRef}
        muted={muted}
        autoPlay={autoPlay}
        playsInline
        onLoadedMetadata={(e) => {
          (e.target as HTMLVideoElement).play().catch(() => {});
        }}
        onCanPlay={(e) => {
          (e.target as HTMLVideoElement).play().catch(() => {});
        }}
        className="w-full h-full object-contain bg-black"
      />

      {/* 覆蓋層容器 (例如 Canvas 畫布) / Overlay Layer Container */}
      {children && (
        <div className="absolute inset-0 pointer-events-none">
          {children}
        </div>
      )}

      {/* 串流標頭資訊浮層 / Top Information Header */}
      {showOverlayStats && (
        <div className="absolute top-2 left-2 flex items-center gap-2 px-2.5 py-1 rounded bg-black/60 backdrop-blur-sm border border-slate-700/60 text-xs font-mono select-none pointer-events-auto">
          <div
            className={`w-2 h-2 rounded-full ${
              streamState === 'connected'
                ? 'bg-emerald-500 animate-pulse'
                : streamState === 'connecting'
                ? 'bg-amber-500 animate-pulse'
                : 'bg-red-500'
            }`}
          />
          <span className="text-slate-200 font-semibold">{streamName}</span>
          <span className="text-teal-400 border-l border-slate-700 pl-2">
            {STRINGS.SUB_300MS}
          </span>
        </div>
      )}

      {/* 連線中與載入動畫 / Connecting Overlay */}
      {streamState === 'connecting' && (
        <div className="absolute inset-0 flex flex-col items-center justify-center bg-black/70 backdrop-blur-xs text-slate-300 gap-3 select-none">
          <RefreshCw className="w-8 h-8 text-teal-400 animate-spin" />
          <p className="text-sm font-medium tracking-wide">{STRINGS.STREAM_CONNECTING}</p>
        </div>
      )}

      {/* 連線失敗或離線重連提示 / Disconnected or Error Overlay */}
      {(streamState === 'failed' || streamState === 'disconnected') && (
        <div className="absolute inset-0 flex flex-col items-center justify-center bg-black/80 backdrop-blur-sm text-slate-300 gap-3 p-4 select-none">
          <div className="w-12 h-12 rounded-full bg-red-950/80 border border-red-800/80 flex items-center justify-center text-red-400">
            <AlertTriangle className="w-6 h-6" />
          </div>
          <div className="text-center">
            <p className="text-sm font-semibold text-red-200">{STRINGS.STREAM_ERROR}</p>
            <p className="text-xs text-slate-400 mt-1">{streamUrl}</p>
          </div>
          <ActionButton
            label={STRINGS.RECONNECT_STREAM}
            icon={<RefreshCw className="w-4 h-4" />}
            variant="primary"
            size="sm"
            onClick={restart}
          />
        </div>
      )}

      {/* 待機佔位符 (若未開始連線) / Idle Placeholder */}
      {streamState === 'idle' && (
        <div className="absolute inset-0 flex flex-col items-center justify-center bg-slate-950/90 text-slate-500 gap-2 select-none">
          <Video className="w-10 h-10 stroke-1 text-slate-600" />
          <span className="text-xs">{STRINGS.FALLBACK_PLACEHOLDER}</span>
        </div>
      )}
    </div>
  );
};
