package render

import (
	"strings"
	"testing"
)

// spansOf returns Spans of doc without a region.
func spansOf(doc string, cuts ...Cut) []Span {
	return Spans([]byte(doc), cuts, len(doc), len(doc))
}

// TestMarkedSpan: the span runs from its mark to the close that matches
// it, past nested opens and closes; a mark written twice for one note or
// never, or never closed, gives none.
func TestMarkedSpan(t *testing.T) {
	cut := MarkedSpan("<!--ts# T a 1 live=5 []-->", "<!--ts# T a 1 []-->", "<!--ts# T ", "<!--/ts# T-->")
	doc := "<p>x</p><!--ts# T a 1 live=5 []--><!--ts# T b 1.1 []-->in<!--/ts# T--><!--ts# T b 1.2 []--><!--/ts# T-->more<!--/ts# T--><p>y</p><!--/ts# T-->"
	spans := spansOf(doc, cut)
	if len(spans) != 1 || doc[:spans[0].Start] != "<p>x</p>" || doc[spans[0].End:] != "<p>y</p><!--/ts# T-->" || spans[0].With != "<!--ts# T a 1 []--><!--/ts# T-->" {
		t.Errorf("spans %+v", spans)
	}
	for name, doc := range map[string]string{
		"twice":        "<!--ts# T a 1 live=5 []--><!--/ts# T--><!--ts# T a 1 live=5 []--><!--/ts# T-->",
		"none":         "<!--ts# T a 1 live=6 []--><!--/ts# T-->",
		"never closed": "<!--ts# T a 1 live=5 []--><!--ts# T b 1.1 []--><!--/ts# T-->",
		"other token":  "<!--ts# T a 1 live=5 []--><!--/ts# U-->",
	} {
		if spans := spansOf(doc, cut); spans != nil {
			t.Errorf("%s: spans %+v", name, spans)
		}
	}
}

// A mark noted twice whose second copy is never closed cuts neither copy:
// the rule is all of a mark's copies or none.
func TestSpansAllOrNone(t *testing.T) {
	cut := MarkedSpan("<!--ts# T a 1 live=5 []-->", "<!--ts# T a 1 []-->", "<!--ts# T ", "<!--/ts# T-->")
	doc := "<!--ts# T a 1 live=5 []-->x<!--/ts# T--><p>y</p><!--ts# T a 1 live=5 []-->z"
	if spans := spansOf(doc, cut, cut); spans != nil {
		t.Errorf("spans %+v", spans)
	}
}

// Scenarios "Placed twice" and "Counts differ": a mark is cut where the
// page holds it exactly as many times as the render noted it, outside the
// page region, each note the same cut; any other count, or notes of one
// mark that keep differently, cut none.
func TestSpansCount(t *testing.T) {
	text := MarkedSpan("<!--ts$ T 1.5 [0]-->", "<!--ts$ T 1.5 [0]-->", "<!--ts$ T 1.5 [0]-->", "<!--/ts$ T-->")
	attr := ExactSpan(` max="3" data-ts-1.6="T b max [0]"`, ` max="3"`, "")
	two := `<p><!--ts$ T 1.5 [0]-->3<!--/ts$ T--><input max="3" data-ts-1.6="T b max [0]"></p>` +
		`<p><!--ts$ T 1.5 [0]-->3<!--/ts$ T--><input max="3" data-ts-1.6="T b max [0]"></p>`
	if spans := spansOf(two, text, attr, text, attr); len(spans) != 4 {
		t.Errorf("placed twice: spans %+v", spans)
	}
	for name, cuts := range map[string][]Cut{
		"two copies, one note":    {text, attr},
		"two copies, three notes": {text, text, text, attr, attr, attr},
		"other keep": {text, attr, text, ExactSpan(` max="3" data-ts-1.6="T b max [0]"`, ` max="3"`, ` max`),
			MarkedSpan("<!--ts$ T 1.5 [0]-->", "<!--ts$ T 1.5 [0]-->", "<!--ts$ T 1.5 [0]-->", "<!--/ts$ T-->x")},
		"an empty part": {ExactSpan(` data-ts-1.6="T b max [0]"`, "", ""), ExactSpan(` data-ts-1.6="T b max [0]"`, "", "")},
		"no part":       {ExactSpan(`x`, `y`, ""), ExactSpan(`x`, `y`, "")},
	} {
		if spans := spansOf(two, cuts...); spans != nil {
			t.Errorf("%s: spans %+v", name, spans)
		}
	}

	// A cut of either of two marks (Or) counts both: one checkbox and one
	// details element bound to one bool; a mark that is also another's
	// alternative cuts none.
	checked := ExactSpan(` checked data-ts-model="T [0]"`, ` checked`, "")
	open := ExactSpan(` open data-ts-model="T [0]"`, ` open`, "")
	either := checked.Or(open)
	both := `<input checked data-ts-model="T [0]"><details open data-ts-model="T [0]"></details>`
	if spans := spansOf(both, either, either); len(spans) != 2 || both[spans[0].Start:spans[0].End] != " checked" || both[spans[1].Start:spans[1].End] != " open" {
		t.Errorf("either: spans %+v", spans)
	}
	for name, cuts := range map[string][]Cut{"one note": {either}, "three notes": {either, either, either}, "an alternative noted": {either, either, open}} {
		if spans := spansOf(both, cuts...); spans != nil {
			t.Errorf("%s: spans %+v", name, spans)
		}
	}

	// A copy in the region counts for nothing: the region is not in the
	// frame; nor one that crosses its bounds, which is not cut.
	region := strings.Index(two, "</p>") + len("</p>")
	if spans := Spans([]byte(two), []Cut{text, attr}, region, len(two)); len(spans) != 2 || spans[1].End > region {
		t.Errorf("a copy in the region: spans %+v", spans)
	}
	if spans := Spans([]byte(two), []Cut{text}, region+5, len(two)); len(spans) != 1 || spans[0].Start != 3 {
		t.Errorf("a copy across the region's start: spans %+v", spans)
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
