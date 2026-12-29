package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"syscall"
	"testing"
)

// The two generated points are self-describing. No source, staging mirror or
// parent-process state is available to the recovery worker.
type manifest struct {
	Refs, Head, Tip string
	Payloads        map[string]int
}

func (l lab) point(name string, s state) {
	l.clone("src", name+"/git")
	l.verify(name+"/git", s)
	b, err := json.Marshal(manifest{s.refs, s.head, s.tip, s.payloads})
	l.check(err)
	l.write(name+"/manifest.json", b)
}

func (l lab) read(name string) []byte {
	b, err := os.ReadFile(l.path(name))
	l.check(err)
	return b
}

func (l lab) inspect(name string) state {
	return l.inspectAgainst(name+"/git", name+"/manifest.json")
}

func (l lab) inspectAgainst(dir, manifestPath string) state {
	var m manifest
	l.check(json.Unmarshal(l.read(manifestPath), &m))
	s := state{m.Refs, m.Head, m.Tip, m.Payloads}
	// Reconstruct the expected payload list from every reachable commit. Never
	// use paths from the manifest until they match validated Git pointers.
	if !reflect.DeepEqual(l.state(dir), s) {
		l.t.Fatal("mismatched manifest", dir)
	}
	l.verify(dir, s)
	return s
}

func (l lab) exists(name string) bool {
	_, err := os.Stat(l.path(name))
	if errors.Is(err, os.ErrNotExist) {
		return false
	}
	l.check(err)
	return true
}

func (l lab) cut(step string) {
	if os.Getenv("OZI_CUT") == step {
		p, err := os.FindProcess(os.Getpid())
		l.check(err)
		l.check(p.Kill())
		select {}
	}
}

// An atomic fetch and the active manifest update are separate commits.
// Use the prepared manifest only if the active refs already match its tip.
func (l lab) publishBundle() {
	l.write("archive.tmp", []byte("# v2 git bundle\n"))
	l.cut("partial")
	l.git("active/git", "bundle", "create", "../../archive.tmp", "--all")
	l.restoreBundle("archive.tmp")
	l.rename("archive.tmp", "archive.bundle")
	l.cut("archived")
	l.git("active/git", "fetch", "--atomic", "--prune", "../../pending/git", "+refs/*:refs/*")
	l.cut("fetched")
	l.activateManifest()
}

func (l lab) restoreBundle(name string) {
	dst, err := os.MkdirTemp(l.root, "recovery-")
	l.check(err)
	defer os.RemoveAll(dst)
	l.clone(name, dst)
	l.inspectAgainst(dst, "previous.json")
}

func (l lab) activateManifest() {
	l.inspectAgainst("active/git", "pending/manifest.json")
	l.write("active/manifest.tmp", l.read("pending/manifest.json"))
	l.rename("active/manifest.tmp", "active/manifest.json")
}

func (l lab) reconcileBundle() {
	if !l.exists("archive.bundle") {
		l.inspectAgainst("active/git", "previous.json")
		return
	}
	l.restoreBundle("archive.bundle")
	var old manifest
	l.check(json.Unmarshal(l.read("previous.json"), &old))
	refs := l.git("active/git", "show-ref", "--head")
	if refs == old.Refs {
		l.inspectAgainst("active/git", "previous.json")
	} else if !bytes.Equal(l.read("active/manifest.json"), l.read("pending/manifest.json")) {
		l.activateManifest()
	}
}

