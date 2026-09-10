/**
 * @file ring_buffer.go
 * @description POSIX 共享記憶體 105MB 雙光影像訊框環形緩衝區寫入器 / POSIX Shared Memory 105MB Dual-spectrum Frame Ring Buffer Writer
 * @description_en Implements 105MB POSIX shared memory ring buffer with 32 slots, atomic pointer synchronization, and zero-copy frame management
 * @description_zh 實作 105MB POSIX 共享記憶體環形緩衝區 (32 個 Slot)，支援原子操作指針同步、Slot 狀態機切換與零拷貝訊框管理
 */

package shm

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

// ========================================
// 協議常數與設定 / Protocol Constants & Config
// ========================================

const (
	// DefaultShmPath Linux POSIX 共享記憶體預設路徑
	DefaultShmPath = "/dev/shm/sentinel_frame_ring"
	// FallbackShmPath macOS 或非 Linux 系統無 /dev/shm 權限時之替代路徑
	FallbackShmPath = "/tmp/sentinel_frame_ring"

	// TotalSlots 預設 Slot 數量 (32 槽位)
	TotalSlots = 32

	// RingBufferMagic 協議魔術字元 "SNTL" (0x534E544C)
	RingBufferMagic uint32 = 0x534E544C

	// RingBufferVersion 協議版本號
	RingBufferVersion uint32 = 1

	// TotalShmSize 105MB 記憶體大小 (105 * 1024 * 1024 bytes = 110,100,480 bytes)
	TotalShmSize = 105 * 1024 * 1024

	// GlobalHeaderSize 全域頭部大小 (64 bytes，64-bit 對齊)
	GlobalHeaderSize = 64

	// SlotHeaderSize 每個 Slot 頭部大小 (64 bytes，64-bit 對齊)
	SlotHeaderSize = 64

	// MaxLagSlots AI 推論允許最大落後槽位數，超過則強制跳幀追趕
	MaxLagSlots = 16
)

// Slot 狀態常數 (原子狀態機)
const (
	SlotStateFree    uint32 = 0 // FREE 空閒，可被寫入器分配
	SlotStateWriting uint32 = 1 // WRITING 寫入器正在寫入影像資料
	SlotStateReady   uint32 = 2 // READY 寫入完畢，等待 AI 讀取器消費
	SlotStateReading uint32 = 3 // READING AI 讀取器正在消費中
)

// 像素色彩空間格式
const (
	PixelFormatYUV420P uint32 = 0
	PixelFormatNV12    uint32 = 1
	PixelFormatRGB24   uint32 = 2
	PixelFormatBGR24   uint32 = 3
)

// ========================================
// 錯誤定義 / Error Definitions
// ========================================

var (
	ErrBufferFull       = errors.New("shm ring buffer is full and cannot acquire free slot")
	ErrFrameTooLarge    = errors.New("frame data length exceeds max slot payload capacity")
	ErrInvalidMagic     = errors.New("invalid ring buffer magic number")
	ErrInvalidVersion   = errors.New("unsupported ring buffer protocol version")
	ErrSlotNotReady     = errors.New("slot is not in ready state for reading")
	ErrInvalidSlotIndex = errors.New("slot index out of range")
	ErrClosed           = errors.New("ring buffer is already closed")
)

// ========================================
// 數據結構定義 / Data Structures
// ========================================

// FrameHeader 單幀中繼資料頭部 (64 bytes, 64-bit 對齊)
type FrameHeader struct {
	MagicNumber uint32
	SlotIndex   uint32
	State       uint32
	ChannelID   uint32
	PTS         int64
	Width       uint32
	Height      uint32
	PixelFormat uint32
	DataLength  uint32
	Sequence    uint64
	TimestampNs int64
}

// RingBuffer POSIX 共享記憶體環形緩衝區實體
type RingBuffer struct {
	mu         sync.RWMutex
	filePath   string
	file       *os.File
	data       []byte
	totalSlots uint32
	slotSize   uint32
	maxPayload uint32
	sequence   uint64
	closed     bool
}

// Config 環形緩衝區初始化配置
type Config struct {
	Path       string // SHM 檔案路徑 (留空則自動解析)
	TotalSlots uint32 // 槽位數量 (預設 32)
	TotalSize  int    // 總記憶體大小 (預設 105MB)
}

// ========================================
// 初始化與生命週期管理 / Lifecycle Management
// ========================================

