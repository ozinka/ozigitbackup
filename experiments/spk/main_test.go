package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestIdentity(t *testing.T) {
	dir := t.TempDir()
	stub := func(name, code string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"+code+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	id := stub("id", `[ "$1" = "-G" ] && [ "$2" = "alice" ] && echo "100 101"`)
	for _, tc := range []struct {
		script, gid string
		want        bool
	}{
		{"echo alice", "101", true}, {"echo alice", "10", false}, {"echo bob", "101", false},
		{"exit 1", "101", false}, {"echo -alice", "101", false}, {"echo alice; echo bob", "101", false},
	} {
		if admin(context.Background(), stub("auth", tc.script), id, tc.gid) != tc.want {
			t.Fatal(tc)
		}
	}
}

func TestLifecycle(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Fatal("run the lifecycle test as a non-root user")
	}
	dest := t.TempDir()
	dir := t.TempDir()
	bin := filepath.Join(dest, "bin", "ozigitbackup")
	build := func(v string) {
		c := exec.Command("go", "build", "-ldflags", "-X main.version="+v, "-o", bin, ".")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%v %s", err, out)
		}
	}
	call := func(action string, want int) {
		t.Helper()
		cmd := exec.Command("/bin/sh", "scripts/start-stop-status", action)
		cmd.Env = []string{"SYNOPKG_PKGDEST=" + dest, "SYNOPKG_PKGVAR=" + dir, "PATH=/usr/bin:/bin"}
		out, err := cmd.CombinedOutput()
		var exit *exec.ExitError
		if (err == nil && want != 0) || (err != nil && (!errors.As(err, &exit) || exit.ExitCode() != want)) {
			t.Fatalf("%s: %v %s", action, err, out)
		}
	}
	response := func(allowed bool, code string) string {
		t.Helper()
		var b strings.Builder
		cgi(&b, dir, allowed)
		if !strings.Contains(b.String(), "Status: "+code+" ") {
			t.Fatal(b.String())
		}
		return strings.SplitN(b.String(), "\r\n\r\n", 2)[1]
	}
	check := func(count int, ver string) {
		t.Helper()
		call("status", 0)
		var r report
		if err := json.Unmarshal([]byte(response(true, "200")), &r); err != nil || r.Launches != count || r.Version != ver || r.Started.IsZero() {
			t.Fatal(err, r)
		}
		if response(false, "403") != "{}" {
			t.Fatal("denied request leaked data")
		}
	}
	defer stop(dir)
	build("0.1.0-1")
	call("status", 3)
	call("start", 0)
	call("start", 0)
	check(1, "0.1.0-1")
	call("restart", 0)
	check(2, "0.1.0-1")
	call("stop", 0)
	call("stop", 0)
	call("status", 3)
	response(true, "503")
	build("0.1.0-2")
	call("start", 0)
	check(3, "0.1.0-2")
	call("stop", 0)
	call("status", 3)
}
