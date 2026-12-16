package render

import (
	"strings"
	"testing"
)

// TestMarkedSpan: the span runs from its mark to the close that matches
// it, past nested opens and closes; a mark written twice or never, or
// never closed, gives none.
func TestMarkedSpan(t *testing.T) {
	cut := MarkedSpan("<!--ts# T a 1 live=5 []-->", "<!--ts# T a 1 []-->", "<!--ts# T ", "<!--/ts# T-->")
	doc := "<p>x</p><!--ts# T a 1 live=5 []--><!--ts# T b 1.1 []-->in<!--/ts# T--><!--ts# T b 1.2 []--><!--/ts# T-->more<!--/ts# T--><p>y</p><!--/ts# T-->"
	span, ok := cut([]byte(doc))
	if !ok || doc[:span.Start] != "<p>x</p>" || doc[span.End:] != "<p>y</p><!--/ts# T-->" || span.With != "<!--ts# T a 1 []--><!--/ts# T-->" {
		t.Errorf("span %+v %v: %q", span, ok, doc[span.Start:span.End])
	}
	for name, doc := range map[string]string{
		"twice":        "<!--ts# T a 1 live=5 []--><!--/ts# T--><!--ts# T a 1 live=5 []--><!--/ts# T-->",
		"none":         "<!--ts# T a 1 live=6 []--><!--/ts# T-->",
		"never closed": "<!--ts# T a 1 live=5 []--><!--ts# T b 1.1 []--><!--/ts# T-->",
		"other token":  "<!--ts# T a 1 live=5 []--><!--/ts# U-->",
	} {
		if span, ok := cut([]byte(doc)); ok {
			t.Errorf("%s: span %+v", name, span)
		}
	}
}

// TestCutting: the frame digest leaves spans out of the frame alone, not
// inside the page region or an opaque span, and only for a render that
// names its visitor; captures inside an opaque span are not in the frame.
func TestCutting(t *testing.T) {
	rc := &Context{}
	if !rc.InFrame() || rc.Cutting() {
		t.Error("a render of no named visitor cuts")
	}
	rc.NamedVisitor = true
	_ = rc.Opaque(func() error {
		if rc.InFrame() || rc.Cutting() {
			t.Error("in the frame inside an opaque span")
		}
		return nil
	})
	rc.regionDepth++
	if rc.Cutting() {
		t.Error("cutting inside the region")
	}
	rc.regionDepth--
	rc.NoteCut(MarkedSpan("a", "a", "(", ")"))
	if len(rc.Cuts()) != 1 || !rc.Cutting() {
		t.Errorf("cuts %d, cutting %v", len(rc.Cuts()), rc.Cutting())
	}
	var none *Context
	if none.InFrame() || none.Cutting() || none.Cuts() != nil || none.Opaque(func() error { return nil }) != nil {
		t.Error("a nil context")
	}
}

// TestFrameTableOpaque: the entries only an opaque span's markers captured
// (a layout's live shard's state, form, derived value) leave the frame's
// part of the table; one captured outside it too, before or after, stays.
func TestFrameTableOpaque(t *testing.T) {
	withFakes(t, map[int]any{0: 1, 1: 2, 2: 3, 3: 4})
	rc := tableRender(t)
	argument := &fakeSignal{id: ID{Key: 0, N: 0}}
	inner := &fakeSignal{id: ID{Key: 1, Instance: "1", N: 0}}
	later := &fakeSignal{id: ID{Key: 2, Instance: "2", N: 0}}
	payloadOf(t, rc, argument)
	_ = rc.Opaque(func() error {
		payloadOf(t, rc, argument, inner, later, FormCapture{Name: "inside"})
		return nil
	})
	payloadOf(t, rc, later)
	want := `[0,"i","1"]` + "\n" + `["2:0","i","3"]` + "\n"
	if got := rc.FrameTable(); got != want {
		t.Errorf("frame table\n%s\nwant\n%s", got, want)
	}
	if got := rc.SignalTable(); !strings.Contains(got, `["1:0","i","2"]`) || !strings.Contains(got, `"inside"`) {
		t.Errorf("the whole table lost an entry: %s", got)
	}
}
