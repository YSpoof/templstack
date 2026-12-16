package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// visitorFramePage serves page in the layout of f with part right before
// the page region, for a request whose visitor the application names
// visitor (SnapshotVisitor; "" names no one), and returns the page.
func visitorFramePage(t *testing.T, visitor string, f frame, part, page templ.Component) string {
	t.Helper()
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/x", nil)
	r = r.WithContext(templ.WithNonce(r.Context(), rand32()))
	Page(func(r *http.Request) templ.Component {
		if visitor != "" {
			SnapshotVisitor(r.Context(), visitor)
		}
		return Wrap(layoutOf(f), templ.Join(part, PageRegion(page)))
	}).ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	return rec.Body.String()
}

// livePosition is a layout's part that shows a live state starting from
// value as a reactive text.
func livePosition(value string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		pos := rx.LiveState(ctx, value)
		return ref.TextRef("0000000a.5", pos.Get(), pos).Render(ctx, w)
	})
}

// Scenario "Only a page that names its visitor leaves values out": with
// no visitor named, a layout's live shard's content and a live state's
// value count in the frame digest, as before live frames; with one, they
// do not.
func TestFrameDigestNeedsANamedVisitor(t *testing.T) {
	old := frameContent
	defer func() { frameContent = old }()
	for _, test := range []struct {
		name   string
		part   func() templ.Component
		change func()
	}{
		{"live shard content", func() templ.Component { return frameLive.Component("arg") }, func() { frameContent.text = "<p>two</p>" }},
		{"live state", func() templ.Component { return livePosition(frameContent.inner) }, func() { frameContent.inner = "b" }},
	} {
		for _, visitor := range []string{"", "v1"} {
			frameContent = old
			before := visitorFramePage(t, visitor, shownFrame, test.part(), regionPage(0, ""))
			test.change()
			after := visitorFramePage(t, visitor, shownFrame, test.part(), regionPage(0, ""))
			if frameOf(before) == "" {
				t.Fatalf("%s, visitor %q: no frame", test.name, visitor)
			}
			if equal := frameOf(before) == frameOf(after); equal != (visitor != "") {
				t.Errorf("%s, visitor %q: frames equal %v", test.name, visitor, equal)
			}
		}
	}
}

// A visitor ended during the render, before the script element names it,
// leaves the page without a frame digest when values were left out for the
// visitor named at its start.
func TestFrameDigestVisitorChangedInRender(t *testing.T) {
	ended := templ.ComponentFunc(func(ctx context.Context, _ io.Writer) error {
		SnapshotVisitor(ctx, "")
		return nil
	})
	rec := httptest.NewRecorder()
	Page(func(r *http.Request) templ.Component {
		SnapshotVisitor(r.Context(), "v1")
		return templ.Join(ended, Wrap(layoutOf(shownFrame), templ.Join(livePosition("a"), PageRegion(regionPage(0, "")))))
	}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rec.Code != http.StatusOK || frameOf(rec.Body.String()) != "" {
		t.Errorf("%d, frame %q", rec.Code, frameOf(rec.Body.String()))
	}
}
