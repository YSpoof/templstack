package styles

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDaisyui(t *testing.T) {
	plugin, theme := []byte("export default 1;\n"), []byte("export default 2;\n")
	files := map[string][]byte{"/v5.0.0/daisyui.mjs": plugin, "/v5.0.0/daisyui-theme.mjs": theme}
	srv := newServer(t, files, nil)
	pins := map[string]string{"daisyui.mjs": sumOf(plugin), "daisyui-theme.mjs": sumOf(theme)}
	setRelease(t, &DaisyuiRelease, Release{Version: "v5.0.0", BaseURL: srv.URL + "/", Sums: pins})
	dir := t.TempDir()
	ctx := context.Background()

	created, replaced, err := Daisyui(ctx, dir)
	if err != nil || !slices.Equal(created, DaisyuiFiles) || replaced != nil {
		t.Fatalf("first: created %q, replaced %q, %v", created, replaced, err)
	}
	for name, want := range map[string][]byte{"daisyui.mjs": plugin, "daisyui-theme.mjs": theme} {
		if got, _ := os.ReadFile(filepath.Join(dir, name)); string(got) != string(want) {
			t.Errorf("%s = %q", name, got)
		}
	}

	// Equal files are left alone.
	old := time.Now().Add(-time.Hour)
	for _, name := range DaisyuiFiles {
		if err := os.Chtimes(filepath.Join(dir, name), old, old); err != nil {
			t.Fatal(err)
		}
	}
	created, replaced, err = Daisyui(ctx, dir)
	if err != nil || created != nil || replaced != nil {
		t.Errorf("again: created %q, replaced %q, %v", created, replaced, err)
	}
	for _, name := range DaisyuiFiles {
		if info, _ := os.Stat(filepath.Join(dir, name)); !info.ModTime().Equal(old) {
			t.Errorf("%s rewritten", name)
		}
	}

	// A file that differs is replaced (an update).
	if err := os.WriteFile(filepath.Join(dir, "daisyui.mjs"), []byte("older"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(dir, "daisyui.mjs"), 0o600); err != nil {
		t.Fatal(err)
	}
	created, replaced, err = Daisyui(ctx, dir)
	if err != nil || created != nil || !slices.Equal(replaced, []string{"daisyui.mjs"}) {
		t.Errorf("update: created %q, replaced %q, %v", created, replaced, err)
	}
	if info, _ := os.Stat(filepath.Join(dir, "daisyui.mjs")); info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v, want the old file's", info.Mode().Perm())
	}
	if got := entries(t, dir); len(got) != 2 {
		t.Errorf("files %q", got)
	}
}

// One file with a wrong sum: neither is written.
func TestDaisyuiBadSum(t *testing.T) {
	plugin, theme := []byte("export default 1;\n"), []byte("export default 2;\n")
	srv := newServer(t, map[string][]byte{"/v5.0.0/daisyui.mjs": plugin, "/v5.0.0/daisyui-theme.mjs": theme}, nil)
	for _, bad := range DaisyuiFiles {
		pins := map[string]string{"daisyui.mjs": sumOf(plugin), "daisyui-theme.mjs": sumOf(theme)}
		pins[bad] = strings.Repeat("f", 64)
		setRelease(t, &DaisyuiRelease, Release{Version: "v5.0.0", BaseURL: srv.URL + "/", Sums: pins})
		dir := t.TempDir()
		if _, _, err := Daisyui(context.Background(), dir); err == nil || !strings.Contains(err.Error(), bad) {
			t.Errorf("%s wrong: %v", bad, err)
		}
		if got := entries(t, dir); len(got) != 0 {
			t.Errorf("%s wrong: files %q", bad, got)
		}
	}
}
