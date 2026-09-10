"""
@file flicker_detector.py
@description 火焰 8~15Hz 邊界高頻顫動特徵分析器 / Flame 8-15Hz Flicker Frequency Analyzer
@description_en Analyzes temporal boundary and contour area flicker frequency (8-15Hz) to filter optical false positives
@description_zh 實作火焰輪廓面積與邊界動態時序頻率分析，提取 8~15Hz 物理顫動特徵並排除 0Hz 靜態假目標
"""

import time
import logging
from collections import deque
from dataclasses import dataclass, field
from typing import Dict, List, Optional, Tuple
import numpy as np

logger = logging.getLogger("sentinel.ai.flicker")

# ==============================================================================
# 物理特徵參數常數 / Physical Feature Constants
# ==============================================================================
FLICKER_MIN_FREQ_HZ = 8.0     # 火焰固有脈動最低頻率
FLICKER_MAX_FREQ_HZ = 15.0    # 火焰固有脈動最高頻率
STATIC_FREQ_MAX_HZ = 1.5      # 靜態假目標頻率上限 (0 ~ 1.5Hz)
MIN_WINDOW_FRAMES = 16        # 進行 FFT 分析之最小幀數
DEFAULT_WINDOW_FRAMES = 32    # 滑動窗口分析長度
ENERGY_RATIO_THRESHOLD = 0.30 # 8~15Hz 頻帶能量佔比閾值
MIN_RELATIVE_VARIANCE = 0.015 # 面積相對波動變異數下限 (排除極平穩物體)


@dataclass
class FlickerAnalysisResult:
    """
    顫動頻率分析結果
    Flicker Analysis Output
    """
    track_id: int
    dominant_frequency: float     # 主頻率 (Hz)
    energy_ratio_8_15: float      # 8~15Hz 區間能量佔比 (0.0 ~ 1.0)
    is_real_flame: bool           # 是否確認為真實動態火焰
    is_static_false_positive: bool# 是否為靜態假目標 (如紅色油漆、警示物)
    confidence_modifier: float    # 置信度修正乘數 (0.0 ~ 1.0)


@dataclass
class TrackSignalBuffer:
    """
    單一追蹤目標的時序信號緩衝區
    Temporal Signal Buffer for a Single Tracked Target
    """
    track_id: int
    max_len: int = DEFAULT_WINDOW_FRAMES
    timestamps: deque = field(default_factory=lambda: deque(maxlen=DEFAULT_WINDOW_FRAMES))
    areas: deque = field(default_factory=lambda: deque(maxlen=DEFAULT_WINDOW_FRAMES))
    perimeters: deque = field(default_factory=lambda: deque(maxlen=DEFAULT_WINDOW_FRAMES))
    last_seen: float = field(default_factory=time.time)

    def append(self, timestamp: float, area: float, perimeter: float) -> None:
        self.timestamps.append(timestamp)
        self.areas.append(float(area))
        self.perimeters.append(float(perimeter))
        self.last_seen = timestamp


