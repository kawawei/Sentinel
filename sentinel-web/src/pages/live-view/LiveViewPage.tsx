/**
 * @file LiveViewPage.tsx
 * @description 雙光即時戰情展示頁面 / Dual-Spectrum Live War Room Page
 * @description_en Live view page featuring WHEP WebRTC video, 60fps thermal/AI canvas, and NFPA 72 status indicators
 * @description_zh 雙光即時戰情頁面，整合 WebRTC WHEP 低延遲播放、60fps Canvas 標註圖層與 NFPA 72 狀態儀表板
 */

import React, { useState, useMemo } from 'react';
import { WhepPlayer } from '@/components/video-player';
import { ThermalOverlay } from '@/components/thermal-overlay';
import { ActionButton } from '@/components/button';
import { useAlarmSocket } from '@/hooks/use-alarm-socket';
import { ViewLayoutMode } from '@/types/camera';
import { NFPAState } from '@/types/alarm';
import { RoiRegion } from '@/types/telemetry';
import {
  DEFAULT_WHEP_BASE_URL,
  DEFAULT_STREAM_VISIBLE,
  DEFAULT_STREAM_THERMAL,
  DEFAULT_WS_TELEMETRY_URL,
} from '@/constants/config';
import { STRINGS } from '@/constants/strings';
import {
  ShieldAlert,
  Flame,
  Layers,
  Crosshair,
  Maximize2,
  Tv,
  LayoutGrid,
  Radio,
  Sliders,
} from 'lucide-react';

// ========================================
// 預設測溫 ROI 規則範例 / Demo ROI Regions
// ========================================

const DEFAULT_ROI_REGIONS: RoiRegion[] = [
  {
    id: 'roi-1',
    name: '變壓器 A 區 (Transformer A)',
    type: 'polygon',
    points: [
      { x: 0.35, y: 0.20 },
      { x: 0.65, y: 0.20 },
      { x: 0.68, y: 0.60 },
      { x: 0.32, y: 0.60 },
    ],
    warningTemp: 60.0,
    alarmTemp: 80.0,
    alarmActive: true,
  },
];

// ========================================
// 主頁面組件實作 / Main Page Component
// ========================================

