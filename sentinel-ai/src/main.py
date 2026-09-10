"""
@file main.py
@description Sentinel AI 視覺推論微服務主入口 / Sentinel AI Inference Worker Main Entrypoint
@description_en Continuously reads video frames from SHM, runs YOLO inference and flicker analysis, and streams IPC detections to Go core
@description_zh 連續讀取 POSIX 共享記憶體影像幀，執行 YOLO 辨識與火焰 8~15Hz 顫動分析，並經由 IPC 推送檢測結果至 Go 核心
"""

import os
import sys
import time
import json
import signal
import asyncio
import logging
from datetime import datetime, timezone
from typing import List, Optional, Dict, Any
import numpy as np
import cv2

# 導入內部模組
from shm_reader import (
    ShmReader,
    FrameMetadata,
    COLOR_FORMAT_YUV420P,
    COLOR_FORMAT_RGB24,
    COLOR_FORMAT_BGR24,
    SHM_PATH_DEFAULT,
)
from infer_engine import YoloInferEngine, InferenceResult, CLASS_FLAME_ID
from flicker_detector import FlameFlickerDetector

# ==============================================================================
# 日誌與環境變數設定 / Logging & Environment Configurations
# ==============================================================================
logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] [Sentinel-AI] %(message)s",
    datefmt="%Y-%m-%d %H:%M:%S",
)
logger = logging.getLogger("sentinel.ai.main")

SHM_PATH = os.getenv("SHM_PATH", SHM_PATH_DEFAULT)
CORE_WS_URL = os.getenv("CORE_WS_URL", "ws://sentinel-nvr-core:8080/ws/v1/internal/ai-telemetry")
CORE_HTTP_URL = os.getenv("CORE_HTTP_URL", "http://sentinel-nvr-core:8080/api/v1/internal/ai-events")
MODEL_PATH = os.getenv("MODEL_PATH", "models/yolov11_fire_smoke.onnx")
SIMULATION_MODE = os.getenv("SIMULATION_MODE", "0").lower() in ("1", "true", "yes")
CAMERA_ID_DEFAULT = os.getenv("CAMERA_ID_DEFAULT", "cam-001")


