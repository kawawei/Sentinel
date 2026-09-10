/**
 * @file ring_buffer_test.go
 * @description POSIX 共享記憶體 105MB 環形緩衝區單元測試 / POSIX Shared Memory Ring Buffer Unit Tests
 * @description_en Comprehensive unit tests covering ring buffer creation, atomic slot transitions, frame read/write, and lag protection
 * @description_zh 涵蓋環形緩衝區建立、原子狀態機切換、訊框寫入讀取校驗與延遲丟幀保護之完整單元測試
 */

package shm

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// ========================================
// 單元測試套件 / Unit Test Suite
// ========================================

func TestOpenOrCreateRingBuffer(t *testing.T) {
	testDir := t.TempDir()
	testShmPath := filepath.Join(testDir, "test_sentinel_frame_ring")

	cfg := &Config{
		Path:       testShmPath,
		TotalSlots: TotalSlots,
		TotalSize:  TotalShmSize,
	}

	rb, err := OpenOrCreateRingBuffer(cfg)
	if err != nil {
		t.Fatalf("OpenOrCreateRingBuffer failed: %v", err)
	}
	defer rb.Unlink()

	// 驗證檔案大小
	fi, err := os.Stat(testShmPath)
	if err != nil {
		t.Fatalf("Stat shm file failed: %v", err)
	}
	if fi.Size() != int64(TotalShmSize) {
		t.Errorf("expected shm file size %d, got %d", TotalShmSize, fi.Size())
	}

	// 驗證初始槽位狀態全為 FREE
	for i := uint32(0); i < TotalSlots; i++ {
		state := rb.GetSlotState(i)
		if state != SlotStateFree {
			t.Errorf("slot %d initial state expected FREE (%d), got %d", i, SlotStateFree, state)
		}
	}

	writeIdx, readIdx, dropped := rb.GetStats()
	if writeIdx != 0 || readIdx != 0 || dropped != 0 {
		t.Errorf("expected initial stats (0,0,0), got (%d,%d,%d)", writeIdx, readIdx, dropped)
	}
}

func TestWriteAndReadFrame(t *testing.T) {
	testDir := t.TempDir()
	testShmPath := filepath.Join(testDir, "test_rw_frame_ring")

	rb, err := OpenOrCreateRingBuffer(&Config{
		Path:       testShmPath,
		TotalSlots: 32,
		TotalSize:  TotalShmSize,
	})
	if err != nil {
		t.Fatalf("failed to open ring buffer: %v", err)
	}
	defer rb.Unlink()

	// 構造測試圖樣 (例如 720p YUV420p 模擬資料)
	testChannelID := uint32(101)
	testPTS := time.Now().UnixMilli()
	testWidth := uint32(1280)
	testHeight := uint32(720)
	testPixFmt := PixelFormatYUV420P
	testPayload := bytes.Repeat([]byte{0xAB, 0xCD, 0xEF, 0x12}, 1024) // 4096 bytes

	// 寫入前檢查 slot 0 狀態應為 FREE
	if state := rb.GetSlotState(0); state != SlotStateFree {
		t.Fatalf("expected slot 0 to be FREE, got %d", state)
	}

	// 寫入訊框
	slotIdx, err := rb.WriteFrame(testChannelID, testPTS, testWidth, testHeight, testPixFmt, testPayload)
	if err != nil {
		t.Fatalf("WriteFrame failed: %v", err)
	}
	if slotIdx != 0 {
		t.Errorf("expected first write to slot 0, got %d", slotIdx)
	}

	// 寫入後槽位狀態應為 READY
	if state := rb.GetSlotState(0); state != SlotStateReady {
		t.Fatalf("expected slot 0 state to be READY (%d), got %d", SlotStateReady, state)
	}

	// 讀取訊框
	hdr, readData, err := rb.ReadFrame(slotIdx)
	if err != nil {
		t.Fatalf("ReadFrame failed: %v", err)
	}

	// 讀取後槽位狀態應恢復為 FREE
	if state := rb.GetSlotState(0); state != SlotStateFree {
		t.Fatalf("expected slot 0 state after read to be FREE (%d), got %d", SlotStateFree, state)
	}

	// 驗證頭部元資料
	if hdr.ChannelID != testChannelID {
		t.Errorf("expected ChannelID %d, got %d", testChannelID, hdr.ChannelID)
	}
	if hdr.PTS != testPTS {
		t.Errorf("expected PTS %d, got %d", testPTS, hdr.PTS)
	}
	if hdr.Width != testWidth || hdr.Height != testHeight {
		t.Errorf("expected resolution %dx%d, got %dx%d", testWidth, testHeight, hdr.Width, hdr.Height)
	}
	if hdr.PixelFormat != testPixFmt {
		t.Errorf("expected PixelFormat %d, got %d", testPixFmt, hdr.PixelFormat)
	}
	if hdr.DataLength != uint32(len(testPayload)) {
		t.Errorf("expected DataLength %d, got %d", len(testPayload), hdr.DataLength)
	}

	// 驗證載荷內容一致性
	if !bytes.Equal(readData, testPayload) {
		t.Errorf("read payload data does not match written payload")
	}
}

