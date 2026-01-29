package monitor

import (
	"runtime"
	"sync"
	"time"
)

type Stats struct {
	MaxHeapAlloc  uint64
	MaxSys        uint64
	MaxGoroutines int
}

type Monitor struct {
	stats Stats
	done  chan struct{}
	wg    sync.WaitGroup
	mu    sync.Mutex
}

func New() *Monitor {
	return &Monitor{
		done: make(chan struct{}),
	}
}

func (m *Monitor) Start(interval time.Duration) {
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-m.done:
				return
			case <-ticker.C:
				m.sample()
			}
		}
	}()
}

func (m *Monitor) sample() {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	goroutines := runtime.NumGoroutine()

	m.mu.Lock()
	defer m.mu.Unlock()

	if mem.HeapAlloc > m.stats.MaxHeapAlloc {
		m.stats.MaxHeapAlloc = mem.HeapAlloc
	}
	if mem.Sys > m.stats.MaxSys {
		m.stats.MaxSys = mem.Sys
	}
	if goroutines > m.stats.MaxGoroutines {
		m.stats.MaxGoroutines = goroutines
	}
}

func (m *Monitor) Stop() Stats {
	close(m.done)
	m.wg.Wait()
	m.sample()
	return m.stats
}

func BToMb(b uint64) uint64 {
	return b / 1024 / 1024
}