// ResolveShmPath 智慧解析最適的共享記憶體路徑
func ResolveShmPath(customPath string) string {
	if customPath != "" {
		return customPath
	}
	if envPath := os.Getenv("SHM_PATH"); envPath != "" {
		return envPath
	}
	// 檢查 /dev/shm 是否存在且為目錄
	if fi, err := os.Stat("/dev/shm"); err == nil && fi.IsDir() {
		return DefaultShmPath
	}
	return FallbackShmPath
}

// OpenOrCreateRingBuffer 建立或打開既有之共享記憶體環形緩衝區
func OpenOrCreateRingBuffer(cfg *Config) (*RingBuffer, error) {
	path := ResolveShmPath("")
	slots := uint32(TotalSlots)
	totalSize := TotalShmSize

	if cfg != nil {
		if cfg.Path != "" {
			path = ResolveShmPath(cfg.Path)
		}
		if cfg.TotalSlots > 0 {
			slots = cfg.TotalSlots
		}
		if cfg.TotalSize > 0 {
			totalSize = cfg.TotalSize
		}
	}

	// 確保父目錄存在 (如 /tmp 或自訂目錄)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil && !os.IsExist(err) {
		// 若目錄為 /dev 則忽略建立失敗，由 OpenFile 測試
	}

	// 打開或創建底層共享記憶體檔案
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0666)
	if err != nil {
		return nil, fmt.Errorf("failed to open shm file %s: %w", path, err)
	}

	// 調整檔案大小至目標總大小 (105MB)
	if err := file.Truncate(int64(totalSize)); err != nil {
		file.Close()
		return nil, fmt.Errorf("failed to truncate shm file %s to %d bytes: %w", path, totalSize, err)
	}

	// 執行 POSIX mmap 映射記憶體
	mmapData, err := syscall.Mmap(
		int(file.Fd()),
		0,
		totalSize,
		syscall.PROT_READ|syscall.PROT_WRITE,
		syscall.MAP_SHARED,
	)
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("failed to mmap shm file %s: %w", path, err)
	}

	// 計算各 Slot 佔用空間 (確保嚴格 64-byte 記憶體對齊，防止 ARM64 下 atomic 觸發 SIGBUS)
	rawSlotSize := (totalSize - GlobalHeaderSize) / int(slots)
	slotSize := uint32(rawSlotSize - (rawSlotSize % 64))
	maxPayload := slotSize - SlotHeaderSize

	rb := &RingBuffer{
		filePath:   path,
		file:       file,
		data:       mmapData,
		totalSlots: slots,
		slotSize:   slotSize,
		maxPayload: maxPayload,
		closed:     false,
	}

	// 初始化或校驗全域頭部
	rb.initOrValidateGlobalHeader()

	return rb, nil
}

// initOrValidateGlobalHeader 初始化或驗證全域頭部
func (rb *RingBuffer) initOrValidateGlobalHeader() {
	magic := binary.LittleEndian.Uint32(rb.data[0:4])
	if magic != RingBufferMagic {
		// 全新區段，進行初始化
		binary.LittleEndian.PutUint32(rb.data[0:4], RingBufferMagic)
		binary.LittleEndian.PutUint32(rb.data[4:8], RingBufferVersion)
		binary.LittleEndian.PutUint32(rb.data[8:12], rb.totalSlots)
		binary.LittleEndian.PutUint32(rb.data[12:16], rb.slotSize)
		binary.LittleEndian.PutUint32(rb.data[16:20], 0) // WriteIndex
		binary.LittleEndian.PutUint32(rb.data[20:24], 0) // ReadIndex
		binary.LittleEndian.PutUint64(rb.data[24:32], 0) // DroppedFrames

		// 初始化所有槽位之狀態為 FREE
		for i := uint32(0); i < rb.totalSlots; i++ {
			headerOffset := GlobalHeaderSize + i*rb.slotSize
			binary.LittleEndian.PutUint32(rb.data[headerOffset:headerOffset+4], RingBufferMagic)
			binary.LittleEndian.PutUint32(rb.data[headerOffset+4:headerOffset+8], i)
			binary.LittleEndian.PutUint32(rb.data[headerOffset+8:headerOffset+12], SlotStateFree)
		}
	}
}

