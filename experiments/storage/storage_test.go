// Package storage compares local recovery strategies on generated data only.
package storage

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type lab struct {
	t    *testing.T
	root string
}

func (l lab) check(err error) {
	l.t.Helper()
	if err != nil {
		l.t.Fatal(err)
	}
}

func (l lab) run(dir string, args ...string) (string, error) {
	return l.runInput(dir, "", args...)
}

func (l lab) runInput(dir, input string, args ...string) (string, error) {
	c := exec.Command("git", args...)
	c.Stdin = strings.NewReader(input)
	c.Dir = filepath.Join(l.root, dir)
	c.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + l.root, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_ALLOW_PROTOCOL=file", "GIT_NO_REPLACE_OBJECTS=1", "GIT_AUTHOR_NAME=Fixture", "GIT_AUTHOR_EMAIL=test@example.org", "GIT_COMMITTER_NAME=Fixture", "GIT_COMMITTER_EMAIL=test@example.org", "GIT_AUTHOR_DATE=2026-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2026-01-01T00:00:00Z"}
	var stderr bytes.Buffer
	c.Stderr = &stderr
	out, err := c.Output()
	if err != nil {
		return "", fmt.Errorf("git %v: %w %s", args, err, stderr.String())
	}
	return strings.TrimSpace(string(out)), nil
}

func (l lab) git(dir string, args ...string) string {
	l.t.Helper()
	out, err := l.run(dir, args...)
	l.check(err)
	return out
}

func (l lab) path(name string) string { return filepath.Join(l.root, name) }
func (l lab) write(name string, data []byte) {
	l.check(os.MkdirAll(filepath.Dir(l.path(name)), 0700))
	l.check(os.WriteFile(l.path(name), data, 0600))
}
func (l lab) rename(a, b string) { l.check(os.Rename(l.path(a), l.path(b))) }
func (l lab) size(name string) int64 {
	var total int64
	l.check(filepath.Walk(l.path(name), func(_ string, f os.FileInfo, e error) error {
		if e != nil {
			return e
		}
		if f.Mode().IsRegular() {
			total += f.Size()
		}
		return nil
	}))
	return total
}

type state struct {
	refs, head, tip string
	payloads        map[string]int
}

func (l lab) state(dir string) state {
	s := state{l.git(dir, "show-ref", "--head"), l.git(dir, "symbolic-ref", "HEAD"), l.git(dir, "rev-parse", "HEAD"), map[string]int{}}
	// This fixture has a single known LFS path. Walk all versions, including deleted files.
	for _, rev := range strings.Fields(l.git(dir, "rev-list", "--all")) {
		if l.git(dir, "ls-tree", rev, "--", "data.bin") == "" {
			continue
		}
		pointer := l.git(dir, "show", rev+":data.bin")
		var oid string
		var size int
		_, err := fmt.Sscanf(pointer, "version https://git-lfs.github.com/spec/v1\noid sha256:%s\nsize %d", &oid, &size)
		l.check(err)
		if len(oid) != 64 || strings.Trim(oid, "0123456789abcdef") != "" {
			l.t.Fatal("invalid fixture OID")
		}
		s.payloads[oid] = size
	}
	return s
}

func (l lab) valid(s state) bool {
	for oid, n := range s.payloads {
		data, err := os.ReadFile(l.path("pool/" + oid))
		if err != nil || len(data) != n || fmt.Sprintf("%x", sha256.Sum256(data)) != oid {
			return false
		}
	}
	return true
}

func (l lab) verify(dir string, s state) {
	l.git(dir, "fsck", "--full")
	if l.git(dir, "show-ref", "--head") != s.refs || l.git(dir, "symbolic-ref", "HEAD") != s.head || !l.valid(s) {
		l.t.Fatal("recovery mismatch", dir)
	}
}

func (l lab) fixture(i, mib int) state {
	if i == 0 {
		l.git("", "init", "-q", "-b", "main", "src")
		l.git("src", "lfs", "install", "--local", "--skip-repo")
		l.git("src", "lfs", "track", "*.bin")
		random := rand.New(rand.NewSource(42))
		for offset := 0; offset < mib; offset += 16 {
			data := make([]byte, min(16, mib-offset)<<20)
			_, err := random.Read(data)
			l.check(err)
			l.write(fmt.Sprintf("src/base-%04d.dat", offset), data)
		}
	}
	if i == 3 || i == 5 {
		l.git("src", "checkout", "-q", "--orphan", fmt.Sprint("rewrite", i))
	}
	if i == 2 {
		l.git("src", "rm", "-q", "data.bin")
	} else if i != 4 {
		l.write("src/data.bin", bytes.Repeat([]byte{byte(i + 1)}, 65536))
	}
	l.write("src/version", []byte(fmt.Sprint(i)))
	l.git("src", "add", ".")
	l.git("src", "commit", "-qm", fmt.Sprint("point", i))
	if i == 3 || i == 5 {
		l.git("src", "branch", "-M", "main")
	}
	return l.state("src")
}

func (l lab) ingest(s state) {
	for oid := range s.payloads {
		if _, err := os.Stat(l.path("pool/" + oid)); err == nil {
			continue
		}
		data, err := os.ReadFile(l.path("src/.git/lfs/objects/" + oid[:2] + "/" + oid[2:4] + "/" + oid))
		l.check(err)
		if fmt.Sprintf("%x", sha256.Sum256(data)) != oid {
			l.t.Fatal("bad LFS object")
		}
		l.write("pool/"+oid, data)
	}
}

