package ui

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/rx"
)

// ui.CopyTextOf runs in the browser only: on the server it panics, as
// ui.CopyText does.
func TestCopyTextOfPanicsOnTheServer(t *testing.T) {
	defer func() {
		if p, _ := recover().(string); !strings.Contains(p, "ui.CopyTextOf:") || !strings.Contains(p, "browser only") {
			t.Errorf("panic %q", p)
		}
	}()
	CopyTextOf(rx.ElementRef{})
}