export const LiveViewPage: React.FC = () => {
  // 佈局模式：單畫面、雙光並排、子母畫面
  const [layoutMode, setLayoutMode] = useState<ViewLayoutMode>('single');

  // 畫布圖層可見度開關
  const [showDetections, setShowDetections] = useState<boolean>(true);
  const [showMaxTemp, setShowMaxTemp] = useState<boolean>(true);
  const [showRoi, setShowRoi] = useState<boolean>(true);

  // 子母畫面主副對調狀態
  const [pipSwapped, setPipSwapped] = useState<boolean>(false);

  // 串流端點構建
  const visibleWhepUrl = `${DEFAULT_WHEP_BASE_URL}?src=${DEFAULT_STREAM_VISIBLE}`;
  const thermalWhepUrl = `${DEFAULT_WHEP_BASE_URL}?src=${DEFAULT_STREAM_THERMAL}`;

  // WebSocket 遙測與 LERP 平滑插值 Hook (純真實後端通道)
  const { status: socketStatus, interpolatedState } = useAlarmSocket({
    url: DEFAULT_WS_TELEMETRY_URL,
  });

  // 當前最高溫數值
  const currentMaxTemp = interpolatedState.maxTempPoint?.temp ?? 28.5;

  // 計算 NFPA 72 狀態
  const nfpaState = useMemo<NFPAState>(() => {
    const hasFlame = interpolatedState.detections.some((d) => d.class === 'fire' && d.confidence > 0.8);
    if (hasFlame || currentMaxTemp >= 80.0) {
      return 'ALARM';
    }
    if (currentMaxTemp >= 60.0) {
      return 'SUPERVISORY';
    }
    if (socketStatus === 'disconnected') {
      return 'TROUBLE';
    }
    return 'NORMAL';
  }, [currentMaxTemp, interpolatedState.detections, socketStatus]);

  // NFPA 燈號與文字顏色對照
  const nfpaBadge = useMemo(() => {
    switch (nfpaState) {
      case 'ALARM':
        return {
          bg: 'bg-red-950/80 border-red-600/80 text-red-300 shadow-red-950/60',
          dot: 'bg-red-500 animate-ping',
          text: STRINGS.NFPA_ALARM,
        };
      case 'SUPERVISORY':
        return {
          bg: 'bg-amber-950/80 border-amber-600/80 text-amber-300 shadow-amber-950/60',
          dot: 'bg-amber-500 animate-pulse',
          text: STRINGS.NFPA_SUPERVISORY,
        };
      case 'TROUBLE':
        return {
          bg: 'bg-blue-950/80 border-blue-600/80 text-blue-300',
          dot: 'bg-blue-500',
          text: STRINGS.NFPA_TROUBLE,
        };
      default:
        return {
          bg: 'bg-emerald-950/60 border-emerald-700/60 text-emerald-300',
          dot: 'bg-emerald-400',
          text: STRINGS.NFPA_NORMAL,
        };
    }
  }, [nfpaState]);

  return (
    <div className="flex flex-col h-screen w-screen bg-[#0B0F17] text-slate-100 select-none overflow-hidden">
      {/* ========================================
          頂部即時狀態列 / Top Real-time Header
          ======================================== */}
      <header className="flex-shrink-0 h-14 bg-[#111827] border-b border-[#1E293B] px-4 flex items-center justify-between z-20">
        {/* 左側：系統標題與相機連線狀態 */}
        <div className="flex items-center gap-3">
          <div className="flex items-center gap-2">
            <div className="w-8 h-8 rounded bg-teal-950 border border-teal-600 flex items-center justify-center text-teal-400">
              <ShieldAlert className="w-5 h-5" />
            </div>
            <div>
              <h1 className="text-sm font-bold tracking-wide text-slate-100 flex items-center gap-2">
                <span>SENTINEL</span>
                <span className="text-xs px-1.5 py-0.5 rounded bg-slate-800 border border-slate-700 text-teal-400 font-mono">
                  NVR V1.0
                </span>
              </h1>
              <p className="text-[10px] text-slate-400 -mt-0.5">TPV-IASW-M3-D (192.168.18.64)</p>
            </div>
          </div>

          <div className="h-4 w-px bg-slate-800 mx-2" />

          {/* 相機在線狀態標記 */}
          <div className="flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-slate-900 border border-slate-700 text-xs font-mono">
            <span className="w-2 h-2 rounded-full bg-emerald-500 animate-pulse" />
            <span className="text-slate-300">{STRINGS.CAMERA_ONLINE}</span>
          </div>

          {/* WebSocket 遙測狀態 */}
          <div className="flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-slate-900 border border-slate-700 text-xs font-mono">
            <Radio className={`w-3 h-3 ${socketStatus === 'connected' ? 'text-teal-400' : 'text-amber-400'}`} />
            <span className="text-slate-400 text-[11px]">
              WebSocket ({socketStatus})
            </span>
          </div>
        </div>

        {/* 右側：NFPA 狀態、即時溫度看板、控制開關 */}
        <div className="flex items-center gap-3">
          {/* 即時最高溫看板 */}
          <div
            className={`flex items-center gap-2 px-3 py-1 rounded-md border font-mono transition-colors duration-300 ${
              currentMaxTemp >= 80.0
                ? 'bg-red-950/70 border-red-600 text-red-300 shadow-md shadow-red-950/50 animate-pulse'
                : currentMaxTemp >= 60.0
                ? 'bg-amber-950/60 border-amber-600 text-amber-300'
                : 'bg-teal-950/50 border-teal-700/60 text-teal-300'
            }`}
          >
            <Flame className="w-4 h-4 text-orange-500" />
            <span className="text-xs text-slate-400">{STRINGS.STATUS_MAX_TEMP}:</span>
            <span className="text-sm font-bold tracking-wider">{currentMaxTemp.toFixed(1)}°C</span>
          </div>

          {/* NFPA 72 警報狀態指示燈 */}
          <div
            className={`flex items-center gap-2 px-3 py-1 rounded-md border text-xs font-bold shadow-md transition-all duration-300 ${nfpaBadge.bg}`}
          >
            <span className={`w-2 h-2 rounded-full ${nfpaBadge.dot}`} />
            <span className="tracking-wide">{nfpaBadge.text}</span>
          </div>

          <div className="h-4 w-px bg-slate-800 mx-1" />

          {/* 佈局切換按鈕群組 */}
          <div className="flex items-center bg-slate-900 p-0.5 rounded-md border border-slate-800">
            <ActionButton
              label={STRINGS.LAYOUT_SINGLE}
              icon={<Maximize2 className="w-3.5 h-3.5" />}
              size="sm"
              variant="ghost"
              active={layoutMode === 'single'}
              onClick={() => setLayoutMode('single')}
            />
            <ActionButton
              label={STRINGS.LAYOUT_SIDE_BY_SIDE}
              icon={<LayoutGrid className="w-3.5 h-3.5" />}
              size="sm"
              variant="ghost"
              active={layoutMode === 'side-by-side'}
              onClick={() => setLayoutMode('side-by-side')}
            />
            <ActionButton
              label={STRINGS.LAYOUT_PIP}
              icon={<Tv className="w-3.5 h-3.5" />}
              size="sm"
              variant="ghost"
              active={layoutMode === 'pip'}
              onClick={() => setLayoutMode('pip')}
            />
          </div>
        </div>
      </header>

      {/* ========================================
          主畫布視窗區 / Main Canvas Screen Area
          ======================================== */}
      <main className="flex-1 relative overflow-hidden p-3 flex flex-col gap-2">
        <div className="flex-1 relative w-full h-full">
          {/* 模式一：單一可見光主畫面 (附 60fps ThermalOverlay) */}
          {layoutMode === 'single' && (
            <div className="w-full h-full relative">
              <WhepPlayer
                streamUrl={visibleWhepUrl}
                streamName={STRINGS.VISIBLE_LIGHT}
                className="w-full h-full"
              >
                <ThermalOverlay
                  telemetryState={interpolatedState}
                  roiRegions={DEFAULT_ROI_REGIONS}
                  showDetections={showDetections}
                  showMaxTemp={showMaxTemp}
                  showRoi={showRoi}
                  spectrumMode="visible"
                />
              </WhepPlayer>
            </div>
          )}

          {/* 模式二：雙光並排視圖 (Side-by-Side) */}
          {layoutMode === 'side-by-side' && (
            <div className="w-full h-full grid grid-cols-2 gap-3">
              {/* 左側：可見光串流 + 標註層 (使用雙光單應性映射點位) */}
              <div className="w-full h-full relative">
                <WhepPlayer
                  streamUrl={visibleWhepUrl}
                  streamName={STRINGS.VISIBLE_LIGHT}
                  className="w-full h-full"
                >
                  <ThermalOverlay
                    telemetryState={interpolatedState}
                    roiRegions={DEFAULT_ROI_REGIONS}
                    showDetections={showDetections}
                    showMaxTemp={showMaxTemp}
                    showRoi={showRoi}
                    spectrumMode="visible"
                  />
                </WhepPlayer>
              </div>

              {/* 右側：熱成像串流 + 標註層 (使用熱成像原生測溫點位) */}
              <div className="w-full h-full relative">
                <WhepPlayer
                  streamUrl={thermalWhepUrl}
                  streamName={STRINGS.THERMAL_INFRARED}
                  className="w-full h-full"
                >
                  <ThermalOverlay
                    telemetryState={interpolatedState}
                    roiRegions={DEFAULT_ROI_REGIONS}
                    showDetections={false} // 熱成像端僅繪製十字游標與 ROI
                    showMaxTemp={showMaxTemp}
                    showRoi={showRoi}
                    spectrumMode="thermal"
                  />
                </WhepPlayer>
              </div>
            </div>
          )}

          {/* 模式三：子母畫面視圖 (PIP) */}
          {layoutMode === 'pip' && (
            <div className="w-full h-full relative">
              {/* 底層全幅主畫面 */}
              <div className="w-full h-full relative">
                <WhepPlayer
                  streamUrl={pipSwapped ? thermalWhepUrl : visibleWhepUrl}
                  streamName={pipSwapped ? STRINGS.THERMAL_INFRARED : STRINGS.VISIBLE_LIGHT}
                  className="w-full h-full"
                >
                  <ThermalOverlay
                    telemetryState={interpolatedState}
                    roiRegions={DEFAULT_ROI_REGIONS}
                    showDetections={!pipSwapped && showDetections}
                    showMaxTemp={showMaxTemp}
                    showRoi={showRoi}
                    spectrumMode={pipSwapped ? 'thermal' : 'visible'}
                  />
                </WhepPlayer>
              </div>

              {/* 右下角浮動子畫面 (點擊可主副切換) */}
              <div
                onClick={() => setPipSwapped(!pipSwapped)}
                className="absolute bottom-4 right-4 w-80 h-48 rounded-lg overflow-hidden border-2 border-teal-500/80 shadow-2xl shadow-black/80 cursor-pointer hover:border-teal-400 transition-transform active:scale-95 z-30 group"
                title="點擊切換主副畫面"
              >
                <WhepPlayer
                  streamUrl={pipSwapped ? visibleWhepUrl : thermalWhepUrl}
                  streamName={pipSwapped ? STRINGS.VISIBLE_LIGHT : STRINGS.THERMAL_INFRARED}
                  className="w-full h-full"
                  showOverlayStats={false}
                />
                <div className="absolute top-1 left-1 px-1.5 py-0.5 rounded bg-black/70 text-[10px] text-teal-300 font-mono">
                  {pipSwapped ? '可見光 (點擊切換)' : '熱成像 (點擊切換)'}
                </div>
              </div>
            </div>
          )}
        </div>

        {/* ========================================
            底部工具操作列 / Bottom Action Toolbar
            ======================================== */}
        <footer className="flex-shrink-0 h-12 bg-[#111827] border border-[#1E293B] rounded-lg px-4 flex items-center justify-between z-20 shadow-lg">
          {/* 左側：圖層切換開關 */}
          <div className="flex items-center gap-2">
            <span className="text-xs text-slate-400 font-semibold flex items-center gap-1.5 mr-2">
              <Layers className="w-3.5 h-3.5 text-teal-400" />
              畫布圖層控制:
            </span>

            <ActionButton
              label={STRINGS.TOGGLE_AI_BOX}
              icon={<ShieldAlert className="w-3.5 h-3.5" />}
              size="sm"
              active={showDetections}
              variant="secondary"
              onClick={() => setShowDetections(!showDetections)}
            />

            <ActionButton
              label={STRINGS.TOGGLE_TEMP_CURSOR}
              icon={<Crosshair className="w-3.5 h-3.5" />}
              size="sm"
              active={showMaxTemp}
              variant="secondary"
              onClick={() => setShowMaxTemp(!showMaxTemp)}
            />

            <ActionButton
              label={STRINGS.TOGGLE_ROI}
              icon={<Sliders className="w-3.5 h-3.5" />}
              size="sm"
              active={showRoi}
              variant="secondary"
              onClick={() => setShowRoi(!showRoi)}
            />
          </div>

          {/* 右側：硬體加速與效能監控標籤 */}
          <div className="flex items-center gap-3">
            <div className="flex items-center gap-2 text-[11px] font-mono text-emerald-400 bg-emerald-950/40 border border-emerald-800/50 px-2.5 py-1 rounded">
              <span className="w-2 h-2 rounded-full bg-emerald-400 animate-pulse" />
              <span>YOLOv11 原生推論</span>
            </div>

            <div className="h-4 w-px bg-slate-800" />

            <div className="text-[11px] font-mono text-slate-400 flex items-center gap-3">
              <span>渲染引擎: <span className="text-teal-400 font-bold">Canvas 60fps</span></span>
              <span>平滑演算法: <span className="text-teal-400 font-bold">LERP</span></span>
              <span>協商協議: <span className="text-teal-400 font-bold">WHEP</span></span>
            </div>
          </div>
        </footer>
      </main>
    </div>
  );
};
