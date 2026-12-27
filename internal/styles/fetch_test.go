package styles

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// entries returns the names in dir.
func entries(t *testing.T, dir string) []string {
	t.Helper()
	list, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range list {
		names = append(names, e.Name())
	}
	return names
}

func TestFetchFile(t *testing.T) {
	body := []byte("compiler")
	srv := newServer(t, map[string][]byte{"/c": body, "/big": bytes.Repeat([]byte("x"), 101)}, nil)
	ctx := context.Background()

	t.Run("verified", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "c")
		if err := fetchFile(ctx, path, srv.URL+"/c", sumOf(body), 100, 0o755); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0o755 {
			t.Fatalf("stat: %v, %v; want mode 0755", info, err)
		}
		if got := entries(t, dir); len(got) != 1 {
			t.Errorf("files left: %q", got)
		}
	})
	t.Run("wrong sum", func(t *testing.T) {
		dir := t.TempDir()
		want := strings.Repeat("0", 64)
		err := fetchFile(ctx, filepath.Join(dir, "c"), srv.URL+"/c", want, 100, 0o755)
		if err == nil || !strings.Contains(err.Error(), sumOf(body)) || !strings.Contains(err.Error(), want) {
			t.Errorf("error %v, want both sums", err)
		}
		if got := entries(t, dir); len(got) != 0 {
			t.Errorf("files left: %q", got)
		}
	})
	t.Run("too large", func(t *testing.T) {
		dir := t.TempDir()
		err := fetchFile(ctx, filepath.Join(dir, "c"), srv.URL+"/big", sumOf(body), 100, 0o755)
		if err == nil || !strings.Contains(err.Error(), "larger than 100 bytes") {
			t.Errorf("error %v", err)
		}
		if got := entries(t, dir); len(got) != 0 {
			t.Errorf("files left: %q", got)
		}
	})
	t.Run("not found", func(t *testing.T) {
		dir := t.TempDir()
		err := fetchFile(ctx, filepath.Join(dir, "c"), srv.URL+"/none", sumOf(body), 100, 0o755)
		if err == nil || !strings.Contains(err.Error(), "404") {
			t.Errorf("error %v", err)
		}
		if got := entries(t, dir); len(got) != 0 {
			t.Errorf("files left: %q", got)
		}
	})
	t.Run("no pin", func(t *testing.T) {
		before := srv.requests.Load()
		err := fetchFile(ctx, filepath.Join(t.TempDir(), "c"), srv.URL+"/c", "", 100, 0o755)
		if err == nil || !strings.Contains(err.Error(), "no sha256 pinned") || srv.requests.Load() != before {
			t.Errorf("error %v, %d requests; want a refusal without a request", err, srv.requests.Load()-before)
		}
	})
}

func TestFetchCancelled(t *testing.T) {
	release := make(chan struct{})
	srv := newServer(t, map[string][]byte{"/c": []byte("x")}, func() { <-release })
	defer close(release)
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	err := fetchFile(ctx, filepath.Join(dir, "c"), srv.URL+"/c", sumOf([]byte("x")), 100, 0o755)
	if err == nil || ctx.Err() == nil {
		t.Fatalf("error %v after cancellation", err)
	}
	if got := entries(t, dir); len(got) != 0 {
		t.Errorf("files left: %q", got)
	}
}

// A cached file is used only when its sum is the pinned one: a file with
// another sum, or a symbolic link, is removed and downloaded again.
func TestEnsureFileCached(t *testing.T) {
	body := []byte("compiler")
	srv := newServer(t, map[string][]byte{"/c": body}, nil)
	dir := t.TempDir()
	path := filepath.Join(dir, "c")
	elsewhere := filepath.Join(t.TempDir(), "c")
	if err := os.WriteFile(elsewhere, body, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name     string
		setup    func() error
		requests int32
	}{
		{"verified", func() error { return os.WriteFile(path, body, 0o755) }, 0},
		{"poisoned", func() error { return os.WriteFile(path, []byte("poisoned"), 0o755) }, 1},
		{"link", func() error { return os.Symlink(elsewhere, path) }, 1},
	} {
		os.Remove(path)
		if err := c.setup(); err != nil {
			t.Fatal(err)
		}
		before := srv.requests.Load()
		announced := false
		if _, err := ensureFile(context.Background(), path, srv.URL+"/c", sumOf(body), 100, func() { announced = true }); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if n := srv.requests.Load() - before; n != c.requests || announced != (n > 0) {
			t.Errorf("%s: %d requests, announced %v; want %d", c.name, n, announced, c.requests)
		}
		info, err := os.Lstat(path)
		if content, _ := os.ReadFile(path); err != nil || !info.Mode().IsRegular() || string(content) != string(body) {
			t.Errorf("%s: %v %v %q; want the verified regular file", c.name, info.Mode(), err, content)
		}
		// Used again in this process: no request.
		before = srv.requests.Load()
		if _, err := ensureFile(context.Background(), path, srv.URL+"/c", sumOf(body), 100, func() {}); err != nil || srv.requests.Load() != before {
			t.Errorf("%s again: %v, %d requests", c.name, err, srv.requests.Load()-before)
		}
	}
}

