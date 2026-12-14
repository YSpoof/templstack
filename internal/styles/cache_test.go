package styles

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The cache directories are created 0700, and one that other users can
// write is refused: they could swap the compiler between its check and its
// run.
func TestCacheDirectoryPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no permission bits")
	}
	body := []byte("compiler")
	srv := newServer(t, map[string][]byte{"/c": body}, nil)
	dir := filepath.Join(t.TempDir(), "templstack", "tailwindcss-v1")
	path := filepath.Join(dir, "c")
	ensure := func() error { return ensureFile(context.Background(), path, srv.URL+"/c", sumOf(body), 100, func() {}) }
	if err := ensure(); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{dir, filepath.Dir(dir)} {
		if info, err := os.Stat(d); err != nil || info.Mode().Perm() != 0o700 {
			t.Errorf("%s: %v %v; want 0700", d, info.Mode(), err)
		}
	}
	for _, c := range []struct {
		dir  string
		mode os.FileMode
	}{{dir, 0o777}, {dir, 0o720}, {filepath.Dir(dir), 0o707}} {
		if err := os.Chmod(c.dir, c.mode); err != nil {
			t.Fatal(err)
		}
		if err := ensure(); err == nil || !strings.Contains(err.Error(), "writable by other users") {
			t.Errorf("%s %v: %v", c.dir, c.mode, err)
		}
		if err := os.Chmod(c.dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
}

// A cached file is hashed again on every use: one changed in place with its
// size and modification time kept is not taken.
func TestCachedHashedOnEveryUse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c")
	body := []byte("compiler")
	if err := os.WriteFile(path, body, 0o755); err != nil {
		t.Fatal(err)
	}
	if ok, err := cached(path, sumOf(body)); !ok || err != nil {
		t.Fatalf("cached: %v %v", ok, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteAt([]byte("x"), 0); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if ok, err := cached(path, sumOf(body)); ok || err != nil {
		t.Errorf("a file changed in place was taken: %v %v", ok, err)
	}
}
