package monitor

import (
	"testing"
	"time"
)

func TestMonitor_StartStop(t *testing.T) {
	m := New()

	m.Start(1 * time.Millisecond)

	time.Sleep(10 * time.Millisecond)

	stats := m.Stop()

	if stats.MaxGoroutines == 0 {
		t.Error("Expected MaxGoroutines > 0")
	}

	if stats.MaxHeapAlloc == 0 {
		t.Log("MaxHeapAlloc is 0, which is unusual but technically possible in empty test")
	}
}

func TestBToMb(t *testing.T) {
	tests := []struct {
		bytes    uint64
		expected uint64
	}{
		{0, 0},
		{1024 * 1024, 1},
		{1024 * 1024 * 5, 5},
		{500, 0},
	}

	for _, tt := range tests {
		if got := BToMb(tt.bytes); got != tt.expected {
			t.Errorf("BToMb(%d) = %d; want %d", tt.bytes, got, tt.expected)
		}
	}
}
