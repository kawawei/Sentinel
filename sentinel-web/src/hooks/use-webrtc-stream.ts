/**
 * @file use-webrtc-stream.ts
 * @description WebRTC WHEP 低延遲串流連線 Hook / WebRTC WHEP Stream Hook
 * @description_en Handles WHEP SDP Offer/Answer negotiation lifecycle with go2rtc gateway
 * @description_zh 負責與 go2rtc 媒體伺服器執行 WHEP (RFC 8829) SDP Offer/Answer 協商，實現 <300ms 超低延遲
 */

import { useEffect, useRef, useState, useCallback } from 'react';

// ========================================
// 狀態與配置型別定義 / Types
// ========================================

export type WhepConnectionState = 
  | 'idle' 
  | 'connecting' 
  | 'connected' 
  | 'disconnected' 
  | 'failed';

export interface UseWebrtcStreamOptions {
  streamUrl: string;
  autoConnect?: boolean;
  onTrack?: (stream: MediaStream) => void;
  onError?: (error: Error) => void;
}

export interface UseWebrtcStreamReturn {
  streamState: WhepConnectionState;
  mediaStream: MediaStream | null;
  connect: () => Promise<void>;
  disconnect: () => void;
  restart: () => Promise<void>;
}

// ========================================
// 主 Hook 實作 / Main Hook Implementation
// ========================================

export const useWebrtcStream = ({
  streamUrl,
  autoConnect = true,
  onTrack,
  onError,
}: UseWebrtcStreamOptions): UseWebrtcStreamReturn => {
  const [streamState, setStreamState] = useState<WhepConnectionState>('idle');
  const [mediaStream, setMediaStream] = useState<MediaStream | null>(null);

  const pcRef = useRef<RTCPeerConnection | null>(null);
  const abortControllerRef = useRef<AbortController | null>(null);

  // ========================================
  // 斷開連線與資源釋放 / Teardown & Disconnect
  // ========================================
  const disconnect = useCallback(() => {
    if (abortControllerRef.current) {
      abortControllerRef.current.abort();
      abortControllerRef.current = null;
    }

    if (pcRef.current) {
      pcRef.current.ontrack = null;
      pcRef.current.oniceconnectionstatechange = null;
      pcRef.current.onconnectionstatechange = null;
      pcRef.current.close();
      pcRef.current = null;
    }

    setMediaStream(null);
    setStreamState('disconnected');
  }, []);

  // ========================================
  // 發起 WHEP SDP 協商 / Connect via WHEP SDP
  // ========================================
  const connect = useCallback(async () => {
    if (!streamUrl) return;

    disconnect();
    setStreamState('connecting');

    const abortController = new AbortController();
    abortControllerRef.current = abortController;

    try {
      // 1. 初始化 WebRTC PeerConnection (標準低延遲直連配置)
      const pc = new RTCPeerConnection({
        iceServers: [],
        bundlePolicy: 'max-bundle',
      });
      pcRef.current = pc;

      // 2. 新增音訊與視訊只收收發器 (recvonly)
      pc.addTransceiver('video', { direction: 'recvonly' });
      pc.addTransceiver('audio', { direction: 'recvonly' });

      // 3. 監聽遠端媒體串流到達
      pc.ontrack = (event: RTCTrackEvent) => {
        let stream = event.streams && event.streams[0];
        if (!stream) {
          stream = new MediaStream([event.track]);
        }
        setMediaStream(stream);
        setStreamState('connected');
        if (onTrack) onTrack(stream);
      };

      // 4. 連線狀態監聽
      pc.onconnectionstatechange = () => {
        const state = pc.connectionState;
        if (state === 'connected') {
          setStreamState('connected');
          // 保底策略：若 ontrack 未包裝完整 stream，主動從 transceivers 提取有效 tracks
          const tracks = pc.getTransceivers()
            .filter((tr) => tr.currentDirection === 'recvonly' || tr.direction === 'recvonly')
            .map((tr) => tr.receiver.track)
            .filter(Boolean);
          if (tracks.length > 0) {
            const fallbackStream = new MediaStream(tracks);
            setMediaStream((curr) => curr || fallbackStream);
          }
        } else if (state === 'failed' || state === 'closed') {
          setStreamState('failed');
        } else if (state === 'disconnected') {
          setStreamState('disconnected');
        }
      };

      // 5. 建立 SDP Offer
      const offer = await pc.createOffer();
      await pc.setLocalDescription(offer);

      // 等待 ICE gathering 完成或發送本機 offer
      // WHEP 標準支援立即 POST localDescription.sdp
      const sdpOffer = pc.localDescription?.sdp || offer.sdp;

      // 6. HTTP POST SDP 交換 (直連 sentinel-media go2rtc)
      const response = await fetch(streamUrl, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/sdp',
        },
        body: sdpOffer,
        signal: abortController.signal,
      });

      if (!response.ok) {
        throw new Error(`WHEP negotiation failed with HTTP ${response.status}: ${response.statusText}`);
      }

      // 7. 解析 Answer SDP 並套用至 PeerConnection
      const answerSdp = await response.text();
      await pc.setRemoteDescription({
        type: 'answer',
        sdp: answerSdp,
      });

    } catch (err: unknown) {
      if (abortController.signal.aborted) return;
      const error = err instanceof Error ? err : new Error(String(err));
      console.error('[WebRTC WHEP] Connection error:', error);
      setStreamState('failed');
      if (onError) onError(error);
    }
  }, [streamUrl, disconnect, onTrack, onError]);

  // ========================================
  // 重新啟動串流 / Restart Stream
  // ========================================
  const restart = useCallback(async () => {
    disconnect();
    await connect();
  }, [disconnect, connect]);

  // 生命週期自動連線
  useEffect(() => {
    if (autoConnect && streamUrl) {
      connect();
    }
    return () => {
      disconnect();
    };
  }, [streamUrl, autoConnect, connect, disconnect]);

  return {
    streamState,
    mediaStream,
    connect,
    disconnect,
    restart,
  };
};
