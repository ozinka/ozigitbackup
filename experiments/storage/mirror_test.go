package storage

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"syscall"
	"testing"
)

// All paths below are inside a private fixture with one writer.
func (l lab) replaceFile(path string, data []byte, step string) {
	tmp := path + ".tmp"
	if os.Getenv("OZI_FAULT") == step {
		l.write(tmp, data[:len(data)/2])
		l.check(&os.PathError{Op: "write", Path: tmp, Err: syscall.ENOSPC})
	}
	l.write(tmp, data)
	l.cut(step)
	l.rename(tmp, path)
}

func (l lab) current() string {
	id := string(l.read("CURRENT"))
	if !regexp.MustCompile("^[0-9a-f]{64}$").MatchString(id) {
		l.t.Fatal("invalid CURRENT")
	}
	return "versions/" + id
}

func (l lab) reconcile(dir string) state {
	pending := dir + "/next.json"
	if l.exists(pending) {
		var next manifest
		l.check(json.Unmarshal(l.read(pending), &next))
		if l.git(dir+"/git", "show-ref", "--head") == next.Refs {
			s := l.inspectAgainst(dir+"/git", pending)
			l.rename(pending, dir+"/manifest.json")
			return s
		}
		s := l.inspect(dir)
		l.check(os.Remove(l.path(pending)))
		return s
	}
	return l.inspect(dir)
}

func refs(text string) map[string]string {
	result := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		oid, name, _ := strings.Cut(line, " ")
		if name != "HEAD" {
			result[name] = oid
		}
	}
	return result
}

func (l lab) rollover(old, next state) bool {
	if old.head != next.head {
		return true
	}
	updated := refs(next.refs)
	for name, oid := range refs(old.refs) {
		newOID := updated[name]
		if oid == newOID {
			continue
		}
		if newOID == "" || !strings.HasPrefix(name, "refs/heads/") {
			return true
		}
		if _, err := l.run("stage", "merge-base", "--is-ancestor", oid, newOID); err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) && exit.ExitCode() == 1 {
				return true
			}
			l.t.Fatal(err)
		}
	}
	return false
}

func (l lab) syncMirror() {
	var dir string
	var old state
	if l.exists("CURRENT") {
		dir = l.current()
		old = l.reconcile(dir)
	}
	if !l.exists("stage") {
		l.clone("src", "stage")
	} else {
		l.git("stage", "fetch", "--atomic", "--prune", "origin")
	}
	next := l.state("stage")
	for oid, n := range next.payloads {
		if l.exists("pool/" + oid) {
			continue
		}
		data := l.read("src/.git/lfs/objects/" + oid[:2] + "/" + oid[2:4] + "/" + oid)
		if len(data) != n || fmt.Sprintf("%x", sha256.Sum256(data)) != oid {
			l.t.Fatal("bad LFS input")
		}
		l.replaceFile("pool/"+oid, data, "payload")
	}
	l.verify("stage", next)
	if reflect.DeepEqual(old, next) {
		return
	}
	b, err := json.Marshal(manifest{next.refs, next.head, next.tip, next.payloads})
	l.check(err)
	if dir != "" && !l.rollover(old, next) {
		// Record the intended state before changing any published refs.
		l.replaceFile(dir+"/next.json", b, "intent")
		l.cut("before-fetch")
		l.git(dir+"/git", "fetch", "--atomic", "--prune", "origin")
		l.cut("after-fetch")
		l.reconcile(dir)
		return
	}
	// The predecessor disambiguates a later return to an earlier ref set.
	id := fmt.Sprintf("%x", sha256.Sum256(append([]byte(dir), b...)))
	target := "versions/" + id
	if !l.exists(target) {
		if l.exists("replacement") {
			l.check(os.RemoveAll(l.path("replacement")))
		}
		l.clone("stage", "replacement/git")
		l.replaceFile("replacement/manifest.json", b, "manifest")
		l.check(os.MkdirAll(l.path("versions"), 0700))
		l.rename("replacement", target)
	}
	if !reflect.DeepEqual(l.inspect(target), next) {
		l.t.Fatal("wrong prepared version")
	}
	l.cut("candidate")
	l.replaceFile("CURRENT", []byte(id), "pointer")
	l.cut("committed")
}

func TestMirrorWorker(t *testing.T) {
	if os.Getenv("OZI_MIRROR") == "" {
		t.Skip("subprocess only")
	}
	l := lab{t, "."}
	if string(l.read("fixture.marker")) != "synthetic mirror test" {
		t.Fatal("missing fixture marker")
	}
	lock, err := os.OpenFile("writer.lock", os.O_CREATE|os.O_RDWR, 0600)
	l.check(err)
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatalf("writer lock: %v", err)
	}
	if os.Getenv("OZI_MIRROR") == "recover" {
		l.reconcile(l.current())
		return
	}
	l.syncMirror()
}

