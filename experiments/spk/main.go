// The DSM probe exposes no network listener. Its only public operation is a
// read-only, session-checked CGI report.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"os/user"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const base = "/var/packages/OziGitBackup/var"

var version = "local"

type report struct {
	Version  string    `json:"version"`
	Started  time.Time `json:"started"`
	Launches int       `json:"launches"`
}

func running(dir string) (bool, error) {
	f, err := os.Open(filepath.Join(dir, "service.lock"))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer f.Close()
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return true, nil
	}
	return false, err
}

func readReport(dir string) (report, error) {
	var r report
	data, err := os.ReadFile(filepath.Join(dir, "status.json"))
	if err != nil {
		return r, err
	}
	err = json.Unmarshal(data, &r)
	return r, err
}

func serve(dir string) error {
	if os.Geteuid() == 0 {
		return errors.New("refusing to run as root")
	}
	f, err := os.OpenFile(filepath.Join(dir, "service.lock"), os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	// The DSM web worker needs read-only access to the lock and public report.
	if err = f.Chmod(0644); err != nil {
		return err
	}
	r, err := readReport(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	r.Version = version
	r.Started = time.Now().UTC().Truncate(time.Second)
	r.Launches++
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, "status.tmp")
	if err = os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	if err = os.Chmod(tmp, 0644); err != nil {
		return err
	}
	stop := filepath.Join(dir, "stop")
	if err = os.Remove(stop); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err = os.Rename(tmp, filepath.Join(dir, "status.json")); err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	fmt.Println("ready")
	os.Stdout.Close()
	timer := time.NewTicker(500 * time.Millisecond)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
			_, err = os.Stat(stop)
			if err == nil {
				return os.Remove(stop)
			}
			if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
	}
}

func start(dir string) error {
	if on, err := running(dir); err != nil || on {
		return err
	}
	path, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(path, "serve", dir)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Dir = dir
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	log, err := os.OpenFile(filepath.Join(dir, "service.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return err
	}
	defer log.Close()
	cmd.Stderr = log
	reader, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	defer reader.Close()
	if err = cmd.Start(); err != nil {
		return err
	}
	defer cmd.Process.Release()
	ch := make(chan string, 1)
	go func() { b, _ := io.ReadAll(io.LimitReader(reader, 32)); ch <- string(b) }()
	select {
	case msg := <-ch:
		if msg != "ready\n" {
			return errors.New("service failed to start, check service.log")
		}
		return nil
	case <-time.After(8 * time.Second):
		_ = cmd.Process.Kill()
		return errors.New("startup timeout")
	}
}

func stop(dir string) error {
	if on, err := running(dir); err != nil || !on {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "stop"), nil, 0600); err != nil {
		return err
	}
	for i := 0; i < 80; i++ {
		time.Sleep(100 * time.Millisecond)
		if on, err := running(dir); err != nil || !on {
			return err
		}
	}
	return errors.New("stop timeout")
}

func admin(ctx context.Context, auth, id, gid string) bool {
	user, err := exec.CommandContext(ctx, auth).Output()
	name := strings.TrimSpace(string(user))
	if err != nil || name == "" || strings.HasPrefix(name, "-") || strings.ContainsAny(name, "\r\n") {
		return false
	}
	groups, err := exec.CommandContext(ctx, id, "-G", name).Output()
	if err != nil {
		return false
	}
	for _, g := range strings.Fields(string(groups)) {
		if g == gid {
			return true
		}
	}
	return false
}

func cgi(w io.Writer, dir string, allowed bool) {
	fmt.Fprint(w, "Cache-Control: no-store\r\nContent-Type: application/json\r\nX-Content-Type-Options: nosniff\r\n")
	if !allowed {
		fmt.Fprint(w, "Status: 403 Forbidden\r\n\r\n{}")
		return
	}
	on, err := running(dir)
	r, readErr := readReport(dir)
	if err != nil || !on || readErr != nil {
		fmt.Fprint(w, "Status: 503 Service Unavailable\r\n\r\n{}")
		return
	}
	fmt.Fprint(w, "Status: 200 OK\r\n\r\n")
	json.NewEncoder(w).Encode(r)
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "report" {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		group, err := user.LookupGroup("administrators")
		id := "/usr/bin/id"
		if _, e := os.Stat(id); os.IsNotExist(e) {
			id = "/bin/id"
		}
		allowed := err == nil && os.Getenv("REQUEST_METHOD") == "GET" && admin(ctx, "/usr/syno/synoman/webman/modules/authenticate.cgi", id, group.Gid)
		cgi(os.Stdout, base, allowed)
		return
	}
	if len(os.Args) != 3 {
		os.Exit(1)
	}
	dir := os.Args[2]
	var err error
	switch os.Args[1] {
	case "serve":
		err = serve(dir)
	case "start":
		err = start(dir)
	case "stop":
		err = stop(dir)
	case "status":
		var on bool
		on, err = running(dir)
		if err == nil && !on {
			os.Exit(3)
		}
	case "restart":
		if err = stop(dir); err == nil {
			err = start(dir)
		}
	default:
		os.Exit(1)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