func (l lab) clone(from, to string) { l.git("", "clone", "-q", "--mirror", "--no-local", from, to) }
func (l lab) bundle(from, to string, s state, m *meter) {
	l.git(from, "bundle", "create", l.path(to), "--all")
	l.git("empty", "bundle", "verify", l.path(to))
	l.clone(to, "verify")
	l.verify("verify", s)
	m.sample()
	l.check(os.RemoveAll(l.path("verify")))
}

// Restore the parent of the deletion from an archive, including its materialized bytes.
func (l lab) restoreDeletedFile() {
	l.git("", "clone", "-q", "--no-local", "--no-checkout", "restore", "work")
	l.git("work", "lfs", "install", "--local", "--skip-repo")
	expected := bytes.Repeat([]byte{2}, 65536)
	oid := fmt.Sprintf("%x", sha256.Sum256(expected))
	data, err := os.ReadFile(l.path("pool/" + oid))
	l.check(err)
	l.write("work/.git/lfs/objects/"+oid[:2]+"/"+oid[2:4]+"/"+oid, data)
	l.git("work", "checkout", "-q", "--detach", "HEAD^")
	actual, err := os.ReadFile(l.path("work/data.bin"))
	l.check(err)
	if !bytes.Equal(actual, expected) {
		l.t.Fatal("historical LFS checkout failed")
	}
	l.git("work", "lfs", "fsck")
}

func TestStorage(t *testing.T) { compare(t, 1) }

func compare(t *testing.T, mib int) {
	for _, mode := range []string{"incident-bundle", "rename", "reflink", "every-bundle"} {
		t.Run(mode, func(t *testing.T) {
			l := lab{t, t.TempDir()}
			if mode == "reflink" && runtime.GOOS != "linux" {
				t.Skip("Linux cp --reflink=always requires a supporting filesystem")
			}
			l.git("", "init", "--bare", "-q", "empty")
			l.check(os.Mkdir(l.path("archives"), 0700))
			m := l.monitor()
			var previous state
			archives := map[string]state{}
			var elapsed time.Duration
			for i := 0; i < 6; i++ {
				s := l.fixture(i, mib)
				if i == 0 {
					l.clone("src", "stage")
				} else {
					l.git("stage", "fetch", "--atomic", "--prune", "origin")
				}
				if i == 3 {
					if l.valid(s) {
						t.Fatal("missing LFS accepted")
					}
					l.verify("active", previous)
				}
				l.ingest(s)
				l.verify("stage", s)
				if i == 2 && len(s.payloads) != 2 {
					t.Fatal("lost historical LFS")
				}
				rewrite := false
				if i > 0 {
					if _, err := l.run("stage", "merge-base", "--is-ancestor", previous.tip, s.tip); err != nil {
						var exit *exec.ExitError
						if !errors.As(err, &exit) || exit.ExitCode() != 1 {
							t.Fatal(err)
						}
						rewrite = true
					}
				}
				if rewrite != (i == 3 || i == 5) {
					t.Fatal("wrong classification", i)
				}
				name := fmt.Sprintf("archives/%d", i)
				start := time.Now()
				if mode == "every-bundle" {
					l.bundle("stage", name, s, m)
					archives[name] = s
				} else if rewrite {
					switch mode {
					case "incident-bundle":
						l.bundle("active", name, previous, m)
					case "rename":
						l.clone("stage", "replacement")
						l.verify("replacement", s)
						m.sample()
						l.rename("active", name)
						// Exercise recovery of the old state in the two-rename gap.
						l.verify(name, previous)
						l.rename("replacement", "active")
					case "reflink":
						cmd := exec.Command("cp", "-a", "--reflink=always", l.path("active"), l.path(name))
						if out, err := cmd.CombinedOutput(); err != nil {
							t.Fatalf("reflink unavailable: %v %s", err, out)
						}
						l.verify(name, previous)
					}
					archives[name] = previous
				}
				if i == 0 {
					l.clone("stage", "active")
				} else if !(rewrite && mode == "rename") {
					l.git("active", "fetch", "--atomic", "--prune", "origin")
				}
				l.verify("active", s)
				m.sample()
				elapsed += time.Since(start)
				previous = s
			}
			want := 2
			if mode == "every-bundle" {
				want = 6
			}
			if len(archives) != want {
				t.Fatal("archive count")
			}
			m.finish()
			l.rename("src", "unavailable-source")
			l.rename("stage", "unavailable-stage")
			l.verify("active", previous)
			for name, s := range archives {
				l.clone(name, "restore")
				l.verify("restore", s)
				if len(s.payloads) == 2 && l.git("restore", "ls-tree", "HEAD", "--", "data.bin") == "" {
					l.restoreDeletedFile()
				}
				l.check(os.RemoveAll(l.path("restore")))
			}
			if _, err := os.Stat(l.path("work/data.bin")); err != nil {
				t.Fatal("missing historical checkout", err)
			}
			t.Logf("archives=%d archive_bytes=%d active_bytes=%d lfs_bytes=%d publish_and_verify=%s", len(archives), l.size("archives"), l.size("active"), l.size("pool"), elapsed)
		})
	}
}
