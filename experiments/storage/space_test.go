package storage

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"
)

// Sample only the engine paths. Scan the old location last to avoid counting
// both names of a directory moved into archives or active during a walk.
type usage struct{ logical, allocated int64 }
type meter struct {
	lab
	mu         sync.Mutex
	peak       usage
	scratch    int64
	samples    int
	err        error
	stop, done chan struct{}
}

func (m *meter) sample() usage {
	m.mu.Lock()
	defer m.mu.Unlock()
	var total usage
	var scratch int64
	for _, dir := range []string{"archives", "active", "pool", "stage", "versions", "replacement", "verify", "CURRENT", "CURRENT.tmp"} {
		err := filepath.WalkDir(m.path(dir), func(_ string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			info, err := d.Info()
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil {
				return err
			}
			if info.Mode().IsRegular() {
				total.logical += info.Size()
				total.allocated += info.Sys().(*syscall.Stat_t).Blocks * 512
				if dir == "stage" || dir == "replacement" || dir == "verify" {
					scratch += info.Size()
				}
			}
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			m.err = err
		}
	}
	m.peak.logical = max(m.peak.logical, total.logical)
	m.peak.allocated = max(m.peak.allocated, total.allocated)
	m.scratch = max(m.scratch, scratch)
	m.samples++
	return total
}

func (l lab) monitor() *meter {
	m := &meter{lab: l, stop: make(chan struct{}), done: make(chan struct{})}
	go func() {
		defer close(m.done)
		ticker := time.NewTicker(20 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-m.stop:
				return
			case <-ticker.C:
				m.sample()
			}
		}
	}()
	l.t.Cleanup(m.finish)
	return m
}

func (m *meter) finish() {
	if m.stop == nil {
		return
	}
	close(m.stop)
	<-m.done
	m.stop = nil
	end := m.sample()
	m.check(m.err)
	m.t.Logf("samples=%d peak_bytes=%d peak_allocated=%d scratch_peak=%d retained_bytes=%d", m.samples, m.peak.logical, m.peak.allocated, m.scratch, end.logical-m.size("stage"))
}

func TestLargeStorage(t *testing.T) {
	if os.Getenv("OZI_LARGE") != "1" {
		t.Skip("set OZI_LARGE=1 to generate large fixtures")
	}
	for _, size := range []int{64, 256, 1024} {
		t.Run(fmt.Sprintf("%dMiB", size), func(t *testing.T) { compare(t, size) })
	}
}
