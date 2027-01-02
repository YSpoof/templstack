//go:build unix

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

// pipeAt makes a named pipe at path, which blocks whoever opens it for
// reading; the cleanup opens it for writing, which frees a reader left.
func pipeAt(t *testing.T, path string) {
	t.Helper()
	if err := syscall.Mkfifo(path, 0o666); err != nil {
		t.Skipf("no named pipe here: %v", err)
	}
	t.Cleanup(func() {
		if f, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			f.Close()
		}
	})
}

// What stands at a generated file's name and is no regular file (a named
// pipe here; a device, also through a link) is never read by the write
// phase, which would wait for it without end: write replaces it with the
// generated file, as it replaces a link, and removeGenerated, which
// removes only what starts with its generator's header, leaves it.
func TestWritePhaseReadsNoPipe(t *testing.T) {
	dir := scratch(t)
	written, kept := filepath.Join(dir, "post_templ.go"), filepath.Join(dir, "routes_templstack.go")
	pipeAt(t, written)
	pipeAt(t, kept)
	var stderr bytes.Buffer
	c := &command{wd: dir, stderr: &stderr}
	done := make(chan struct{})
	go func() {
		defer close(done)
		c.write(written, []byte("package posts\n"))
		c.removeGenerated(kept, "// Code generated")
	}()
	select {
	case <-done:
	case <-time.After(testscale.Limit(10 * time.Second)):
		t.Fatal("the write phase waits for a named pipe")
	}
	if c.failed {
		t.Errorf("failed:\n%s", stderr.String())
	}
	if info, err := os.Lstat(written); err != nil || !info.Mode().IsRegular() || readFile(t, written) != "package posts\n" {
		t.Errorf("the generated file did not replace the pipe: %v, %v", info, err)
	}
	if info, err := os.Lstat(kept); err != nil || info.Mode()&os.ModeNamedPipe == 0 {
		t.Errorf("the pipe that is no generated file was not left: %v, %v", info, err)
	}
}

// generateWithin runs templstack generate in dir and fails the test when
// it has not returned after a minute (testscale).
func generateWithin(t *testing.T, dir string) (status int, stderr string) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		status, stderr = runIn(t, dir, "generate")
	}()
	select {
	case <-done:
	case <-time.After(testscale.Limit(time.Minute)):
		t.Fatal("templstack generate hangs: it reads something that is no file")
	}
	return status, stderr
}

// What stands at a generated file's name and is no file (a named pipe, a
// device, also through a link) is never read, also not by the generator
// while it reads the route tree: reading it may never end. The command
// replaces it with the file it generates, as it replaces a link.
func TestGeneratedNameTakenByPipe(t *testing.T) {
	dir := copyOf(t, "testdata/routetree")
	post := filepath.Join(dir, "posts", "post_templ.go")
	os.Remove(post)
	pipeAt(t, post)
	status, stderr := generateWithin(t, dir)
	if status != 0 {
		t.Fatalf("exit status %d:\n%s", status, stderr)
	}
	if info, err := os.Lstat(post); err != nil || !info.Mode().IsRegular() {
		t.Errorf("the generated file is not a regular file: %v, %v", info, err)
	}
	if !strings.Contains(readFile(t, post), "func Post(") {
		t.Error("the generated file was not written")
	}
}

// templstack daisyui does not read a named pipe at styles/app.css either:
// it says what stands there, downloads nothing and writes nothing.
func TestDaisyuiEntryIsAPipe(t *testing.T) {
	requests := daisyServer(t, "")
	tree := copyOf(t, "testdata/routetree")
	if err := os.Mkdir(filepath.Join(tree, "styles"), 0o777); err != nil {
		t.Fatal(err)
	}
	pipeAt(t, filepath.Join(tree, "styles", "app.css"))
	var status int
	var stdout, stderr string
	done := make(chan struct{})
	go func() {
		defer close(done)
		status, stdout, stderr = runDaisy(t, tree)
	}()
	select {
	case <-done:
	case <-time.After(testscale.Limit(10 * time.Second)):
		t.Fatal("templstack daisyui waits for a named pipe")
	}
	if want := "templstack daisyui: styles/app.css is not a regular file\n"; status != 1 || stdout != "" || stderr != want {
		t.Errorf("status %d, standard output %q, standard error %q; want 1 and %q", status, stdout, stderr, want)
	}
	if n := requests.Load(); n != 0 {
		t.Errorf("%d requests, want none", n)
	}
}
