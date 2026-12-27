package styles

import (
	"bytes"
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
	ensure := func() error {
		_, err := ensureFile(context.Background(), path, srv.URL+"/c", sumOf(body), 100, func() {})
		return err
	}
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

// A cache directory that belongs to another user is refused whatever its
// mode: its owner can write it, and swap the compiler between its check and
// its run. (One that belongs to root is taken: root needs no directory.)
func TestCacheDirectoryOwner(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("no owner to tell from the user")
	}
	body := []byte("compiler")
	srv := newServer(t, map[string][]byte{"/c": body}, nil)
	dir := filepath.Join(t.TempDir(), "templstack", "tailwindcss-v1")
	path := filepath.Join(dir, "c")
	ensure := func() error {
		_, err := ensureFile(context.Background(), path, srv.URL+"/c", sumOf(body), 100, func() {})
		return err
	}
	if err := ensure(); err != nil {
		t.Fatal(err)
	}
	// The user is someone else now: the directories, 0700, are not theirs.
	real := euid
	t.Cleanup(func() { euid = real })
	euid = func() int { return real() + 1 }
	if err := ensure(); err == nil || !strings.Contains(err.Error(), "belongs to another user") {
		t.Errorf("a cache directory of another user: %v", err)
	}
}

// The check is of the real directory and its real parent: a version
// directory that is a link is judged where it leads, not by the directory
// the link stands in.
func TestCacheDirectoryLinked(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no permission bits")
	}
	body := []byte("compiler")
	srv := newServer(t, map[string][]byte{"/c": body}, nil)
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	open, parent := filepath.Join(base, "open"), filepath.Join(base, "cache", "templstack")
	real, dir := filepath.Join(open, "real"), filepath.Join(parent, "tailwindcss-v1")
	for _, d := range []string{real, parent} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(open, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, dir); err != nil {
		t.Skipf("no link here: %v", err)
	}
	_, err = ensureFile(context.Background(), filepath.Join(dir, "c"), srv.URL+"/c", sumOf(body), 100, func() {})
	if err == nil || !strings.Contains(err.Error(), open+" is writable by other users") {
		t.Errorf("a version directory linked into %s, mode 0777: %v", open, err)
	}
	if got := entries(t, real); len(got) != 0 {
		t.Errorf("downloaded into it: %q", got)
	}
}

// The version directory may be a link of the user's own. It is resolved
// once: the compiler is checked, hashed and run where the link led then, so
// the path returned is the resolved one and a link pointed elsewhere later
// changes nothing. A link that stands in a directory other users can write
// is refused though it leads to a private one: they chose where it leads.
func TestTailwindLinkedVersionDirectory(t *testing.T) {
	asset, err := platformAsset()
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("no pinned compiler, or no permission bits")
	}
	body := []byte("the compiler")
	srv := newServer(t, map[string][]byte{"/v4.0.0/" + asset: body}, nil)
	setRelease(t, &TailwindRelease, Release{Version: "v4.0.0", BaseURL: srv.URL + "/", Sums: map[string]string{asset: sumOf(body)}})
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cache, real := filepath.Join(base, "cache"), filepath.Join(base, "private", "real")
	parent := filepath.Join(cache, "templstack")
	for _, d := range []string{real, parent} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(real, filepath.Join(parent, "tailwindcss-v4.0.0")); err != nil {
		t.Skipf("no link here: %v", err)
	}
	old := CacheDir
	CacheDir = func() (string, error) { return cache, nil }
	t.Cleanup(func() { CacheDir = old })
	t.Setenv("TEMPLSTACK_TAILWIND", "")

	got, err := Tailwind(context.Background(), &bytes.Buffer{})
	if want := filepath.Join(real, asset); err != nil || got != want {
		t.Errorf("Tailwind = %q, %v; want the resolved path %q", got, err, want)
	}
	if err := os.Chmod(parent, 0o777); err != nil {
		t.Fatal(err)
	}
	if got, err := Tailwind(context.Background(), &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), parent+" is writable by other users") {
		t.Errorf("the link stands in a directory of mode 0777: %q, %v", got, err)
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
