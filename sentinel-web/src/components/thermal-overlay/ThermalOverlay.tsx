/**
 * @file ThermalOverlay.tsx
 * @description HTML5 Canvas 60fps 動態標註畫布組件 / HTML5 Canvas 60fps Dynamic Thermal Overlay Component
 * @description_en Renders 60fps hardware-accelerated flame/smoke bboxes, max temperature crosshairs, and ROI rules
 * @description_zh 採用 HTML5 Canvas 與 requestAnimationFrame 保持 60fps 流暢渲染，繪製紅黃火煙框、最高溫十字游標與 ROI 區域
 */

import React, { useEffect, useRef } from 'react';
import { InterpolatedState, RoiRegion } from '@/types/telemetry';
import {
  COLOR_ALARM_RED,
  COLOR_ALARM_YELLOW,
  COLOR_TEMP_CYAN,
  COLOR_TEMP_HOT,
  COLOR_TEMP_ORANGE,
  TEMP_THRESHOLD_ALARM,
  TEMP_THRESHOLD_WARNING,
  CANVAS_FONT_FAMILY,
  CANVAS_CROSSHAIR_SIZE,
} from '@/constants/theme';
import { STRINGS } from '@/constants/strings';

// ========================================
// 組件屬性介面 / Component Props Interface
// ========================================

export interface ThermalOverlayProps {
  telemetryState: InterpolatedState;
  roiRegions?: RoiRegion[];
  showDetections?: boolean;
  showMaxTemp?: boolean;
  showRoi?: boolean;
  spectrumMode?: 'visible' | 'thermal';
  className?: string;
}

// ========================================
// 輔助繪圖函數 / Canvas Drawing Helpers
// ========================================

/** 繪製圓角矩形填色 / Draw Rounded Rectangle Fill */
const fillRoundedRect = (
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  radius: number
) => {
  ctx.beginPath();
  ctx.moveTo(x + radius, y);
  ctx.lineTo(x + w - radius, y);
  ctx.quadraticCurveTo(x + w, y, x + w, y + radius);
  ctx.lineTo(x + w, y + h - radius);
  ctx.quadraticCurveTo(x + w, y + h, x + w - radius, y + h);
  ctx.lineTo(x + radius, y + h);
  ctx.quadraticCurveTo(x, y + h, x, y + h - radius);
  ctx.lineTo(x, y + radius);
  ctx.quadraticCurveTo(x, y, x + radius, y);
  ctx.closePath();
  ctx.fill();
};

/** 繪製安防工業瞄準角標 / Draw Industrial Corner Brackets */
const drawCornerBrackets = (
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  length: number = 8
) => {
  // 左上角
  ctx.beginPath();
  ctx.moveTo(x, y + length);
  ctx.lineTo(x, y);
  ctx.lineTo(x + length, y);
  ctx.stroke();

  // 右上角
  ctx.beginPath();
  ctx.moveTo(x + w - length, y);
  ctx.lineTo(x + w, y);
  ctx.lineTo(x + w, y + length);
  ctx.stroke();

  // 左下角
  ctx.beginPath();
  ctx.moveTo(x, y + h - length);
  ctx.lineTo(x, y + h);
  ctx.lineTo(x + length, y + h);
  ctx.stroke();

  // 右下角
  ctx.beginPath();
  ctx.moveTo(x + w - length, y + h);
  ctx.lineTo(x + w, y + h);
  ctx.lineTo(x + w, y + h - length);
  ctx.stroke();
};

// ========================================
// 主組件實作 / Main Overlay Component
// ========================================