func mirrorLab(t *testing.T) lab {
	l := lab{t, t.TempDir()}
	l.write("fixture.marker", []byte("synthetic mirror test"))
	return l
}

func (l lab) mirrorCmd(mode, cut, fault string) *exec.Cmd {
	exe, err := os.Executable()
	l.check(err)
	cmd := exec.Command(exe, "-test.run=^TestMirrorWorker$")
	cmd.Dir = l.root
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + l.root, "OZI_MIRROR=" + mode, "OZI_CUT=" + cut, "OZI_FAULT=" + fault}
	return cmd
}

func (l lab) invoke(mode, cut, fault, wantError string) {
	l.t.Helper()
	out, err := l.mirrorCmd(mode, cut, fault).CombinedOutput()
	if cut != "" {
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
			l.t.Fatalf("missed kill at %s: %v %s", cut, err, out)
		}
	} else if wantError != "" {
		if err == nil || !bytes.Contains(out, []byte(wantError)) {
			l.t.Fatalf("expected %q, got %v %s", wantError, err, out)
		}
	} else if err != nil {
		l.t.Fatalf("worker failed: %v %s", err, out)
	}
}

func (l lab) assertCurrent(want state) {
	if !reflect.DeepEqual(l.inspect(l.current()), want) {
		l.t.Fatal("wrong active version")
	}
}

func (l lab) offline(want map[string]state) {
	l.rename("src", "unavailable-source")
	l.rename("stage", "unavailable-stage")
	entries, err := os.ReadDir(l.path("versions"))
	l.check(err)
	if len(entries) != len(want) {
		l.t.Fatalf("got %d versions, want %d", len(entries), len(want))
	}
	for dir, s := range want {
		l.inspect(dir)
		l.clone(dir+"/git", "restore")
		l.verify("restore", s)
		if len(s.payloads) == 2 && l.git("restore", "ls-tree", "HEAD", "--", "data.bin") == "" {
			l.restoreDeletedFile()
			l.check(os.RemoveAll(l.path("work")))
		}
		l.check(os.RemoveAll(l.path("restore")))
	}
}

func TestMirrorRestarts(t *testing.T) {
	l := mirrorLab(t)
	retained := map[string]state{}
	var old state
	for i := 0; i <= 6; i++ {
		s := l.fixture(i, 1)
		if i == 1 {
			for _, step := range []string{"payload", "before-fetch", "after-fetch"} {
				l.invoke("sync", step, "", "")
				l.invoke("recover", "", "", "")
				if step == "after-fetch" {
					l.assertCurrent(s)
				} else {
					l.assertCurrent(old)
				}
			}
		}
		if i == 3 || i == 5 {
			for _, step := range []string{"manifest", "candidate", "pointer", "pointer", "committed"} {
				l.invoke("sync", step, "", "")
				l.invoke("recover", "", "", "")
				if step == "committed" {
					l.assertCurrent(s)
				} else {
					l.assertCurrent(old)
				}
			}
		}
		l.invoke("sync", "", "", "")
		l.assertCurrent(s)
		retained[l.current()] = s
		old = s
	}
	if len(retained) != 3 {
		t.Fatal("expected exactly two rollovers")
	}
	l.offline(retained)
}

func TestMirrorFullDisk(t *testing.T) {
	l := mirrorLab(t)
	initial := l.fixture(0, 1)
	l.syncMirror()
	l.fixture(1, 1)
	for _, step := range []string{"payload", "intent"} {
		l.invoke("sync", "", step, syscall.ENOSPC.Error())
		l.assertCurrent(initial)
	}
	next := l.fixture(3, 1)
	oldDir := l.current()
	for _, step := range []string{"manifest", "pointer"} {
		l.invoke("sync", "", step, syscall.ENOSPC.Error())
		l.assertCurrent(initial)
	}
	l.invoke("sync", "", "", "")
	l.assertCurrent(next)
	l.offline(map[string]state{oldDir: initial, l.current(): next})
}

