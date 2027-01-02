//go:build unix

package dev

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

// TestRealLoop runs Run with the real watcher, build and process on a
// scratch copy of testdata/app: the application starts with TEMPLSTACK_DEV=1
// and without TEMPL_DEV_MODE, an edit of a Go file rebuilds and restarts
// it, and after the cancellation the application is gone and no goroutine
// is left.
func TestRealLoop(t *testing.T) {
	t.Setenv("TEMPL_DEV_MODE", "true") // must not reach the application
	dir := scratch(t, "real")
	for _, name := range []string{"main.go", "version.go"} {
		src, err := os.ReadFile(filepath.Join("testdata", "app", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), src, 0o666); err != nil {
			t.Fatal(err)
		}
	}
	// Warm the build cache first, so the waits below hold whatever its
	// state was.
	if err := goBuild(dir, filepath.Join(dir, "warm")); err != nil {
		t.Fatal(err)
	}
	appAddr := freeAddr(t)
	goroutines := runtime.NumGoroutine()

	ctx, cancel := context.WithCancel(context.Background())
	log := &syncBuffer{}
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, Options{Dir: dir, Args: []string{appAddr},
			Generate: func(context.Context) error { return nil }, Stdout: log, Stderr: log})
	}()
	stopped := false
	stop := func() {
		if stopped {
			return
		}
		stopped = true
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("Run returned %v", err)
			}
		case <-time.After(testscale.Limit(30 * time.Second)):
			t.Error("Run did not return after the cancellation")
		}
	}
	t.Cleanup(func() {
		stop()
		if t.Failed() {
			t.Logf("loop output:\n%s", log.String())
		}
	})

	page := waitPage(t, "http://"+appAddr+"/", "version one", testscale.Limit(time.Minute))
	if !strings.Contains(page, "TEMPLSTACK_DEV=[1]") || !strings.Contains(page, "TEMPL_DEV_MODE=[]") {
		t.Errorf("environment of the application:\n%s", page)
	}
	if err := os.WriteFile(filepath.Join(dir, "version.go"), []byte("package main\n\nconst version = \"version two\"\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	waitPage(t, "http://"+appAddr+"/", "version two", testscale.Limit(time.Minute))

	stop()
	if conn, err := net.DialTimeout("tcp", appAddr, time.Second); err == nil {
		conn.Close()
		t.Error("the application still answers after the cancellation")
	}
	transport.CloseIdleConnections()
	for deadline := time.Now().Add(5 * time.Second); runtime.NumGoroutine() > goroutines; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			buf := make([]byte, 1<<16)
			t.Errorf("%d goroutines left, %d before:\n%s", runtime.NumGoroutine(), goroutines, buf[:runtime.Stack(buf, true)])
			break
		}
	}
}

// TestBuildDirMustBeReal: Run refuses, before it generates or builds
// anything, when .templstack or .templstack/dev is a link or a file, and
// creates both when they are missing. The context is cancelled, so a Run
// that does not refuse returns nil at once instead of looping.
func TestBuildDirMustBeReal(t *testing.T) {
	dir := scratch(t, "builddir")
	elsewhere := filepath.Join(dir, "elsewhere")
	if err := os.Mkdir(elsewhere, 0o777); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	run := func(app string) error {
		generated := false
		err := Run(ctx, Options{Dir: app, Stdout: io.Discard, Stderr: io.Discard,
			Generate: func(context.Context) error { generated = true; return nil }})
		if err != nil && generated {
			t.Errorf("%s: generated before the refusal", app)
		}
		return err
	}
	for name, setup := range map[string]func(app string) error{
		"templstackLink": func(app string) error { return os.Symlink(elsewhere, filepath.Join(app, ".templstack")) },
		"devLink": func(app string) error {
			if err := os.Mkdir(filepath.Join(app, ".templstack"), 0o777); err != nil {
				return err
			}
			return os.Symlink(elsewhere, filepath.Join(app, ".templstack", "dev"))
		},
		"templstackFile": func(app string) error {
			return os.WriteFile(filepath.Join(app, ".templstack"), nil, 0o666)
		},
	} {
		app := filepath.Join(dir, name)
		if err := os.Mkdir(app, 0o777); err != nil {
			t.Fatal(err)
		}
		if err := setup(app); err != nil {
			t.Fatal(err)
		}
		if err := run(app); err == nil || !strings.Contains(err.Error(), "is not a directory") {
			t.Errorf("%s: Run returned %v; want a refusal", name, err)
		}
	}
	if entries, _ := os.ReadDir(elsewhere); len(entries) != 0 {
		t.Errorf("files written through the link: %v", entries)
	}

	app := filepath.Join(dir, "missing")
	if err := os.Mkdir(app, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := run(app); err != nil {
		t.Errorf("Run with no .templstack: %v", err)
	}
	if info, err := os.Lstat(filepath.Join(app, ".templstack", "dev")); err != nil || !info.IsDir() {
		t.Errorf(".templstack/dev not created as a directory: %v", err)
	}
}

// transport is the test's own, so its idle connections can be closed
// before goroutines are counted.
var transport = &http.Transport{}

// freeAddr returns a local address no one listens on right now.
func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().String()
}

// waitPage fetches url until its body holds want, and returns the body.
func waitPage(t *testing.T, url, want string, limit time.Duration) string {
	t.Helper()
	client := &http.Client{Timeout: testscale.Limit(5 * time.Second), Transport: transport}
	deadline := time.Now().Add(limit)
	var last string
	for time.Now().Before(deadline) {
		if resp, err := client.Get(url); err == nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if last = string(body); strings.Contains(last, want) {
				return last
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("%s never held %q; last body %q", url, want, last)
	return ""
}
