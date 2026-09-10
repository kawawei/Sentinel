"""
@file shm_reader.py
@description POSIX 共享記憶體零拷貝讀取器 / POSIX Shared Memory Zero-Copy Reader
@description_en Implements zero-copy video frame reading from /dev/shm ring buffer using NumPy and POSIX SHM
@description_zh 實作自 /dev/shm/sentinel_frame_ring 環形隊列透過 NumPy 零拷貝提取影像幀頭部與像素資料
"""

import os
import sys
import mmap
import struct
import logging
from typing import Optional, Tuple, NamedTuple
import numpy as np

# 嘗試導入 posix_ipc，若環境未安裝或為特定平台則提供 Fallback
try:
    import posix_ipc
    HAS_POSIX_IPC = True
except ImportError:
    HAS_POSIX_IPC = False

logger = logging.getLogger("sentinel.ai.shm")

# ==============================================================================
# 常數與二進位協定定義 / Constants & Binary Protocol Definitions
# ==============================================================================
SHM_NAME_DEFAULT = "/sentinel_frame_ring"
SHM_PATH_DEFAULT = "/dev/shm/sentinel_frame_ring"
MAGIC_NUMBER = 0x534E544C  # 'SNTL' in ASCII

# 105MB 環形隊列總大小與 32 個 Slot
TOTAL_SHM_SIZE = 105 * 1024 * 1024  # 110,100,480 bytes
TOTAL_SLOTS = 32
RING_HEADER_SIZE = 256
SLOT_HEADER_SIZE = 64
SLOT_TOTAL_SIZE = (TOTAL_SHM_SIZE - RING_HEADER_SIZE) // TOTAL_SLOTS  # 3,440,632 bytes
SLOT_PAYLOAD_MAX = SLOT_TOTAL_SIZE - SLOT_HEADER_SIZE

# 色彩空間格式列舉
COLOR_FORMAT_YUV420P = 0
COLOR_FORMAT_RGB24 = 1
COLOR_FORMAT_BGR24 = 2

# Slot 狀態列舉
SLOT_STATE_FREE = 0
SLOT_STATE_WRITING = 1
SLOT_STATE_READY = 2
SLOT_STATE_READING = 3

# 二進位封裝格式
# RingHeader: uint32 magic, uint32 version, uint32 total_slots, uint32 slot_size, uint32 write_index, int64 heartbeat
RING_HEADER_FMT = "=IIIIIq"  # 28 bytes + padding up to 256
# SlotHeader: uint32 magic, uint32 state, uint32 channel_id, uint32 width, uint32 height, uint32 color_fmt, uint64 pts, uint32 length, uint64 seq
SLOT_HEADER_FMT = "=IIIIIIQI Q"  # 44 bytes + padding up to 64


class FrameMetadata(NamedTuple):
    slot_index: int
    channel_id: int
    width: int
    height: int
    color_format: int
    pts: int
    sequence: int
    data_length: int


