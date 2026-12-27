//go:build unix

package styles

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// A named pipe at a daisyUI file's name is not read, which would never
// end, and no signal would end it either: the file replaces it, as it
// replaces a link (cmd/templstack, TestWritePhaseReadsNoPipe).
func TestDaisyuiReadsNoPipe(t *testing.T) {
	plugin := pinDaisyui(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "daisyui.mjs")
	if err := syscall.Mkfifo(path, 0o666); err != nil {
		t.Skipf("no named pipe here: %v", err)
	}
	t.Cleanup(func() { // frees a reader left
		if f, err := os.OpenFile(path, os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
			f.Close()
		}
	})
	done := make(chan error, 1)
	go func() {
		_, _, err := Daisyui(context.Background(), dir)
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("Daisyui waits for a named pipe")
	}
	if info, err := os.Lstat(path); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("the file did not replace the pipe: %v, %v", info, err)
	}
	if got, _ := os.ReadFile(path); string(got) != string(plugin) {
		t.Errorf("daisyui.mjs = %q", got)
	}
}