# ==============================================================================
# AI Worker 服務引擎主體 / AI Worker Service Engine Class
# ==============================================================================
class SentinelAiWorker:
    """
    Sentinel AI 推論工作進程主控制器
    Controls frame ingestion, inference pipeline, flicker validation, and core IPC
    """

    def __init__(self):
        self.running = False
        self.shm_reader: Optional[ShmReader] = None
        self.infer_engine: Optional[YoloInferEngine] = None
        self.flicker_detector: Optional[FlameFlickerDetector] = None
        self.track_counter = 1
        self.last_heartbeat_time = 0.0

    # ==========================================================================
    # 服務初始化與資源分配 / Initialization & Resource Allocation
    # ==========================================================================
    def initialize(self) -> None:
        """初始化共享記憶體、推論引擎與特徵分析器"""
        logger.info("正在初始化 Sentinel AI 邊緣推論微服務...")

        # 1. 建立或映射共享記憶體讀取器 (若無實體 SHM 則自動建置模擬檔案)
        self.shm_reader = ShmReader(shm_path=SHM_PATH, create_if_missing=True)

        # 2. 實例化 YOLO 目標檢測引擎
        self.infer_engine = YoloInferEngine(
            model_path=MODEL_PATH,
            conf_threshold=0.45,
            iou_threshold=0.45,
            force_simulation=SIMULATION_MODE,
        )

        # 3. 實例化火焰 8~15Hz 物理顫動特徵分析器
        self.flicker_detector = FlameFlickerDetector(
            window_size=32,
            fps_default=30.0,
            cleanup_ttl_sec=3.0,
        )

        logger.info("Sentinel AI 微服務核心元件初始化完畢 (模擬模式: %s)", self.infer_engine.is_simulation_mode)

    # ==========================================================================
    # 影像解碼適配 / Image Decode & Color Conversion
    # ==========================================================================
    @staticmethod
    def decode_frame(metadata: FrameMetadata, raw_buffer: np.ndarray) -> Optional[np.ndarray]:
        """
        將原始二進位像素緩衝轉換為 OpenCV BGR 格式
        Decode raw buffer to BGR ndarray based on color format
        """
        w, h = metadata.width, metadata.height
        if w <= 0 or h <= 0 or raw_buffer.size == 0:
            return None

        try:
            if metadata.color_format == COLOR_FORMAT_YUV420P:
                # 重新塑形為 YUV420p (h * 1.5, w)
                expected_size = int(w * h * 1.5)
                if raw_buffer.size < expected_size:
                    return None
                yuv = raw_buffer[:expected_size].reshape((int(h * 1.5), w))
                return cv2.cvtColor(yuv, cv2.COLOR_YUV2BGR_I420)

            elif metadata.color_format == COLOR_FORMAT_RGB24:
                expected_size = w * h * 3
                if raw_buffer.size < expected_size:
                    return None
                rgb = raw_buffer[:expected_size].reshape((h, w, 3))
                return cv2.cvtColor(rgb, cv2.COLOR_RGB2BGR)

            elif metadata.color_format == COLOR_FORMAT_BGR24:
                expected_size = w * h * 3
                if raw_buffer.size < expected_size:
                    return None
                return raw_buffer[:expected_size].reshape((h, w, 3))

            else:
                # 預設回退嘗試
                if raw_buffer.size >= w * h * 3:
                    return raw_buffer[: w * h * 3].reshape((h, w, 3))
                return None

        except Exception as e:
            logger.debug("影像解碼失敗: %s", e)
            return None

    # ==========================================================================
    # IPC 即時推播客戶端 / IPC Streaming Client (WebSocket & HTTP)
    # ==========================================================================
    async def dispatch_payload_to_core(self, payload: Dict[str, Any]) -> None:
        """
        將 AI 遙測檢測數據推送至 Go 核心 (支援 WebSocket 與 HTTP Client)
        Stream detection payload to Go backend core
        """
        payload_str = json.dumps(payload, ensure_ascii=False)

        # 優先嘗試透過 WebSocket 推播 (非阻塞)
        try:
            import websockets
            async with websockets.connect(CORE_WS_URL, close_timeout=1.0) as ws:
                await ws.send(payload_str)
                return
        except Exception:
            pass  # WebSocket 核心可能未連線，降級使用 HTTP

        # 降級嘗試透過 HTTP POST 傳送事件
        try:
            import requests
            headers = {"Content-Type": "application/json"}
            # 短逾時避免阻塞主循環
            loop = asyncio.get_event_loop()
            await loop.run_in_executor(
                None,
                lambda: requests.post(CORE_HTTP_URL, data=payload_str, headers=headers, timeout=0.2),
            )
        except Exception:
            pass  # 若 Go 核心尚未啟動則安靜跳過，不中斷 AI Worker

    # ==========================================================================
    # 主處理管線迴圈 / Main Processing Pipeline Loop
    # ==========================================================================
    async def run_loop(self) -> None:
        """連續讀取影像幀並執行推論與推送迴圈"""
        self.running = True
        logger.info("AI Worker 推論迴圈已啟動，開始監聽共享記憶體...")

        while self.running:
            now = time.time()

            # 1. 守護進程心跳：每 500ms 更新 SHM 頭部時間戳
            if (now - self.last_heartbeat_time) >= 0.5:
                now_ms = int(now * 1000)
                if self.shm_reader:
                    self.shm_reader.update_heartbeat(now_ms)
                self.last_heartbeat_time = now

            # 2. 自共享記憶體提取最新影像幀
            frame_item = self.shm_reader.get_latest_frame() if self.shm_reader else None

            if frame_item is None:
                # 佇列無新幀時微睡避開 CPU 忙碌自旋 (5ms)
                await asyncio.sleep(0.005)
                continue

            metadata, raw_buf = frame_item

            # 3. 像素解碼為 BGR
            bgr_frame = self.decode_frame(metadata, raw_buf)
            if bgr_frame is None:
                continue

            # 4. 執行 YOLO 推論管線 (Letterbox, Predict, NMS)
            detections: List[InferenceResult] = self.infer_engine.predict(bgr_frame)

            # 5. 火焰 8~15Hz 物理特徵檢測與假目標過濾
            valid_detections_payload = []
            frame_h, frame_w = bgr_frame.shape[:2]

            for det in detections:
                det.track_id = self.track_counter
                self.track_counter = (self.track_counter % 100000) + 1

                det_dict = det.to_dict()

                # 若目標為火焰，啟用 8~15Hz 顫動頻率分析
                if det.class_id == CLASS_FLAME_ID:
                    # 計算或提取輪廓面積與邊界周長
                    if det.contour is not None:
                        area = float(cv2.contourArea(det.contour))
                        peri = float(cv2.arcLength(det.contour, True))
                    else:
                        area = float(det.bbox[2] * frame_w * det.bbox[3] * frame_h)
                        peri = float(2 * (det.bbox[2] * frame_w + det.bbox[3] * frame_h))

                    flicker_res = self.flicker_detector.update(
                        track_id=det.track_id,
                        area=area,
                        perimeter=peri,
                        timestamp=now,
                    )

                    det_dict["flicker_freq_hz"] = round(flicker_res.dominant_frequency, 2)
                    det_dict["is_confirmed"] = flicker_res.is_real_flame

                    # 靜態假目標 (0Hz 且低波動) 抑制
                    if flicker_res.is_static_false_positive:
                        logger.debug("抑制靜態紅色假目標: track_id=%d, freq=%.1fHz", det.track_id, flicker_res.dominant_frequency)
                        continue

                    # 依顫動特徵調整置信度
                    det_dict["confidence"] = round(min(0.99, det.confidence * flicker_res.confidence_modifier), 4)

                valid_detections_payload.append(det_dict)

            # 6. 組裝 SPEC 4.1 標準遙測 Payload
            iso_now = datetime.now(timezone.utc).isoformat()
            telemetry_payload = {
                "camera_id": f"cam-{metadata.channel_id:03d}" if metadata.channel_id > 0 else CAMERA_ID_DEFAULT,
                "timestamp": iso_now,
                "pts_ms": metadata.pts,
                "channel_id": metadata.channel_id,
                "detections": valid_detections_payload,
            }

            # 7. 若有檢測目標，向 Go 核心廣播
            if valid_detections_payload:
                logger.info("檢測到目標: %s (通道: %d)", [d["class"] for d in valid_detections_payload], metadata.channel_id)
                await self.dispatch_payload_to_core(telemetry_payload)

            # 定期清理過期追蹤目標
            self.flicker_detector.cleanup_expired_tracks(now)

    # ==========================================================================
    # 服務停止與優雅釋放 / Stop & Graceful Teardown
    # ==========================================================================
    def stop(self) -> None:
        """優雅關閉 AI 推論進程"""
        logger.info("正在停止 Sentinel AI 微服務...")
        self.running = False
        if self.shm_reader:
            self.shm_reader.close()
            self.shm_reader = None
        logger.info("Sentinel AI 微服務已完全停止")


# ==============================================================================
# 進程訊號處理與啟動 / Main Execution & Signal Handling
# ==============================================================================
def main():
    worker = SentinelAiWorker()
    worker.initialize()

    loop = asyncio.new_event_loop()
    asyncio.set_event_loop(loop)

    def handle_signal(sig, frame):
        logger.info("收到中斷訊號 (%s)，即將終止微服務...", sig)
        worker.stop()
        loop.stop()

    signal.signal(signal.SIGINT, handle_signal)
    signal.signal(signal.SIGTERM, handle_signal)

    try:
        loop.run_until_complete(worker.run_loop())
    except KeyboardInterrupt:
        pass
    finally:
        worker.stop()
        loop.close()


if __name__ == "__main__":
    main()