// This worker only runs inside a test-owned directory with a generated marker.
func TestRestartWorker(t *testing.T) {
	if os.Getenv("OZI_WORKER") == "" {
		t.Skip("subprocess only")
	}
	l := lab{t, "."}
	if string(l.read("fixture.marker")) != "synthetic restart test" {
		t.Fatal("missing fixture marker")
	}
	strategy := os.Getenv("OZI_STRATEGY")
	if os.Getenv("OZI_WORKER") == "publish" {
		l.cut("prepared")
		if strategy == "bundle" {
			l.publishBundle()
		} else if strategy == "pointer" {
			l.rename("pending", "new")
			l.cut("published")
			l.write("CURRENT.tmp", []byte("new"))
			l.cut("before-switch")
			l.rename("CURRENT.tmp", "CURRENT")
		} else {
			l.rename("active", "archive")
			l.cut("gap")
			l.rename("pending", "active")
		}
		l.cut("switched")
		t.Fatal("unrecognized cut")
	}

	// Resolve the selected protocol before reporting a recovered tip.
	// Leave uncommitted replacements intact for later reconciliation.
	var current string
	if strategy == "bundle" {
		l.reconcileBundle()
		current = "active"
	} else if strategy == "pointer" {
		current = string(l.read("CURRENT"))
		if current != "old" && current != "new" {
			t.Fatal("ambiguous CURRENT")
		}
		if current == "new" {
			l.inspect("old")
		}
	} else {
		if !l.exists("active") {
			if !l.exists("pending") {
				t.Fatal("ambiguous rename gap")
			}
			l.inspect("archive")
			l.rename("archive", "active")
		}
		if l.exists("archive") {
			l.inspect("archive")
		}
		current = "active"
	}
	s := l.inspect(current)
	l.write("observed", []byte(s.tip))
}

func (l lab) worker(mode, strategy, cut string) {
	exe, err := os.Executable()
	l.check(err)
	cmd := exec.Command(exe, "-test.run=^TestRestartWorker$")
	cmd.Dir = l.root
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + l.root, "OZI_WORKER=" + mode, "OZI_STRATEGY=" + strategy, "OZI_CUT=" + cut}
	out, err := cmd.CombinedOutput()
	if mode == "publish" {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
			l.t.Fatalf("expected SIGKILL: %v %s", err, out)
		}
		return
	}
	if err != nil {
		l.t.Fatalf("recovery failed: %v %s", err, out)
	}
}

func TestRestart(t *testing.T) { restartCases(t, 1) }

// Repeat the identical failure matrix on a larger fixture independently of
// the size sweep so that the sampler does not count recovery copies.
func TestLargeRestart(t *testing.T) {
	if os.Getenv("OZI_LARGE") != "1" {
		t.Skip("set OZI_LARGE=1 to generate large fixtures")
	}
	restartCases(t, 64)
}

func restartCases(t *testing.T, mib int) {
	for _, tc := range []struct {
		strategy string
		cuts     []string
	}{
		{"bundle", []string{"partial", "archived", "fetched", "switched"}},
		{"pointer", []string{"prepared", "published", "before-switch", "switched"}},
		{"rename", []string{"prepared", "gap", "switched"}},
	} {
		for _, cut := range tc.cuts {
			t.Run(fmt.Sprintf("%s/%s", tc.strategy, cut), func(t *testing.T) {
				l := lab{t, t.TempDir()}
				l.write("fixture.marker", []byte("synthetic restart test"))
				old := l.fixture(0, mib)
				l.ingest(old)
				oldName := "active"
				if tc.strategy == "pointer" {
					oldName = "old"
					l.write("CURRENT", []byte(oldName))
				}
				l.point(oldName, old)
				if tc.strategy == "bundle" {
					l.write("previous.json", l.read("active/manifest.json"))
				}
				next := l.fixture(3, mib)
				l.ingest(next)
				l.point("pending", next)
				l.check(os.RemoveAll(l.path("src")))
				l.worker("publish", tc.strategy, cut)
				want := old.tip
				if cut == "switched" || cut == "fetched" {
					want = next.tip
				}
				for attempt := 0; attempt < 2; attempt++ {
					l.worker("recover", tc.strategy, "")
					if string(l.read("observed")) != want {
						t.Fatal("wrong recovered tip")
					}
					l.check(os.Remove(l.path("observed")))
				}
				if cut == "switched" && tc.strategy == "rename" {
					oldName = "archive"
				}
				if tc.strategy == "bundle" && l.exists("archive.bundle") {
					l.clone("archive.bundle", "offline")
					l.verify("offline", old)
				} else if l.inspect(oldName).tip != old.tip {
					t.Fatal("previous state lost")
				}
			})
		}
	}
}
