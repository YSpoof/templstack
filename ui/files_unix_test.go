//go:build unix

package ui_test

import (
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	internalrender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// A named pipe in the directory is no file of the set: opening it would
// block until a writer comes, in both modes.
func TestFilesSkipsPipes(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.js"), []byte("js"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe.mp3"), 0o600); err != nil {
		t.Skip("no named pipes here:", err)
	}
	for _, dev := range []bool{false, true} {
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer internalrender.SwitchDev(dev)()
			set := ui.Files("/static/", os.DirFS(dir))
			set.URL("app.js")
			mustPanic(t, func() { set.URL("pipe.mp3") })
			if rec := fileRequest(set, http.MethodGet, "/static/pipe.mp3"); rec.Code != http.StatusNotFound {
				t.Errorf("development %v: %d", dev, rec.Code)
			}
		}()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatalf("development %v: blocked on the pipe", dev)
		}
	}
}