// Close 關閉映射並同步至磁碟
func (rb *RingBuffer) Close() error {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	if rb.closed {
		return nil
	}
	rb.closed = true

	var errs []error
	if err := syscall.Munmap(rb.data); err != nil {
		errs = append(errs, fmt.Errorf("munmap failed: %w", err))
	}
	if err := rb.file.Close(); err != nil {
		errs = append(errs, fmt.Errorf("close file failed: %w", err))
	}

	if len(errs) > 0 {
		return errs[0]
	}
	return nil
}

// Unlink 卸載並移除共享記憶體底層檔案
func (rb *RingBuffer) Unlink() error {
	_ = rb.Close()
	return os.Remove(rb.filePath)
}

// ========================================
// 寫入器核心邏輯 / Writer Core Implementation
// ========================================

// AcquireWriteSlot 依據環形佇列與原子操作獲取下一個可用寫入槽位
func (rb *RingBuffer) AcquireWriteSlot() (uint32, error) {
	rb.mu.RLock()
	if rb.closed {
		rb.mu.RUnlock()
		return 0, ErrClosed
	}
	rb.mu.RUnlock()

	// 取得全域寫入指針
	writeIdxPtr := (*uint32)(unsafe.Pointer(&rb.data[16]))
	readIdxPtr := (*uint32)(unsafe.Pointer(&rb.data[20]))
	droppedPtr := (*uint64)(unsafe.Pointer(&rb.data[24]))

	curWrite := atomic.LoadUint32(writeIdxPtr)
	curRead := atomic.LoadUint32(readIdxPtr)
	slotIdx := curWrite % rb.totalSlots

	// 檢查 AI 讀取器是否落後超過限制 (MaxLagSlots)
	if curWrite > curRead && (curWrite-curRead) > MaxLagSlots {
		// 落後超過 16 幀，強制跳幀並累計丟失訊框數
		atomic.AddUint64(droppedPtr, 1)
	}

	slotHeaderOffset := GlobalHeaderSize + slotIdx*rb.slotSize
	statePtr := (*uint32)(unsafe.Pointer(&rb.data[slotHeaderOffset+8]))

	// 嘗試狀態轉換: FREE -> WRITING
	// 若該槽位非 FREE 但發生推論嚴重落後，強制原子覆蓋
	if !atomic.CompareAndSwapUint32(statePtr, SlotStateFree, SlotStateWriting) {
		// 若槽位處於 READY 或 READING，直接強制重設為 WRITING
		atomic.StoreUint32(statePtr, SlotStateWriting)
		atomic.AddUint64(droppedPtr, 1)
	}

	return slotIdx, nil
}

// WriteFrame 向指定槽位寫入影像訊框資料並發布為 READY 狀態
func (rb *RingBuffer) WriteFrame(channelID uint32, pts int64, width, height uint32, pixFmt uint32, data []byte) (uint32, error) {
	if uint32(len(data)) > rb.maxPayload {
		return 0, fmt.Errorf("%w: %d > %d", ErrFrameTooLarge, len(data), rb.maxPayload)
	}

	slotIdx, err := rb.AcquireWriteSlot()
	if err != nil {
		return 0, err
	}

	slotOffset := GlobalHeaderSize + slotIdx*rb.slotSize
	payloadOffset := slotOffset + SlotHeaderSize

	// 拷貝影像原始圖元資料至共享記憶體
	copy(rb.data[payloadOffset:payloadOffset+uint32(len(data))], data)

	// 更新訊框頭部元資料
	seq := atomic.AddUint64(&rb.sequence, 1)
	nowNs := time.Now().UnixNano()

	binary.LittleEndian.PutUint32(rb.data[slotOffset:slotOffset+4], RingBufferMagic)
	binary.LittleEndian.PutUint32(rb.data[slotOffset+4:slotOffset+8], slotIdx)
	binary.LittleEndian.PutUint32(rb.data[slotOffset+12:slotOffset+16], channelID)
	binary.LittleEndian.PutUint64(rb.data[slotOffset+16:slotOffset+24], uint64(pts))
	binary.LittleEndian.PutUint32(rb.data[slotOffset+24:slotOffset+28], width)
	binary.LittleEndian.PutUint32(rb.data[slotOffset+28:slotOffset+32], height)
	binary.LittleEndian.PutUint32(rb.data[slotOffset+32:slotOffset+36], pixFmt)
	binary.LittleEndian.PutUint32(rb.data[slotOffset+36:slotOffset+40], uint32(len(data)))
	binary.LittleEndian.PutUint64(rb.data[slotOffset+40:slotOffset+48], seq)
	binary.LittleEndian.PutUint64(rb.data[slotOffset+48:slotOffset+56], uint64(nowNs))

	// 狀態切換: WRITING -> READY (原子發布)
	statePtr := (*uint32)(unsafe.Pointer(&rb.data[slotOffset+8]))
	atomic.StoreUint32(statePtr, SlotStateReady)

	// 前進全域寫入指針
	writeIdxPtr := (*uint32)(unsafe.Pointer(&rb.data[16]))
	atomic.AddUint32(writeIdxPtr, 1)

	return slotIdx, nil
}

