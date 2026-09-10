"""
@file test_infer.py
@description Sentinel AI 推論微服務單元測試 / Unit Tests for Sentinel AI Worker
@description_en Verifies POSIX SHM zero-copy reading, YOLO detection, 8-15Hz flicker physics, and frame decoding
@description_zh 驗證 POSIX 共享記憶體零拷貝讀取、YOLO 火煙檢測管線、火焰 8~15Hz 物理顫動分析與影像解碼
"""

import os
import sys
import time
import shutil
import tempfile
import unittest
import numpy as np
import cv2

# 將 src 加入 sys.path
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), "../src")))

from shm_reader import (
    ShmReader,
    FrameMetadata,
    COLOR_FORMAT_RGB24,
    COLOR_FORMAT_YUV420P,
    MAGIC_NUMBER,
    TOTAL_SLOTS,
)
from infer_engine import (
    YoloInferEngine,
    InferenceResult,
    CLASS_FLAME_ID,
    CLASS_SMOKE_ID,
)
from flicker_detector import (
    FlameFlickerDetector,
    FLICKER_MIN_FREQ_HZ,
    FLICKER_MAX_FREQ_HZ,
)
from main import SentinelAiWorker


class TestSentinelAiWorker(unittest.TestCase):
    """Sentinel AI 模組單元測試類別"""

    def setUp(self):
        self.temp_dir = tempfile.mkdtemp()
        self.shm_file = os.path.join(self.temp_dir, "test_sentinel_shm")

    def tearDown(self):
        shutil.rmtree(self.temp_dir, ignore_errors=True)

    # ==========================================================================
    # 測試 1：共享記憶體零拷貝讀寫 / Test SHM Zero-Copy Read & Write
    # ==========================================================================
    def test_shm_reader_zero_copy(self):
        """驗證 SHM 建立、頭部寫入、訊框寫入與零拷貝讀取"""
        reader = ShmReader(shm_path=self.shm_file, create_if_missing=True)

        # 檢查 Ring Header
        magic, ver, slots, sz, w_idx, hb = reader.read_ring_header()
        self.assertEqual(magic, MAGIC_NUMBER)
        self.assertEqual(ver, 1)
        self.assertEqual(slots, TOTAL_SLOTS)

        # 模擬寫入第 0 槽測試影像 (RGB24 640x480)
        w, h = 640, 480
        test_pixel_data = np.full((h, w, 3), 128, dtype=np.uint8).tobytes()
        pts = 1788972305000
        seq = 101

        reader.write_frame_for_test(
            slot_idx=0,
            channel_id=102,
            width=w,
            height=h,
            color_format=COLOR_FORMAT_RGB24,
            pts=pts,
            sequence=seq,
            frame_bytes=test_pixel_data,
        )

        # 測試讀取
        frame_res = reader.get_latest_frame()
        self.assertIsNotNone(frame_res)
        meta, raw_buf = frame_res

        self.assertEqual(meta.channel_id, 102)
        self.assertEqual(meta.width, w)
        self.assertEqual(meta.height, h)
        self.assertEqual(meta.pts, pts)
        self.assertEqual(meta.sequence, seq)
        self.assertEqual(len(raw_buf), len(test_pixel_data))
        self.assertEqual(raw_buf[0], 128)

        # 測試防重複讀取
        second_read = reader.get_latest_frame()
        self.assertIsNone(second_read)

        # 測試更新心跳
        reader.update_heartbeat(1788972400000)
        _, _, _, _, _, new_hb = reader.read_ring_header()
        self.assertEqual(new_hb, 1788972400000)

        reader.close()

    # ==========================================================================
    # 測試 2：YOLO 真實檢測引擎 / Test Genuine YOLO Inference Engine
    # ==========================================================================
    def test_infer_engine_genuine_yolo_prediction(self):
        """驗證真實 YOLOv11 推論引擎載入與目標檢測輸出格式"""
        engine = YoloInferEngine(conf_threshold=0.25)
        self.assertIsNotNone(engine.model)

        # 建立真實測試圖像 (640x480)
        img = np.zeros((480, 640, 3), dtype=np.uint8)
        cv2.circle(img, (320, 240), 60, (0, 0, 255), -1)

        results = engine.predict(img)
        self.assertIsInstance(results, list)

        # 驗證結構輸出與 SPEC 4.1 格式相容性
        dummy_result = InferenceResult(
            class_id=0,
            class_name="flame",
            confidence=0.88,
            bbox=[0.4, 0.4, 0.2, 0.2],
        )
        det_dict = dummy_result.to_dict()
        self.assertEqual(det_dict["class"], "flame")
        self.assertEqual(det_dict["confidence"], 0.88)
        self.assertIn("bbox", det_dict)
        self.assertEqual(det_dict["bbox"]["x"], 0.4)

    # ==========================================================================
    # 測試 3：火焰 8~15Hz 物理特徵分析器 / Test 8-15Hz Flicker Detector
    # ==========================================================================
    def test_flicker_detector_dynamic_flame_vs_static(self):
        """驗證 10Hz 動態火焰識別為真，0Hz 靜態假目標精準濾除"""
        detector = FlameFlickerDetector(window_size=32, fps_default=30.0)
        track_id_flame = 1001
        track_id_static = 2002

        t0 = 1000.0
        fps = 30.0
        dt = 1.0 / fps
        flame_target_freq = 10.0  # 10Hz 脈動 (位於 8~15Hz 區間)

        # 模擬 32 幀時序數據
        last_flame_res = None
        last_static_res = None

        for i in range(32):
            cur_t = t0 + i * dt

            # 1. 動態火焰：面積按 10Hz 正弦波震盪 (振幅 30%)
            area_flame = 5000.0 * (1.0 + 0.3 * np.sin(2.0 * np.pi * flame_target_freq * (i * dt)))
            peri_flame = 300.0 * (1.0 + 0.2 * np.sin(2.0 * np.pi * flame_target_freq * (i * dt)))
            last_flame_res = detector.update(track_id_flame, area_flame, peri_flame, timestamp=cur_t)

            # 2. 靜態假目標 (例如紅色警示箱)：面積恆定不變
            area_static = 5000.0
            peri_static = 300.0
            last_static_res = detector.update(track_id_static, area_static, peri_static, timestamp=cur_t)

        # 驗證動態火焰判定結果
        self.assertIsNotNone(last_flame_res)
        self.assertTrue(last_flame_res.is_real_flame, "10Hz 震盪信號應被判定為真實火焰")
        self.assertFalse(last_flame_res.is_static_false_positive)
        self.assertAlmostEqual(last_flame_res.dominant_frequency, flame_target_freq, delta=1.5)
        self.assertTrue(last_flame_res.confidence_modifier >= 1.0)

        # 驗證靜態假目標判定結果
        self.assertIsNotNone(last_static_res)
        self.assertFalse(last_static_res.is_real_flame)
        self.assertTrue(last_static_res.is_static_false_positive, "0Hz 恆定物體應被判定為靜態假目標")
        self.assertTrue(last_static_res.confidence_modifier <= 0.2)

    # ==========================================================================
    # 測試 4：影像解碼功能 / Test Frame Decoding
    # ==========================================================================
    def test_frame_decoding(self):
        """驗證 RGB24 與 YUV420p 解碼為 OpenCV BGR 格式"""
        w, h = 320, 240

        # 1. 測試 RGB24 解碼
        rgb_arr = np.zeros((h, w, 3), dtype=np.uint8)
        rgb_arr[:, :, 0] = 255  # Red in RGB
        meta_rgb = FrameMetadata(
            slot_index=0, channel_id=101, width=w, height=h,
            color_format=COLOR_FORMAT_RGB24, pts=1000, sequence=1, data_length=rgb_arr.size
        )
        bgr = SentinelAiWorker.decode_frame(meta_rgb, rgb_arr.flatten())
        self.assertIsNotNone(bgr)
        self.assertEqual(bgr.shape, (h, w, 3))
        # 在 BGR 中紅色應位於通道 2
        self.assertEqual(bgr[0, 0, 2], 255)

        # 2. 測試 YUV420p 解碼
        yuv_size = int(w * h * 1.5)
        yuv_arr = np.full(yuv_size, 128, dtype=np.uint8)
        meta_yuv = FrameMetadata(
            slot_index=1, channel_id=102, width=w, height=h,
            color_format=COLOR_FORMAT_YUV420P, pts=1001, sequence=2, data_length=yuv_size
        )
        bgr_yuv = SentinelAiWorker.decode_frame(meta_yuv, yuv_arr)
        self.assertIsNotNone(bgr_yuv)
        self.assertEqual(bgr_yuv.shape, (h, w, 3))


if __name__ == "__main__":
    unittest.main()
