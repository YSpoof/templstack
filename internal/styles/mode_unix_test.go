//go:build unix

package styles

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// pinDaisyui serves a daisyUI release and pins it; it returns the content
// of daisyui.mjs.
func pinDaisyui(t *testing.T) (plugin []byte) {
	t.Helper()
	plugin, theme := []byte("export default 1;\n"), []byte("export default 2;\n")
	srv := newServer(t, map[string][]byte{"/v5.0.0/daisyui.mjs": plugin, "/v5.0.0/daisyui-theme.mjs": theme}, nil)
	pins := map[string]string{"daisyui.mjs": sumOf(plugin), "daisyui-theme.mjs": sumOf(theme)}
	setRelease(t, &DaisyuiRelease, Release{Version: "v5.0.0", BaseURL: srv.URL + "/", Sums: pins})
	return plugin
}

// A file templstack daisyui creates gets what the process's umask leaves
// of 0666, as a file templstack generate creates does (cmd/templstack,
// writeFile) and as every tool gives a new source file: a fixed 0644 would
// make it readable by everyone under a umask of 077, and not writable by
// the group under one of 002.
func TestDaisyuiNewFileMode(t *testing.T) {
	pinDaisyui(t)
	for _, c := range []struct{ umask, want int }{{0o077, 0o600}, {0o002, 0o664}} {
		dir := t.TempDir()
		old := syscall.Umask(c.umask)
		_, _, err := Daisyui(context.Background(), dir)
		syscall.Umask(old)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range DaisyuiFiles {
			if info, err := os.Stat(filepath.Join(dir, name)); err != nil || int(info.Mode().Perm()) != c.want {
				t.Errorf("umask %04o: %s has mode %v (%v), want %04o", c.umask, name, info.Mode().Perm(), err, c.want)
			}
		}
		if got := entries(t, dir); len(got) != len(DaisyuiFiles) {
			t.Errorf("umask %04o: files %q", c.umask, got)
		}
	}
}

// The mode kept is that of a regular file standing at the name itself. What
// a link there leads to says nothing about the new file: a link to
// /dev/null, 0666, gives no file everyone can write under a umask of 077.
func TestDaisyuiLinkModeNotKept(t *testing.T) {
	pinDaisyui(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "daisyui.mjs")
	if err := os.Symlink("/dev/null", path); err != nil {
		t.Skipf("no link here: %v", err)
	}
	old := syscall.Umask(0o077)
	_, _, err := Daisyui(context.Background(), dir)
	syscall.Umask(old)
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
		t.Errorf("daisyui.mjs: %v, %v; want a regular file of mode 0600", info.Mode(), err)
	}
}
