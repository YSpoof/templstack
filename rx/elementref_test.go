package rx_test

import (
	"context"
	"strings"
	"testing"

	irender "github.com/yspoof/templstack/internal/render"
	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// A ref takes the next identity of its render and writes it, with the
// token, in data-ts-ref; its payload entry is the identity.
func TestRefMarker(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	_ = State(ctx, 1)
	r := Ref(ctx)
	items := r.Attr().Items()
	if len(items) != 1 || items[0].Key != "data-ts-ref" || items[0].Value != irender.Marker(ctx, "1") {
		t.Errorf("got %v", items)
	}
	if payload, err := irender.Payload([]any{r}); err != nil || payload != "[1]" {
		t.Errorf("payload %q, %v", payload, err)
	}
	if _, ok := irender.RefOf(r); !ok {
		t.Error("RefOf does not know a ref")
	}
}

// A ref names one element: a second Attr fails the render.
func TestRefOnTwoElements(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	r := Ref(ctx)
	r.Attr()
	defer func() {
		if msg, _ := recover().(string); !strings.Contains(msg, "a ref names one element") {
			t.Errorf("panic %q", msg)
		}
	}()
	r.Attr()
}

// The methods do nothing on the server.
func TestRefMethodsOnTheServer(t *testing.T) {
	r := Ref(ui.NewContext(context.Background()))
	for _, m := range []func(){r.Focus, func() { r.FocusFirst("li") }, func() { r.FocusLast("li") }, r.Blur, r.Select, func() { r.ScrollIntoView(AlignCenter, Smooth) }, r.Click, r.ShowModal, r.Show, r.Close, r.ShowPopover, func() { r.ShowPopoverAt(r) }, r.HidePopover, r.Reset, r.RequestSubmit, r.RequestFullscreen} {
		m()
	}
}

// Inside a shard a ref has the shard's scoped identity, the same on a
// render again of the shard.
func TestRefInAShard(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	inner, instance, err := irender.EnterShard(ctx, "x.s")
	if err != nil || instance != "1" {
		t.Fatal(instance, err)
	}
	r := Ref(inner)
	if v := r.Attr().Items()[0].Value; v != irender.Marker(ctx, "1:0") {
		t.Errorf("marker %v", v)
	}
	if payload, _ := irender.Payload([]any{r}); payload != `["1:0"]` {
		t.Errorf("payload %s", payload)
	}
	again := Ref(irender.ShardScope(ui.NewContext(context.Background()), "1", "x.s"))
	if payload, _ := irender.Payload([]any{again}); payload != `["1:0"]` {
		t.Errorf("render again: payload %s", payload)
	}
}

// An element found by its id: its methods do nothing on the server, it is no
// capture, and Attr panics, saying to write the id on the element.
func TestElementByID(t *testing.T) {
	r := ElementByID("loadButton")
	for _, m := range []func(){r.Focus, func() { r.FocusFirst("li") }, func() { r.FocusLast("li") }, r.Blur, r.Select, func() { r.ScrollIntoView(AlignCenter, Smooth) }, r.Click, r.ShowModal, r.Show, r.Close, r.ShowPopover, func() { r.ShowPopoverAt(r) }, r.HidePopover, r.Reset, r.RequestSubmit, r.RequestFullscreen} {
		m()
	}
	if _, ok := irender.RefOf(r); ok {
		t.Error("RefOf takes an element found by its id for a ref")
	}
	defer func() {
		want := `rx.ElementByID: an element found by its id has no Attr; write id="..." on it`
		if msg, _ := recover().(string); msg != want {
			t.Errorf("panic %q", msg)
		}
	}()
	r.Attr()
}