// ========================================
// 讀取器輔助邏輯 / Reader Helper Implementation
// ========================================

// ReadFrame 從指定槽位讀取影像訊框 (供測試與跨模組消費)
func (rb *RingBuffer) ReadFrame(slotIdx uint32) (*FrameHeader, []byte, error) {
	rb.mu.RLock()
	if rb.closed {
		rb.mu.RUnlock()
		return nil, nil, ErrClosed
	}
	rb.mu.RUnlock()

	if slotIdx >= rb.totalSlots {
		return nil, nil, ErrInvalidSlotIndex
	}

	slotOffset := GlobalHeaderSize + slotIdx*rb.slotSize
	statePtr := (*uint32)(unsafe.Pointer(&rb.data[slotOffset+8]))

	// 狀態切換: READY -> READING
	if !atomic.CompareAndSwapUint32(statePtr, SlotStateReady, SlotStateReading) {
		return nil, nil, ErrSlotNotReady
	}

	// 解析 Slot Header
	hdr := &FrameHeader{
		MagicNumber: binary.LittleEndian.Uint32(rb.data[slotOffset : slotOffset+4]),
		SlotIndex:   binary.LittleEndian.Uint32(rb.data[slotOffset+4 : slotOffset+8]),
		State:       SlotStateReading,
		ChannelID:   binary.LittleEndian.Uint32(rb.data[slotOffset+12 : slotOffset+16]),
		PTS:         int64(binary.LittleEndian.Uint64(rb.data[slotOffset+16 : slotOffset+24])),
		Width:       binary.LittleEndian.Uint32(rb.data[slotOffset+24 : slotOffset+28]),
		Height:      binary.LittleEndian.Uint32(rb.data[slotOffset+28 : slotOffset+32]),
		PixelFormat: binary.LittleEndian.Uint32(rb.data[slotOffset+32 : slotOffset+36]),
		DataLength:  binary.LittleEndian.Uint32(rb.data[slotOffset+36 : slotOffset+40]),
		Sequence:    binary.LittleEndian.Uint64(rb.data[slotOffset+40 : slotOffset+48]),
		TimestampNs: int64(binary.LittleEndian.Uint64(rb.data[slotOffset+48 : slotOffset+56])),
	}

	// 複製讀出數據
	payloadOffset := slotOffset + SlotHeaderSize
	outData := make([]byte, hdr.DataLength)
	copy(outData, rb.data[payloadOffset:payloadOffset+hdr.DataLength])

	// 讀取完畢，切換狀態: READING -> FREE
	atomic.StoreUint32(statePtr, SlotStateFree)

	// 更新全域讀取指針
	readIdxPtr := (*uint32)(unsafe.Pointer(&rb.data[20]))
	atomic.StoreUint32(readIdxPtr, slotIdx)

	return hdr, outData, nil
}

// GetStats 獲取目前環形緩衝區之統計資訊
func (rb *RingBuffer) GetStats() (writeIdx, readIdx uint32, dropped uint64) {
	writeIdx = atomic.LoadUint32((*uint32)(unsafe.Pointer(&rb.data[16])))
	readIdx = atomic.LoadUint32((*uint32)(unsafe.Pointer(&rb.data[20])))
	dropped = atomic.LoadUint64((*uint64)(unsafe.Pointer(&rb.data[24])))
	return
}

// GetSlotState 取得指定槽位之即時狀態
func (rb *RingBuffer) GetSlotState(slotIdx uint32) uint32 {
	if slotIdx >= rb.totalSlots {
		return 0
	}
	slotOffset := GlobalHeaderSize + slotIdx*rb.slotSize
	return atomic.LoadUint32((*uint32)(unsafe.Pointer(&rb.data[slotOffset+8])))
}

// GetMaxPayload 取得單一 Slot 最大支援載荷
func (rb *RingBuffer) GetMaxPayload() uint32 {
	return rb.maxPayload
}