// Two processes that need the file at once download it once: the second
// waits for the lock and then finds the file.
func TestEnsureFileTwoProcesses(t *testing.T) {
	body := []byte("compiler")
	srv := newServer(t, map[string][]byte{"/c": body}, func() { time.Sleep(500 * time.Millisecond) })
	path := filepath.Join(t.TempDir(), "v", "c")
	var cmds []*exec.Cmd
	var outs []*bytes.Buffer
	for range 2 {
		cmd := exec.Command(os.Args[0])
		cmd.Env = append(os.Environ(), ensureEnv+"="+srv.URL+"/c\t"+path+"\t"+sumOf(body))
		out := &bytes.Buffer{}
		cmd.Stdout, cmd.Stderr = out, out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		cmds, outs = append(cmds, cmd), append(outs, out)
	}
	for i, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			t.Errorf("process %d: %v: %s", i, err, outs[i])
		}
	}
	if n := srv.requests.Load(); n != 1 {
		t.Errorf("%d downloads, want 1", n)
	}
	if got := entries(t, filepath.Dir(path)); len(got) != 1 || got[0] != "c" {
		t.Errorf("files %q, want c alone (lock removed)", got)
	}
}

// A lock that was not touched for lockStale is abandoned: the next run
// takes it over at once.
func TestLockStale(t *testing.T) {
	dir := t.TempDir()
	lock := filepath.Join(dir, ".lock")
	if err := os.WriteFile(lock, []byte("dead"), 0o666); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * lockStale)
	if err := os.Chtimes(lock, old, old); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	release, held, err := acquireLock(context.Background(), lock, func() bool { return false })
	if err != nil || !held {
		t.Fatal(held, err)
	}
	if d := time.Since(start); d > time.Second {
		t.Errorf("took %v for a stale lock", d)
	}
	if content, _ := os.ReadFile(lock); string(content) == "dead" {
		t.Error("the stale lock was not replaced")
	}
	release()
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Errorf("lock left after release: %v", err)
	}
}

// A waiter gives up after lockWait and goes on without the lock, which it
// leaves to its holder; a cancelled context ends the wait with its error.
func TestLockWaitBounded(t *testing.T) {
	old := lockWait
	lockWait = 200 * time.Millisecond
	t.Cleanup(func() { lockWait = old })
	lock := filepath.Join(t.TempDir(), ".lock")
	if err := os.WriteFile(lock, []byte("alive"), 0o666); err != nil {
		t.Fatal(err)
	}
	release, held, err := acquireLock(context.Background(), lock, func() bool { return false })
	if err != nil || held {
		t.Fatal(held, err)
	}
	release()
	if content, _ := os.ReadFile(lock); string(content) != "alive" {
		t.Errorf("the holder's lock was touched: %q", content)
	}
	lockWait = time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, _, err := acquireLock(ctx, lock, func() bool { return false }); err != context.DeadlineExceeded {
		t.Errorf("error %v, want the context's", err)
	}
}