func TestAtomicPointerAndStateTransition(t *testing.T) {
	testDir := t.TempDir()
	testShmPath := filepath.Join(testDir, "test_atomic_ring")

	rb, err := OpenOrCreateRingBuffer(&Config{
		Path:       testShmPath,
		TotalSlots: 8, // 採用 8 Slots 測試快速環狀覆蓋
		TotalSize:  16 * 1024 * 1024,
	})
	if err != nil {
		t.Fatalf("failed to create ring buffer: %v", err)
	}
	defer rb.Unlink()

	frameData := []byte("SENTINEL_STREAM_FRAME_DATA")

	// 連續寫入 16 次 (繞環 2 次)
	for i := 0; i < 16; i++ {
		slotIdx, err := rb.WriteFrame(1, int64(1000+i), 640, 480, PixelFormatNV12, frameData)
		if err != nil {
			t.Fatalf("WriteFrame iteration %d failed: %v", i, err)
		}
		expectedSlot := uint32(i % 8)
		if slotIdx != expectedSlot {
			t.Errorf("expected slot %d, got %d", expectedSlot, slotIdx)
		}
	}

	writeIdx, _, _ := rb.GetStats()
	if writeIdx != 16 {
		t.Errorf("expected writeIndex 16, got %d", writeIdx)
	}
}

func TestFrameTooLarge(t *testing.T) {
	testDir := t.TempDir()
	testShmPath := filepath.Join(testDir, "test_large_frame_ring")

	rb, err := OpenOrCreateRingBuffer(&Config{
		Path:       testShmPath,
		TotalSlots: 32,
		TotalSize:  TotalShmSize,
	})
	if err != nil {
		t.Fatalf("failed to create ring buffer: %v", err)
	}
	defer rb.Unlink()

	maxPayload := rb.GetMaxPayload()
	oversizedData := make([]byte, maxPayload+1024)

	_, err = rb.WriteFrame(1, 100, 1920, 1080, PixelFormatRGB24, oversizedData)
	if err == nil {
		t.Errorf("expected ErrFrameTooLarge, got nil")
	}
}

func TestLagDropFrameProtection(t *testing.T) {
	testDir := t.TempDir()
	testShmPath := filepath.Join(testDir, "test_lag_drop_ring")

	rb, err := OpenOrCreateRingBuffer(&Config{
		Path:       testShmPath,
		TotalSlots: 32,
		TotalSize:  TotalShmSize,
	})
	if err != nil {
		t.Fatalf("failed to create ring buffer: %v", err)
	}
	defer rb.Unlink()

	frameData := []byte("TEST_FRAME_DATA")

	// 模擬寫入 25 幀，而讀取端完全不消費 (落後超過 16 幀)
	for i := 0; i < 25; i++ {
		_, err := rb.WriteFrame(101, int64(1000+i), 1280, 720, PixelFormatYUV420P, frameData)
		if err != nil {
			t.Fatalf("write frame %d failed: %v", i, err)
		}
	}

	writeIdx, readIdx, dropped := rb.GetStats()
	if writeIdx != 25 {
		t.Errorf("expected writeIdx 25, got %d", writeIdx)
	}
	if readIdx != 0 {
		t.Errorf("expected readIdx 0, got %d", readIdx)
	}
	// 25 - 0 - 16 = 8 幀判定落後
	if dropped == 0 {
		t.Errorf("expected dropped frames > 0, got %d", dropped)
	}
}