# ==============================================================================
# 火焰顫動分析器主類別 / Flame Flicker Detector Class
# ==============================================================================
class FlameFlickerDetector:
    """
    火焰 8~15Hz 邊界高頻顫動分析器
    Analyzes flicker frequency of flame candidates using FFT spectral analysis
    """

    def __init__(
        self,
        window_size: int = DEFAULT_WINDOW_FRAMES,
        fps_default: float = 30.0,
        cleanup_ttl_sec: float = 3.0,
    ):
        self.window_size = window_size
        self.fps_default = fps_default
        self.cleanup_ttl_sec = cleanup_ttl_sec
        self.tracks: Dict[int, TrackSignalBuffer] = {}

    # ==========================================================================
    # 目標時序特徵更新 / Update Target Temporal Features
    # ==========================================================================
    def update(
        self,
        track_id: int,
        area: float,
        perimeter: float,
        timestamp: Optional[float] = None,
    ) -> FlickerAnalysisResult:
        """
        記錄單一追蹤目標當前幀的特徵並執行頻率分析
        Record current frame contour features and perform frequency analysis
        """
        now = timestamp if timestamp is not None else time.time()

        if track_id not in self.tracks:
            self.tracks[track_id] = TrackSignalBuffer(
                track_id=track_id,
                max_len=self.window_size,
                timestamps=deque(maxlen=self.window_size),
                areas=deque(maxlen=self.window_size),
                perimeters=deque(maxlen=self.window_size),
                last_seen=now,
            )

        buf = self.tracks[track_id]
        buf.append(now, area, perimeter)

        return self._analyze_track(buf)

    # ==========================================================================
    # 頻譜分析與 8~15Hz 判定 / Spectral FFT Analysis & 8-15Hz Classification
    # ==========================================================================
    def _analyze_track(self, buf: TrackSignalBuffer) -> FlickerAnalysisResult:
        """
        對時序信號進行去直流與 FFT 頻譜分析
        FFT spectral analysis on normalized area signals
        """
        n = len(buf.areas)
        track_id = buf.track_id

        # 若累積影格不足，回傳評估狀態 (不濾除亦不確認)
        if n < MIN_WINDOW_FRAMES:
            return FlickerAnalysisResult(
                track_id=track_id,
                dominant_frequency=0.0,
                energy_ratio_8_15=0.0,
                is_real_flame=False,
                is_static_false_positive=False,
                confidence_modifier=0.8,
            )

        # 計算採樣頻率 Fs
        dt_list = [buf.timestamps[i] - buf.timestamps[i - 1] for i in range(1, n)]
        avg_dt = np.mean(dt_list) if dt_list else (1.0 / self.fps_default)
        if avg_dt <= 0:
            avg_dt = 1.0 / self.fps_default
        fs = 1.0 / avg_dt

        # 信號向量化 (結合面積與周長特徵)
        area_arr = np.array(buf.areas, dtype=np.float64)
        mean_area = np.mean(area_arr)

        if mean_area <= 1e-3:
            return FlickerAnalysisResult(
                track_id=track_id,
                dominant_frequency=0.0,
                energy_ratio_8_15=0.0,
                is_real_flame=False,
                is_static_false_positive=True,
                confidence_modifier=0.0,
            )

        # 計算面積相對波動度 (標準差 / 平均值)
        std_area = np.std(area_arr)
        relative_variance = std_area / mean_area

        # 若相對波動度極小，直接判定為靜態物體 (0Hz 假目標)
        if relative_variance < MIN_RELATIVE_VARIANCE:
            return FlickerAnalysisResult(
                track_id=track_id,
                dominant_frequency=0.0,
                energy_ratio_8_15=0.0,
                is_real_flame=False,
                is_static_false_positive=True,
                confidence_modifier=0.1,
            )

        # 去直流分量 (Detrending)
        signal = area_arr - mean_area

        # 套用 Hanning 窗以抑制頻譜邊界洩漏
        window = np.hanning(n)
        windowed_signal = signal * window

        # 快速傅立葉變換 (FFT)
        fft_vals = np.fft.rfft(windowed_signal)
        fft_freqs = np.fft.rfftfreq(n, d=avg_dt)
        psd = np.abs(fft_vals) ** 2  # 功率譜密度

        # 排除 0Hz 直流分量
        psd[0] = 0.0

        total_energy = np.sum(psd)
        if total_energy <= 1e-6:
            return FlickerAnalysisResult(
                track_id=track_id,
                dominant_frequency=0.0,
                energy_ratio_8_15=0.0,
                is_real_flame=False,
                is_static_false_positive=True,
                confidence_modifier=0.1,
            )

        # 尋找主頻率
        max_idx = np.argmax(psd)
        dom_freq = float(fft_freqs[max_idx])

        # 計算 8~15Hz 頻帶能量
        band_mask = (fft_freqs >= FLICKER_MIN_FREQ_HZ) & (fft_freqs <= FLICKER_MAX_FREQ_HZ)
        band_energy = np.sum(psd[band_mask])
        energy_ratio = float(band_energy / total_energy)

        # 判定邏輯：
        # 1. 真實火焰：主頻在 8~15Hz 區間，或 8~15Hz 能量佔比達到顯著閾值
        # 2. 靜態假目標：主頻 <= 1.5Hz 且能量佔比低
        is_in_band = FLICKER_MIN_FREQ_HZ <= dom_freq <= FLICKER_MAX_FREQ_HZ
        is_real_flame = (is_in_band and energy_ratio >= ENERGY_RATIO_THRESHOLD) or (energy_ratio >= 0.45)
        is_static = (dom_freq <= STATIC_FREQ_MAX_HZ) and (energy_ratio < 0.15)

        # 動態修正置信度
        if is_real_flame:
            conf_mod = min(1.2, 1.0 + energy_ratio * 0.2)
        elif is_static:
            conf_mod = 0.2
        else:
            conf_mod = 0.7

        return FlickerAnalysisResult(
            track_id=track_id,
            dominant_frequency=dom_freq,
            energy_ratio_8_15=energy_ratio,
            is_real_flame=is_real_flame,
            is_static_false_positive=is_static,
            confidence_modifier=conf_mod,
        )

    # ==========================================================================
    # 過期追蹤資料清理 / Cleanup Inactive Tracks
    # ==========================================================================
    def cleanup_expired_tracks(self, current_time: Optional[float] = None) -> int:
        """清理超過 TTL 未更新之追蹤實例"""
        now = current_time if current_time is not None else time.time()
        expired_ids = [
            tid for tid, buf in self.tracks.items()
            if (now - buf.last_seen) > self.cleanup_ttl_sec
        ]
        for tid in expired_ids:
            del self.tracks[tid]
        return len(expired_ids)