func TestMirrorDamage(t *testing.T) {
	l := mirrorLab(t)
	old := l.fixture(0, 1)
	l.syncMirror()
	oldDir := l.current()
	next := l.fixture(3, 1)
	l.invoke("sync", "pointer", "", "")
	candidate := "versions/" + string(l.read("CURRENT.tmp"))
	packs, err := filepath.Glob(l.path(candidate + "/git/objects/pack/*.pack"))
	l.check(err)
	if len(packs) != 1 {
		t.Fatal("expected one pack")
	}
	var oid string
	for id := range next.payloads {
		oid = id
	}
	for _, tc := range []struct{ name, path, msg string }{
		{"manifest", l.path(candidate + "/manifest.json"), "mismatched manifest"},
		{"pack", packs[0], "exit status"},
		{"lfs", l.path("pool/" + oid), "recovery mismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := lab{t, l.root}
			data, err := os.ReadFile(tc.path)
			l.check(err)
			l.check(os.Rename(tc.path, tc.path+".original"))
			defer func() { l.check(os.Rename(tc.path+".original", tc.path)) }()
			damaged := bytes.Clone(data)
			if tc.name == "manifest" {
				damaged = bytes.Replace(data, []byte(next.tip), []byte(strings.Repeat("0", len(next.tip))), 1)
			} else {
				damaged[len(data)/2] ^= 1
			}
			l.check(os.WriteFile(tc.path, damaged, 0600))
			l.invoke("sync", "", "", tc.msg)
			l.assertCurrent(old)
		})
	}
	l.invoke("sync", "", "", "")
	l.assertCurrent(next)
	l.offline(map[string]state{oldDir: old, candidate: next})
}

func TestMirrorManyRefs(t *testing.T) {
	l := mirrorLab(t)
	first := l.fixture(0, 1)
	l.fixture(1, 1)
	var add, del strings.Builder
	for i := 0; i < 500; i++ {
		for _, kind := range []string{"heads", "tags"} {
			name := fmt.Sprintf("refs/%s/test-%03d", kind, i)
			fmt.Fprintf(&add, "create %s %s\n", name, first.tip)
			if i < 400 {
				fmt.Fprintf(&del, "delete %s\n", name)
			}
		}
	}
	_, err := l.runInput("src", add.String(), "update-ref", "--stdin")
	l.check(err)
	l.git("src", "tag", "-a", "release", "-m", "fixture")
	kept := map[string]state{}
	capture := func(count int, roll bool) {
		expected := l.state("src")
		if len(refs(expected.refs)) != count {
			t.Fatal("unexpected ref count")
		}
		l.invoke("sync", "", "", "")
		l.assertCurrent(expected)
		_, seen := kept[l.current()]
		if seen == roll {
			t.Fatal("wrong rollover decision")
		}
		kept[l.current()] = expected
	}
	capture(1002, true)
	l.fixture(2, 1)
	capture(1002, false)
	l.git("src", "tag", "-f", "test-499", "HEAD")
	capture(1002, true)
	l.git("src", "branch", "-f", "test-499", "HEAD")
	capture(1002, false)
	l.git("src", "branch", "-f", "test-499", first.tip)
	capture(1002, true)
	_, err = l.runInput("src", del.String(), "update-ref", "--stdin")
	l.check(err)
	capture(202, true)
	capture(202, false)
	l.offline(kept)
}

func TestMirrorUnavailable(t *testing.T) {
	l := mirrorLab(t)
	s := l.fixture(0, 1)
	l.syncMirror()
	f, err := os.Create(l.path("writer.lock"))
	l.check(err)
	defer f.Close()
	l.check(syscall.Flock(int(f.Fd()), syscall.LOCK_EX))
	l.invoke("sync", "", "", "writer lock:")
	l.assertCurrent(s)
	l.check(syscall.Flock(int(f.Fd()), syscall.LOCK_UN))
	l.rename("src", "absent")
	l.invoke("sync", "", "", "fetch")
	l.assertCurrent(s)
	l.git("", "init", "-q", "-b", "main", "src")
	l.invoke("sync", "", "", "show-ref")
	l.assertCurrent(s)
}

func TestMirrorCorruptActive(t *testing.T) {
	l := mirrorLab(t)
	s := l.fixture(0, 1)
	l.syncMirror()
	id := l.read("CURRENT")
	path := l.current() + "/manifest.json"
	good := l.read(path)
	l.fixture(1, 1)
	l.write("CURRENT", []byte("../stage"))
	l.invoke("sync", "", "", "invalid CURRENT")
	l.write("CURRENT", id)
	l.write(path, good[:len(good)/2])
	l.invoke("sync", "", "", "unexpected end of JSON")
	if !bytes.Equal(id, l.read("CURRENT")) {
		t.Fatal("corrupt active state was replaced")
	}
	l.write(path, good)
	l.assertCurrent(s)
	// Reject a damaged portable export even when the mirror is still valid.
	l.git(l.current()+"/git", "bundle", "create", l.path("export.bundle"), "--all")
	l.check(os.Truncate(l.path("export.bundle"), 20))
	if _, err := l.run("stage", "bundle", "verify", "../export.bundle"); err == nil {
		if _, cloneErr := l.run("", "clone", "--mirror", "export.bundle", "broken"); cloneErr == nil {
			if got, _ := l.run("broken", "show-ref", "--head"); got == s.refs {
				t.Fatal("truncated export accepted")
			}
		}
	}
	l.assertCurrent(s)
}