class ShmReader:
    """
    POSIX 共享記憶體零拷貝影像幀讀取器
    Zero-Copy Frame Reader for Sentinel POSIX Shared Memory
    """

    def __init__(self, shm_path: str = SHM_PATH_DEFAULT, create_if_missing: bool = False):
        self.shm_path = shm_path
        self.create_if_missing = create_if_missing
        self.mmap_obj: Optional[mmap.mmap] = None
        self.shm_ipc = None
        self.fd: Optional[int] = None
        self.last_read_sequence = -1
        self._initialize_shm()

    # ==========================================================================
    # 共享記憶體初始化與映射 / Shared Memory Initialization & Mapping
    # ==========================================================================
    def _initialize_shm(self) -> None:
        """
        初始化並映射共享記憶體區段
        Initialize and map shared memory segment
        """
        try:
            # 優先嘗試 /dev/shm 實體路徑
            if os.path.exists(self.shm_path):
                self.fd = os.open(self.shm_path, os.O_RDWR)
                self.mmap_obj = mmap.mmap(self.fd, TOTAL_SHM_SIZE, mmap.MAP_SHARED, mmap.PROT_READ | mmap.PROT_WRITE)
                logger.info("成功映射檔案路徑共享記憶體: %s", self.shm_path)
                return
        except Exception as e:
            logger.debug("無法直接開啟檔案路徑 %s: %s", self.shm_path, e)

        # 其次嘗試 posix_ipc
        shm_name = os.path.basename(self.shm_path)
        if not shm_name.startswith("/"):
            shm_name = "/" + shm_name

        if HAS_POSIX_IPC:
            try:
                flags = 0
                if self.create_if_missing:
                    flags = posix_ipc.O_CREAT
                self.shm_ipc = posix_ipc.SharedMemory(shm_name, flags=flags, size=TOTAL_SHM_SIZE)
                self.mmap_obj = mmap.mmap(self.shm_ipc.fd, TOTAL_SHM_SIZE)
                logger.info("成功透過 posix_ipc 映射共享記憶體: %s", shm_name)
                if self.create_if_missing:
                    self._init_ring_header()
                return
            except Exception as e:
                logger.debug("posix_ipc 映射失敗: %s", e)

        # 若皆不可行且允許創建，建立本機檔案做為測試緩衝
        if self.create_if_missing:
            os.makedirs(os.path.dirname(os.path.abspath(self.shm_path)), exist_ok=True)
            self.fd = os.open(self.shm_path, os.O_CREAT | os.O_RDWR, 0o666)
            os.ftruncate(self.fd, TOTAL_SHM_SIZE)
            self.mmap_obj = mmap.mmap(self.fd, TOTAL_SHM_SIZE, mmap.MAP_SHARED, mmap.PROT_READ | mmap.PROT_WRITE)
            self._init_ring_header()
            logger.info("已創建本機模擬共享記憶體檔案: %s", self.shm_path)
        else:
            raise FileNotFoundError(f"共享記憶體未就緒: {self.shm_path}")

    # ==========================================================================
    # 環形隊列頭部讀寫 / Ring Buffer Header Operations
    # ==========================================================================
    def _init_ring_header(self) -> None:
        """初始化環形隊列頭部結構"""
        if not self.mmap_obj:
            return
        # magic, version=1, total_slots=32, slot_size, write_index=0, heartbeat=0
        header_bytes = struct.pack(
            RING_HEADER_FMT,
            MAGIC_NUMBER,
            1,
            TOTAL_SLOTS,
            SLOT_TOTAL_SIZE,
            0,
            0
        )
        self.mmap_obj[0:len(header_bytes)] = header_bytes

    def read_ring_header(self) -> Tuple[int, int, int, int, int, int]:
        """
        讀取環形緩衝區全局頭部
        回傳: (magic, version, total_slots, slot_size, write_index, heartbeat)
        """
        if not self.mmap_obj:
            raise RuntimeError("SHM 未就緒")
        data = self.mmap_obj[0:28]
        return struct.unpack(RING_HEADER_FMT, data)

    def update_heartbeat(self, timestamp_ms: int) -> None:
        """
        更新 AI Worker 存活心跳時間戳至 SHM 頭部
        Update AI worker heartbeat timestamp in SHM
        """
        if not self.mmap_obj:
            return
        # heartbeat offset is 4 * 5 = 20 bytes
        self.mmap_obj[20:28] = struct.pack("=q", timestamp_ms)

    # ==========================================================================
    # 零拷貝影像幀讀取 / Zero-Copy Frame Ingestion
    # ==========================================================================
    def get_latest_frame(self) -> Optional[Tuple[FrameMetadata, np.ndarray]]:
        """
        從共享記憶體零拷貝提取最新影像幀
        Zero-copy extract the latest frame from shared memory

        回傳: (FrameMetadata, numpy.ndarray) 或 None (無新影格)
        """
        if not self.mmap_obj:
            return None

        # 1. 讀取最新寫入索引
        magic, _, total_slots, _, write_idx, _ = self.read_ring_header()
        if magic != MAGIC_NUMBER:
            logger.warning("SHM Header 魔數不符: 0x%08X", magic)
            return None

        slot_idx = write_idx % total_slots
        slot_offset = RING_HEADER_SIZE + slot_idx * SLOT_TOTAL_SIZE

        # 2. 解析 Slot Header
        header_data = self.mmap_obj[slot_offset : slot_offset + 44]
        (
            slot_magic,
            state,
            channel_id,
            width,
            height,
            color_fmt,
            pts,
            data_len,
            seq,
        ) = struct.unpack(SLOT_HEADER_FMT, header_data)

        if slot_magic != MAGIC_NUMBER:
            return None

        # 避免重複讀取同一幀
        if seq == self.last_read_sequence:
            return None

        self.last_read_sequence = seq

        # 3. 透過 NumPy frombuffer 零拷貝映射像素陣列
        payload_offset = slot_offset + SLOT_HEADER_SIZE
        if data_len <= 0 or data_len > SLOT_PAYLOAD_MAX:
            # 預設按寬高計算
            if color_fmt == COLOR_FORMAT_YUV420P:
                data_len = int(width * height * 1.5)
            else:
                data_len = int(width * height * 3)

        # 零拷貝取得 memoryview 並建立 ndarray
        buf = memoryview(self.mmap_obj)[payload_offset : payload_offset + data_len]
        raw_array = np.frombuffer(buf, dtype=np.uint8)

        metadata = FrameMetadata(
            slot_index=slot_idx,
            channel_id=channel_id,
            width=width,
            height=height,
            color_format=color_fmt,
            pts=pts,
            sequence=seq,
            data_length=data_len,
        )

        return metadata, raw_array

    def write_frame_for_test(
        self,
        slot_idx: int,
        channel_id: int,
        width: int,
        height: int,
        color_format: int,
        pts: int,
        sequence: int,
        frame_bytes: bytes,
    ) -> None:
        """
        供單元測試模擬 Go 寫入幀至共享記憶體
        Helper for unit tests to simulate Go Core writing frames
        """
        if not self.mmap_obj:
            raise RuntimeError("SHM 未就緒")

        slot_offset = RING_HEADER_SIZE + (slot_idx % TOTAL_SLOTS) * SLOT_TOTAL_SIZE
        payload_len = len(frame_bytes)

        # 寫入 Slot Header
        slot_hdr = struct.pack(
            SLOT_HEADER_FMT,
            MAGIC_NUMBER,
            SLOT_STATE_READY,
            channel_id,
            width,
            height,
            color_format,
            pts,
            payload_len,
            sequence,
        )
        self.mmap_obj[slot_offset : slot_offset + len(slot_hdr)] = slot_hdr

        # 寫入 Payload
        payload_offset = slot_offset + SLOT_HEADER_SIZE
        self.mmap_obj[payload_offset : payload_offset + payload_len] = frame_bytes

        # 更新全局 write_index
        magic, ver, slots, sz, _, hb = self.read_ring_header()
        self.mmap_obj[16:20] = struct.pack("=I", slot_idx)

    # ==========================================================================
    # 資源釋放 / Cleanup
    # ==========================================================================
    def close(self) -> None:
        """釋放共享記憶體映射與描述符"""
        if self.mmap_obj:
            try:
                self.mmap_obj.close()
            except Exception:
                pass
            self.mmap_obj = None

        if self.fd is not None:
            try:
                os.close(self.fd)
            except Exception:
                pass
            self.fd = None

        if self.shm_ipc:
            try:
                self.shm_ipc.close_fd()
            except Exception:
                pass
            self.shm_ipc = None