export const ThermalOverlay: React.FC<ThermalOverlayProps> = ({
  telemetryState,
  roiRegions = [],
  showDetections = true,
  showMaxTemp = true,
  showRoi = true,
  spectrumMode = 'thermal',
  className = '',
}) => {
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const containerRef = useRef<HTMLDivElement | null>(null);

  // 引用即時狀態以供 60fps 繪圖循環讀取
  const stateRef = useRef(telemetryState);
  stateRef.current = telemetryState;

  const propsRef = useRef({ showDetections, showMaxTemp, showRoi, roiRegions, spectrumMode });
  propsRef.current = { showDetections, showMaxTemp, showRoi, roiRegions, spectrumMode };

  // ========================================
  // 60fps Canvas 渲染循環 / 60fps Render Loop
  // ========================================
  useEffect(() => {
    let animId: number;

    const render = () => {
      const canvas = canvasRef.current;
      if (!canvas) {
        animId = requestAnimationFrame(render);
        return;
      }

      const ctx = canvas.getContext('2d');
      if (!ctx) {
        animId = requestAnimationFrame(render);
        return;
      }

      const dpr = window.devicePixelRatio || 1;
      const width = canvas.width / dpr;
      const height = canvas.height / dpr;

      // 嚴格重置縮放坐標系並按 CSS 邏輯像素繪製
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.clearRect(0, 0, width, height);

      const { detections } = stateRef.current;
      const {
        showDetections: visibleDetections,
        showMaxTemp: visibleMaxTemp,
        showRoi: visibleRoi,
        roiRegions: rois,
      } = propsRef.current;

      // ========================================
      // 視訊渲染視口黑邊 (Letterbox/Pillarbox) 補償計算
      // 依據 <video> 元素實際畫面比例 (16:9) 扣除上下或左右黑邊
      // ========================================
      let renderWidth = width;
      let renderHeight = height;
      let offsetX = 0;
      let offsetY = 0;

      const video = containerRef.current?.closest('.relative')?.querySelector('video');
      if (video && video.videoWidth > 0 && video.videoHeight > 0) {
        const videoRatio = video.videoWidth / video.videoHeight;
        const containerRatio = width / height;

        if (containerRatio > videoRatio) {
          // 容器較寬：視訊高度填滿，左右留黑邊 (Pillarbox)
          renderHeight = height;
          renderWidth = height * videoRatio;
          offsetX = (width - renderWidth) / 2;
          offsetY = 0;
        } else {
          // 容器較窄/較高 (例如雙光並排)：視訊寬度填滿，上下留黑邊 (Letterbox)
          renderWidth = width;
          renderHeight = width / videoRatio;
          offsetX = 0;
          offsetY = (height - renderHeight) / 2;
        }
      }

      // ----------------------------------------
      // 1. 繪製測溫 ROI 規則框 (點、線、多邊形)
      // ----------------------------------------
      if (visibleRoi && rois && rois.length > 0) {
        rois.forEach((roi) => {
          if (!roi.points || roi.points.length === 0) return;

          ctx.save();
          ctx.strokeStyle = roi.alarmActive ? COLOR_ALARM_RED : COLOR_TEMP_CYAN;
          ctx.lineWidth = 1.5;
          ctx.setLineDash([4, 4]);

          if (roi.type === 'point') {
            const p = roi.points[0];
            const px = offsetX + p.x * renderWidth;
            const py = offsetY + p.y * renderHeight;
            ctx.beginPath();
            ctx.arc(px, py, 5, 0, Math.PI * 2);
            ctx.stroke();
          } else if (roi.type === 'line' && roi.points.length >= 2) {
            ctx.beginPath();
            ctx.moveTo(offsetX + roi.points[0].x * renderWidth, offsetY + roi.points[0].y * renderHeight);
            for (let i = 1; i < roi.points.length; i++) {
              ctx.lineTo(offsetX + roi.points[i].x * renderWidth, offsetY + roi.points[i].y * renderHeight);
            }
            ctx.stroke();
          } else if (roi.type === 'polygon' && roi.points.length >= 3) {
            ctx.beginPath();
            ctx.moveTo(offsetX + roi.points[0].x * renderWidth, offsetY + roi.points[0].y * renderHeight);
            for (let i = 1; i < roi.points.length; i++) {
              ctx.lineTo(offsetX + roi.points[i].x * renderWidth, offsetY + roi.points[i].y * renderHeight);
            }
            ctx.closePath();
            ctx.fillStyle = roi.alarmActive ? 'rgba(220, 38, 38, 0.12)' : 'rgba(13, 148, 136, 0.08)';
            ctx.fill();
            ctx.stroke();
          }

          // 繪製 ROI 名稱標籤
          const labelX = offsetX + roi.points[0].x * renderWidth;
          const labelY = Math.max(offsetY + roi.points[0].y * renderHeight - 8, offsetY + 16);
          ctx.setLineDash([]);
          ctx.font = `11px ${CANVAS_FONT_FAMILY}`;
          ctx.fillStyle = roi.alarmActive ? COLOR_ALARM_RED : COLOR_TEMP_CYAN;
          ctx.fillText(`ROI: ${roi.name}`, labelX, labelY);

          ctx.restore();
        });
      }

      // ----------------------------------------
      // 2. 繪製 AI 火焰與煙霧識別框
      // ----------------------------------------
      if (visibleDetections && detections && detections.length > 0) {
        detections.forEach((det) => {
          const isFire = det.class === 'fire';
          const color = isFire ? COLOR_ALARM_RED : COLOR_ALARM_YELLOW;
          const labelPrefix = isFire ? STRINGS.LABEL_FLAME : STRINGS.LABEL_SMOKE;
          const percentText = `${labelPrefix} ${(det.confidence * 100).toFixed(0)}%`;

          const bx = offsetX + det.bbox.x * renderWidth;
          const by = offsetY + det.bbox.y * renderHeight;
          const bw = det.bbox.w * renderWidth;
          const bh = det.bbox.h * renderHeight;

          ctx.save();

          // 框體主體半透明描邊
          ctx.strokeStyle = color;
          ctx.lineWidth = 2;
          ctx.strokeRect(bx, by, bw, bh);

          // 四角鎖定標籤增強 (角標粗線條)
          ctx.lineWidth = 3;
          drawCornerBrackets(ctx, bx, by, bw, bh, Math.min(12, bw / 4, bh / 4));

          // 輕微半透明填充強調 (火焰為紅底、煙霧為黃底)
          ctx.fillStyle = isFire ? 'rgba(220, 38, 38, 0.08)' : 'rgba(245, 158, 11, 0.06)';
          ctx.fillRect(bx, by, bw, bh);

          // 標籤背景 (深底 + 彩色外邊)
          ctx.font = `bold 12px ${CANVAS_FONT_FAMILY}`;
          const textMetrics = ctx.measureText(percentText);
          const textWidth = textMetrics.width;
          const tagHeight = 20;
          const tagWidth = textWidth + 14;
          const tagX = bx;
          const tagY = Math.max(by - tagHeight, offsetY);

          // 標籤背景底色
          ctx.fillStyle = color;
          fillRoundedRect(ctx, tagX, tagY, tagWidth, tagHeight, 3);

          // 標籤文字
          ctx.fillStyle = '#FFFFFF';
          ctx.fillText(percentText, tagX + 7, tagY + 14);

          ctx.restore();
        });
      }

      // ----------------------------------------
      // 3. 繪製熱成像/可見光最高溫十字追蹤游標與即時溫度標籤
      // ----------------------------------------
      const targetPoint = (propsRef.current.spectrumMode === 'visible' && stateRef.current.maxTempPointVisible)
        ? stateRef.current.maxTempPointVisible
        : stateRef.current.maxTempPoint;

      if (visibleMaxTemp && targetPoint) {
        const cx = offsetX + targetPoint.x * renderWidth;
        const cy = offsetY + targetPoint.y * renderHeight;
        const temp = targetPoint.temp;

        // 判斷溫度色階
        let cursorColor = COLOR_TEMP_CYAN;
        if (temp >= TEMP_THRESHOLD_ALARM) {
          cursorColor = COLOR_TEMP_HOT;
        } else if (temp >= TEMP_THRESHOLD_WARNING) {
          cursorColor = COLOR_TEMP_ORANGE;
        }

        ctx.save();

        // 外層動態光暈圈 (高於 80°C 時加強光暈)
        ctx.beginPath();
        ctx.arc(cx, cy, 6, 0, Math.PI * 2);
        ctx.strokeStyle = cursorColor;
        ctx.lineWidth = 2;
        ctx.stroke();

        // 繪製瞄準十字線 (Crosshairs)
        const sz = CANVAS_CROSSHAIR_SIZE;
        ctx.beginPath();
        ctx.strokeStyle = cursorColor;
        ctx.lineWidth = 1.5;
        // 水平線 (保留中間鏤空)
        ctx.moveTo(cx - sz, cy);
        ctx.lineTo(cx - 4, cy);
        ctx.moveTo(cx + 4, cy);
        ctx.lineTo(cx + sz, cy);
        // 垂直線 (保留中間鏤空)
        ctx.moveTo(cx, cy - sz);
        ctx.lineTo(cx, cy - 4);
        ctx.moveTo(cx, cy + 4);
        ctx.lineTo(cx, cy + sz);
        ctx.stroke();

        // ----------------------------------------
        // 繪製半透明即時溫度懸浮標籤 (Pill Tag)
        // 優先置於十字游標正上方居中，避免遮擋熱斑紅心或造成向右偏斜錯覺
        // ----------------------------------------
        const tempText = `🔥 ${temp.toFixed(1)}°C`;
        ctx.font = `bold 12px ${CANVAS_FONT_FAMILY}`;
        const tempMetrics = ctx.measureText(tempText);
        const pillWidth = tempMetrics.width + 16;
        const pillHeight = 22;
        let pillX = cx - pillWidth / 2;
        let pillY = cy - sz - pillHeight - 6;

        // 若上方超出畫布渲染區則置於下方
        if (pillY < offsetY + 4) {
          pillY = cy + sz + 6;
        }
        pillX = Math.max(offsetX + 4, Math.min(pillX, offsetX + renderWidth - pillWidth - 4));

        // 膠囊標籤背景 (深黑半透明 + 邊框)
        ctx.fillStyle = 'rgba(11, 15, 23, 0.88)';
        fillRoundedRect(ctx, pillX, pillY, pillWidth, pillHeight, 4);

        ctx.strokeStyle = cursorColor;
        ctx.lineWidth = 1.2;
        ctx.beginPath();
        fillRoundedRect(ctx, pillX, pillY, pillWidth, pillHeight, 4);
        ctx.stroke();

        // 溫度文字繪製
        ctx.fillStyle = cursorColor;
        ctx.fillText(tempText, pillX + 8, pillY + 15);

        ctx.restore();
      }

      animId = requestAnimationFrame(render);
    };

    animId = requestAnimationFrame(render);

    return () => {
      cancelAnimationFrame(animId);
    };
  }, []);

  // ========================================
  // 自適應容器大小同步 / Canvas Resize Observer
  // ========================================
  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;

    const handleResize = () => {
      const canvas = canvasRef.current;
      if (!canvas || !container) return;

      const rect = container.getBoundingClientRect();
      const dpr = window.devicePixelRatio || 1;

      // 嚴格對齊實際物理像素，避免高分屏模糊
      canvas.width = Math.round(rect.width * dpr);
      canvas.height = Math.round(rect.height * dpr);
    };

    const observer = new ResizeObserver(() => {
      handleResize();
    });

    observer.observe(container);
    handleResize();

    return () => {
      observer.disconnect();
    };
  }, []);

  return (
    <div ref={containerRef} className={`absolute inset-0 pointer-events-none ${className}`}>
      <canvas
        ref={canvasRef}
        className="w-full h-full block pointer-events-none"
      />
    </div>
  );
};
