package pagetest

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// fwdKey is the expression table of forwarded.templ.
const fwdKey = "427e8eba"

// buttonMarkers returns the marker attributes of the button with id in
// page, by name, in their order.
func buttonMarkers(t *testing.T, page, id string) [][2]string {
	t.Helper()
	tag := regexp.MustCompile(`<button id="` + id + `"([^>]*)>`).FindStringSubmatch(page)
	if tag == nil {
		t.Fatalf("no button %s in %s", id, page)
	}
	var markers [][2]string
	for _, m := range regexp.MustCompile(` (data-ts-[^=]+)="([^"]*)"`).FindAllStringSubmatch(tag[1], -1) {
		markers = append(markers, [2]string{m[1], m[2]})
	}
	return markers
}

// TestForwardedMarker renders one handler spread directly and forwarded to
// a component: the component's button carries the marker of the direct
// spread, under the reference of its own call site. A handler the caller
// and the component both give one button makes two markers, in the order
// of the spreads; a component that never spreads its parameter renders, and
// the handler is nowhere in the page.
func TestForwardedMarker(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	var b strings.Builder
	if err := Forwarded().Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	page := b.String()
	direct, forwarded := buttonMarkers(t, page, "direct"), buttonMarkers(t, page, "forwarded")
	if len(direct) != 1 || len(forwarded) != 1 || direct[0][0] != "data-ts-"+fwdKey+".0" || forwarded[0][0] != "data-ts-"+fwdKey+".1" ||
		direct[0][1] != forwarded[0][1] || !strings.Contains(direct[0][1], "e click ") {
		t.Errorf("direct %q, forwarded %q", direct, forwarded)
	}
	both := buttonMarkers(t, page, "both")
	if len(both) != 2 || both[0][0] != "data-ts-"+fwdKey+".2" || both[1][0] != "data-ts-"+fwdKey+".4" {
		t.Errorf("both: %q, want the caller's marker, then the component's", both)
	}
	if !strings.Contains(page, `<p id="ignored">ignored</p>`) || strings.Contains(page, fwdKey+".3") {
		t.Errorf("a parameter never spread: %s", page)
	}
}

// TestForwardedInShard renders a shard whose content forwards a handler on
// its signal argument: the marker captures the shard's signal.
func TestForwardedInShard(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	var b strings.Builder
	if err := fwdShard.Component(rx.State(ctx, 3)).Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	if markers := buttonMarkers(t, b.String(), "inShard"); len(markers) != 1 || markers[0][0] != "data-ts-"+fwdKey+".5" {
		t.Errorf("markers %q in %s", markers, b.String())
	}
}

// TestForwardedForeignSignal renders a template that forwards a handler
// on a signal of another render to a component: the render fails as it
// does for a direct spread.
func TestForwardedForeignSignal(t *testing.T) {
	other := rx.State(ui.NewContext(context.Background()), 1)
	defer func() {
		if msg := fmt.Sprint(recover()); !strings.Contains(msg, "a signal created by another render") {
			t.Errorf("panic %q", msg)
		}
	}()
	FwdForeign(other).Render(ui.NewContext(context.Background()), &strings.Builder{})
}

// TestForwardedNotSpread renders a forwarded handler in a render that keeps
// a signal table: the signal it captures reaches the table only when the
// component spreads it.
func TestForwardedNotSpread(t *testing.T) {
	for _, show := range []bool{false, true} {
		rc := &render.Context{}
		rc.KeepTable()
		ctx := render.With(context.Background(), rc)
		var b strings.Builder
		if err := FwdNote(show).Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		if table := rc.SignalTable(); strings.Contains(table, "private note") != show || strings.Contains(b.String(), fwdKey+".6") != show {
			t.Errorf("show %v: table %q, page %s", show, table, b.String())
		}
	}
}

// TestForwardedNothing: Join() forwards nothing and the button renders
// bare; a nil templ.Attributer fails in templ's runtime, which calls its
// Items, as the documentation says.
func TestForwardedNothing(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	var b strings.Builder
	if err := FwdButton("none", rx.Join()).Render(ctx, &b); err != nil || b.String() != `<button id="none">none</button>` {
		t.Errorf("Join(): %v, %s", err, b.String())
	}
	defer func() {
		if recover() == nil {
			t.Error("a nil templ.Attributer rendered")
		}
	}()
	FwdButton("nil", nil).Render(ctx, &b)
}

// TestForwardedBesideClass renders handlers forwarded to a button with a
// reactive class, alone and joined with a title: the button carries the
// class, its marker and the click marker, and the title. Join() adds
// nothing.
func TestForwardedBesideClass(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	var b strings.Builder
	if err := FwdBusyCaller().Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	page := b.String()
	for _, id := range []string{"busyClick", "busyJoin"} {
		markers := buttonMarkers(t, page, id)
		if len(markers) != 2 || !strings.Contains(markers[0][1], " c busy ") || !strings.Contains(markers[1][1], " e click ") {
			t.Errorf("%s: markers %q", id, markers)
		}
	}
	if !regexp.MustCompile(`<button id="busyClick" class="btn"`).MatchString(page) || !regexp.MustCompile(`<button id="busyJoin" class="btn"[^>]* title="t"`).MatchString(page) {
		t.Errorf("class or title: %s", page)
	}
	b.Reset()
	if err := FwdBusy("none", rx.Join()).Render(ctx, &b); err != nil || len(buttonMarkers(t, b.String(), "none")) != 1 {
		t.Errorf("Join(): %v, %s", err, b.String())
	}
}

// TestForwardedClassBesideClass renders a class, in any case, forwarded to
// the button of a reactive class, and a style forwarded beside a reactive
// style: the render fails, naming the attribute and the fix.
func TestForwardedClassBesideClass(t *testing.T) {
	for _, c := range []struct {
		page interface {
			Render(context.Context, io.Writer) error
		}
		want string
	}{
		{FwdBusy("class", templ.Attributes{"class": "x"}), "rx.Class: the attributes spread on <button> carry class, which Class manages here: pass classes as a component parameter and give them to Class, or set them on an element around it"},
		{FwdNoted(templ.Attributes{"class": "x"}), "carry class, which Class manages here"},
		{FwdStyled(templ.Attributes{"style": "color: red"}), "rx.Style: the attributes spread on <p> carry style, which Style manages here: pass styles as a component parameter and give them to Style"},
	} {
		func() {
			defer func() {
				if msg := fmt.Sprint(recover()); !strings.Contains(msg, c.want) {
					t.Errorf("panic %q, want %q", msg, c.want)
				}
			}()
			c.page.Render(ui.NewContext(context.Background()), io.Discard)
		}()
	}
}
