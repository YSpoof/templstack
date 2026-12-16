package ref_test

import (
	"context"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/on"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// refToast is the server event of the marker tests.
var refToast = ui.NewEvent("refTest:toast")

// A handler of a server event writes a window marker with the option
// server, after the others; an event not declared with ui.NewEvent fails
// the render, naming ui.NewEvent.
func TestServerEventMarker(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	items := ref.ServerEventRef(ctx, string(refToast), "0000000a.0", ref.Options(on.Once), func(rx.Event) {}, 5).Items()
	if want := render.Marker(ctx, `w refTest:toast/once,server ["5"]`); len(items) != 1 || items[0].Value != want {
		t.Errorf("got %v, want %q", items, want)
	}
	func() {
		defer func() {
			if v := recover(); v == nil || !strings.Contains(v.(error).Error(), "ui.NewEvent") {
				t.Errorf("undeclared: %v", v)
			}
		}()
		ref.ServerEventRef(ctx, "x:never", "0000000a.0", ref.Options(), func() {})
	}()
	mustPanic(t, func() {
		ref.ServerEventRef(ctx, string(refToast), "0000000a.0", ref.Options(on.Keys("enter")), func() {})
	})
}