// A server that stalls, before its headers or in the middle of the body,
// ends the download within the timeouts, and nothing is left behind.
func TestFetchStalled(t *testing.T) {
	oldHeader, oldIdle := headerTimeout, idleTimeout
	headerTimeout, idleTimeout = 300*time.Millisecond, 300*time.Millisecond
	t.Cleanup(func() { headerTimeout, idleTimeout = oldHeader, oldIdle })
	hold := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/body" {
			rw.Write([]byte("part"))
			rw.(http.Flusher).Flush()
		}
		<-hold
	}))
	defer srv.Close()
	defer close(hold)
	for path, want := range map[string]string{"/headers": "timeout awaiting response headers", "/body": "nothing received for 300ms"} {
		dir := t.TempDir()
		done := make(chan error, 1)
		go func() {
			done <- fetchFile(context.Background(), filepath.Join(dir, "c"), srv.URL+path, sumOf([]byte("x")), 100, 0o755)
		}()
		select {
		case err := <-done:
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("%s: %v, want %q", path, err, want)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("%s: the stalled download did not end", path)
		}
		if got := entries(t, dir); len(got) != 0 {
			t.Errorf("%s: files left: %q", path, got)
		}
	}
}

// A download's temporary file that a killed run left is removed by the next
// download, which holds the lock; a recent one, maybe a download under way
// elsewhere, stays.
func TestAbandonedDownloadsRemoved(t *testing.T) {
	body := []byte("compiler")
	srv := newServer(t, map[string][]byte{"/c": body}, nil)
	dir := t.TempDir()
	old, recent := filepath.Join(dir, ".download-1.tmp"), filepath.Join(dir, ".download-2.tmp")
	for _, p := range []string{old, recent} {
		if err := os.WriteFile(p, []byte("part"), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	past := time.Now().Add(-2 * lockStale)
	if err := os.Chtimes(old, past, past); err != nil {
		t.Fatal(err)
	}
	if _, err := ensureFile(context.Background(), filepath.Join(dir, "c"), srv.URL+"/c", sumOf(body), 100, func() {}); err != nil {
		t.Fatal(err)
	}
	if got := entries(t, dir); !slices.Equal(got, []string{".download-2.tmp", "c"}) {
		t.Errorf("files %q, want the recent download and the compiler", got)
	}
}

// When the rename fails, as on Windows onto a running compiler, a verified
// file already in place is used; another file there is an error. Neither
// leaves the temporary file behind.
func TestFetchRenameFails(t *testing.T) {
	body := []byte("compiler")
	srv := newServer(t, map[string][]byte{"/c": body}, nil)
	old := rename
	rename = func(string, string) error { return errors.New("in use") }
	t.Cleanup(func() { rename = old })
	for content, wantErr := range map[string]bool{string(body): false, "older": true} {
		dir := t.TempDir()
		path := filepath.Join(dir, "c")
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
		err := fetchFile(context.Background(), path, srv.URL+"/c", sumOf(body), 100, 0o755)
		if (err != nil) != wantErr {
			t.Errorf("in place %q: %v, want an error %v", content, err, wantErr)
		}
		if got := entries(t, dir); !slices.Equal(got, []string{"c"}) {
			t.Errorf("in place %q: files %q", content, got)
		}
	}
}

// Two waiters that find one stale lock both get through: each takes it
// over or waits for the other, and no lock is left after both released.
func TestLockStaleTwoWaiters(t *testing.T) {
	lock := filepath.Join(t.TempDir(), ".lock")
	if err := os.WriteFile(lock, []byte("dead"), 0o666); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-2 * lockStale)
	if err := os.Chtimes(lock, past, past); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for range 2 {
		go func() {
			release, held, err := acquireLock(context.Background(), lock, func() bool { return false })
			if err == nil && !held {
				err = errors.New("not held")
			}
			if err == nil {
				time.Sleep(50 * time.Millisecond)
				release()
			}
			results <- err
		}()
	}
	for range 2 {
		select {
		case err := <-results:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("a waiter did not get through")
		}
	}
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Errorf("lock left: %v", err)
	}
}

// A holder whose lock another process took over (it found it stale) leaves
// the new holder's lock when it releases.
func TestLockReleaseAfterTakeOver(t *testing.T) {
	lock := filepath.Join(t.TempDir(), ".lock")
	release, held, err := acquireLock(context.Background(), lock, func() bool { return false })
	if err != nil || !held {
		t.Fatal(held, err)
	}
	if err := os.WriteFile(lock, []byte("new holder"), 0o666); err != nil {
		t.Fatal(err)
	}
	release()
	if content, err := os.ReadFile(lock); err != nil || string(content) != "new holder" {
		t.Errorf("lock %q, %v; want the new holder's", content, err)
	}
}
