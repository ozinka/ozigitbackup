package storage

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Sample only the isolated worker process group. Git helpers inherit its PGID.
func groupRSS(group int) (worker, total int, err error) {
	data, err := exec.Command("ps", "-axo", "pgid=,pid=,rss=").Output()
	if err != nil {
		return 0, 0, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) != 3 || f[0] != strconv.Itoa(group) {
			continue
		}
		rss, err := strconv.Atoi(f[2])
		if err != nil {
			return 0, 0, err
		}
		total += rss
		if f[1] == f[0] {
			worker = rss
		}
	}
	return worker, total, nil
}

type memory struct{ worker, group, samples int }

func (l lab) measure(mem *memory) {
	cmd := l.mirrorCmd("sync", "", "")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var logs bytes.Buffer
	cmd.Stdout = &logs
	cmd.Stderr = &logs
	l.check(cmd.Start())
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case err := <-done:
			if err != nil {
				l.t.Fatalf("sync failed: %v %s", err, logs.String())
			}
			return
		case <-ticker.C:
			worker, total, err := groupRSS(cmd.Process.Pid)
			l.check(err)
			if worker > 0 {
				mem.worker = max(mem.worker, worker)
				mem.group = max(mem.group, total)
				mem.samples++
			}
		}
	}
}

func TestMirrorResources(t *testing.T) {
	if os.Getenv("OZI_RSS") != "1" {
		t.Skip("set OZI_RSS=1 for process-group RSS sampling")
	}
	_, _, err := groupRSS(os.Getpid())
	if err != nil {
		t.Fatalf("ps unavailable: %v", err)
	}
	for _, mib := range []int{64, 256, 1024} {
		t.Run(fmt.Sprintf("%dMiB", mib), func(t *testing.T) {
			l := mirrorLab(t)
			m := l.monitor()
			var mem memory
			retained := map[string]state{}
			for i := 0; i < 6; i++ {
				s := l.fixture(i, mib)
				l.measure(&mem)
				m.sample()
				retained[l.current()] = s
			}
			m.finish()
			if len(retained) != 3 || mem.samples == 0 {
				t.Fatal("missing rollover or memory samples")
			}
			t.Logf("rss_samples=%d worker_peak_KiB=%d process_group_peak_KiB=%d", mem.samples, mem.worker, mem.group)
			l.offline(retained)
		})
	}
}
