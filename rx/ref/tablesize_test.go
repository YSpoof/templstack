package ref_test

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/on"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// markerBytes renders n handler markers that capture one signal holding a
// string of s bytes, in a render with a signal table when table is set, and
// returns the bytes of the markers and of the table, and of one marker.
func markerBytes(n, s int, table bool) (total, one int) {
	rc := &render.Context{}
	if table {
		rc.KeepTable()
	}
	ctx := render.With(context.Background(), rc)
	value := rx.State(ctx, strings.Repeat("x", s))
	for range n {
		for _, kv := range ref.OnRef(ctx, "click", "ab.0", func() {}, value, 7).Items() {
			one = len(kv.Value.(string))
			total += one
		}
	}
	return total + len(rc.SignalTable()), one
}

// Scenario "Linear size": in a page render, doubling the markers adds no
// more than their own bytes, and doubling the value adds it once.
func TestTableLinearSize(t *testing.T) {
	const n, s = 200, 5000
	base, one := markerBytes(n, s, true)
	if one >= s {
		t.Fatalf("a marker of %d bytes carries the value", one)
	}
	if twice, _ := markerBytes(2*n, s, true); twice-base > n*one {
		t.Errorf("doubling %d markers added %d bytes, more than %d markers of %d", n, twice-base, n, one)
	}
	if larger, _ := markerBytes(n, 2*s, true); larger-base >= 2*s {
		t.Errorf("doubling a value of %d bytes added %d", s, larger-base)
	}
	// A render without a table writes the value in every marker.
	if inline, _ := markerBytes(n, s, false); inline < n*s {
		t.Errorf("an inline render of %d markers is %d bytes, less than %d values", n, inline, n)
	}
}

// The markers of framework event handlers (on.Flash, on.Failure, on.Mount),
// document and window handlers, active handlers and texts, as the goldens of
// internal/templgen write them (frameworkevents, mount), go through the
// common writer: in a render with a signal table each refers to it, and
// the table holds the signal once.
func TestTableMarkerKinds(t *testing.T) {
	rc := &render.Context{}
	rc.KeepTable()
	ctx := render.With(context.Background(), rc)
	last := rx.State(ctx, "start")
	var attrs []string
	for _, a := range []interface {
		Items() []templ.KeyValue[string, any]
	}{
		ref.TriggerRef(ctx, "flash", "ab.0", 0, nil, func(on.FlashMessage) {}, last),
		ref.TriggerRef(ctx, "failure", "ab.1", 0, nil, func(on.RequestFailure) {}, last),
		ref.TriggerRef(ctx, "mount", "ab.2", 0, nil, func() {}, last),
		ref.OnDocumentRef(ctx, "keydown", "ab.3", func() {}, last),
		ref.OnWindowRef(ctx, "resize", "ab.4", func() {}, last),
		ref.ActiveHandlerRef(ctx, "e", "wheel", "ab.5", nil, func() {}, last),
	} {
		for _, kv := range a.Items() {
			attrs = append(attrs, kv.Value.(string))
		}
	}
	var text strings.Builder
	if err := ref.TextRef("ab.6", last.Get(), last).Render(ctx, &text); err != nil {
		t.Fatal(err)
	}
	for _, a := range attrs {
		if strings.Contains(a, "start") || !strings.Contains(a, "[0]") {
			t.Errorf("marker %q does not refer to the table", a)
		}
	}
	if !strings.Contains(text.String(), " ab.6 [[0]]-->start<") {
		t.Errorf("text marker %q does not refer to the table", text.String())
	}
	// A keyed binding (rx.BindAt) refers to its rows the same way.
	type row struct {
		Key  int
		Name string
	}
	rows := rx.State(ctx, []row{{1, "unique name"}})
	model := ""
	for _, kv := range ref.BindAtRef(ctx, rows, 1, "Name").Items() {
		if kv.Key == "data-ts-model" {
			model, _ = kv.Value.(string)
		}
	}
	if !strings.Contains(model, "[[1],") || strings.Contains(model, "unique name") {
		t.Errorf("keyed binding %q does not refer to the table", model)
	}
	if got, want := rc.SignalTable(), `<!--ts= `+rc.Token()+` {"s":[[0,"t","start"],[1,"[{Key:i,Name:t}]",[{"Key":"1","Name":"unique name"}]]]}-->`; got != want {
		t.Errorf("table %s, want %s", got, want)
	}
}
