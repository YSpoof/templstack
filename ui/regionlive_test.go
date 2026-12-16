package ui

import (
	"context"
	"io"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

var (
	frameLive   = NewShard1("uiFrameTest.live", frameBody, Live())
	framePlain  = NewShard1("uiFrameTest.plain", frameBody)
	frameOuter  = NewShard0("uiFrameTest.outer", func() templ.Component { return templ.Join(text("<p>outer</p>"), frameLive.Component("arg")) })
	frameSignal = NewShard1("uiFrameTest.signal", func(s rx.Signal[string]) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return ref.TextRef("0000000a.3", s.Get(), s).Render(ctx, w)
		})
	}, Live())
)

// frameContent is what the shards of these tests render: a text, and the
// initial value of a state the content declares and shows.
var frameContent = struct{ text, inner string }{"<p>one</p>", "a"}

// frameBody is the content of the shards of these tests, for arg.
func frameBody(arg string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		inner := rx.State(ctx, frameContent.inner)
		if err := ref.TextRef("0000000a.3", inner.Get(), inner).Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, frameContent.text+"<i>"+arg+"</i>")
		return err
	})
}

// frameFallback is the fallback of a deferred shard: frameContent's text.
var frameFallback = templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
	_, err := io.WriteString(w, frameContent.text)
	return err
})

// liveFramePage serves page in the layout of f, with part in the layouts
// right before the page region, for a named visitor, and returns the page.
func liveFramePage(t *testing.T, f frame, part, page templ.Component) string {
	t.Helper()
	return visitorFramePage(t, "v1", f, part, page)
}

var liveWordPattern = regexp.MustCompile(`uiFrameTest\.live [0-9.]+ (?:defer )?live=([0-9]+)`)

// framesAfter renders part twice in the layouts, with change made between,
// and returns the two pages.
func framesAfter(t *testing.T, part func() templ.Component, page templ.Component, change func()) (before, after string) {
	t.Helper()
	old := frameContent
	defer func() { frameContent = old }()
	before = liveFramePage(t, shownFrame, part(), page)
	change()
	return before, liveFramePage(t, shownFrame, part(), page)
}

// Scenario "A layout's live shard is opaque to the frame": the frame digest
// takes its name, instance, other words and arguments, not its generation,
// its content or the state its content declares; renders that differ only
// there share the digest.
func TestFrameDigestLeavesLiveShardsOut(t *testing.T) {
	block := func(inner templ.Component) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if err := ref.BlockOpen(ctx, w, "0000000a.4", 1); err != nil {
				return err
			}
			if err := inner.Render(ctx, w); err != nil {
				return err
			}
			return ref.BlockClose(ctx, w)
		})
	}
	changeAll := func() {
		// The rate rule may hold the frame back up to 100 ms.
		gen := hub.generationFor("uiFrameTest.live", "")
		Invalidate(frameLive)
		for deadline := time.Now().Add(time.Second); hub.generationFor("uiFrameTest.live", "") == gen && time.Now().Before(deadline); {
			time.Sleep(10 * time.Millisecond)
		}
		frameContent = struct{ text, inner string }{"<p>two</p><b>more</b>", "b"}
	}
	for name, part := range map[string]func() templ.Component{
		"in the layout":             func() templ.Component { return frameLive.Component("arg") },
		"deferred":                  func() templ.Component { return frameLive.Defer("arg", frameFallback) },
		"inside a shard of no live": func() templ.Component { return frameOuter.Component() },
		"inside a block":            func() templ.Component { return block(frameLive.Component("arg")) },
		"before more layout":        func() templ.Component { return templ.Join(frameLive.Component("arg"), text("<p>after</p>")) },
		// Two instances: each start comment names its own instance.
		"placed twice": func() templ.Component { return templ.Join(frameLive.Component("arg"), frameLive.Component("arg")) },
	} {
		before, after := framesAfter(t, part, regionPage(0, "<p>page</p>"), changeAll)
		words := [2][]string{liveWordPattern.FindStringSubmatch(before), liveWordPattern.FindStringSubmatch(after)}
		if words[0] == nil || words[1] == nil || words[0][1] == words[1][1] {
			t.Fatalf("%s: the generation did not change: %q %q", name, words[0], words[1])
		}
		if !strings.Contains(after, "<b>more</b>") || name != "deferred" && (!strings.Contains(before, `"a"`) || !strings.Contains(after, `"b"`)) {
			t.Fatalf("%s: the content or its state did not change", name)
		}
		if frameOf(before) == "" || frameOf(before) != frameOf(after) {
			t.Errorf("%s: frames differ: %q %q", name, frameOf(before), frameOf(after))
		}
	}
}

// Scenario "What still makes the frame differ": the live shard's
// arguments, a layout state passed to it, a shard of no live, and the rest
// of the frame; a live shard in the page leaves the frame as it is.
func TestFrameDigestKeepsLiveShardArguments(t *testing.T) {
	base := liveFramePage(t, shownFrame, frameLive.Component("arg"), regionPage(0, ""))
	passed := func(initial string) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return frameSignal.Component(rx.State(ctx, initial)).Render(ctx, w)
		})
	}
	for name, pair := range map[string][2]string{
		"other arguments": {base, liveFramePage(t, shownFrame, frameLive.Component("other"), regionPage(0, ""))},
		"a layout state passed in": {
			liveFramePage(t, shownFrame, passed("x"), regionPage(0, "")),
			liveFramePage(t, shownFrame, passed("y"), regionPage(0, "")),
		},
		"another nav":   {base, liveFramePage(t, frame{html: shownFrame.html, body: shownFrame.body, nav: `<a href="/b">B</a>`, initial: "x", capture: 1}, frameLive.Component("arg"), regionPage(0, ""))},
		"no live shard": {base, liveFramePage(t, shownFrame, text(""), regionPage(0, ""))},
	} {
		if frameOf(pair[0]) == "" || frameOf(pair[0]) == frameOf(pair[1]) {
			t.Errorf("%s: frames equal: %q", name, frameOf(pair[0]))
		}
	}

	t.Run("a shard of no live", func(t *testing.T) {
		before, after := framesAfter(t, func() templ.Component { return framePlain.Component("x") }, regionPage(0, ""), func() { frameContent.text = "<p>two</p>" })
		if frameOf(before) == frameOf(after) {
			t.Errorf("frames equal: %q", frameOf(before))
		}
	})
	t.Run("its inner state", func(t *testing.T) {
		before, after := framesAfter(t, func() templ.Component { return framePlain.Component("x") }, regionPage(0, ""), func() { frameContent.inner = "b" })
		if frameOf(before) == frameOf(after) {
			t.Errorf("frames equal: %q", frameOf(before))
		}
	})
	t.Run("a live shard beside one of no live", func(t *testing.T) {
		part := func() templ.Component { return templ.Join(framePlain.Component("x"), frameLive.Component("arg")) }
		before, after := framesAfter(t, part, regionPage(0, ""), func() { frameContent.text = "<p>two</p>" })
		if frameOf(before) == frameOf(after) {
			t.Errorf("frames equal: %q", frameOf(before))
		}
	})
	t.Run("a live shard in the page", func(t *testing.T) {
		page := func(arg string) templ.Component { return frameLive.Component(arg) }
		in := liveFramePage(t, shownFrame, text(""), page("arg"))
		other := liveFramePage(t, shownFrame, text(""), page("other"))
		none := liveFramePage(t, shownFrame, text(""), regionPage(0, ""))
		if !liveWordPattern.MatchString(in) || frameOf(in) == "" || frameOf(in) != frameOf(other) || frameOf(in) != frameOf(none) {
			t.Errorf("frames %q %q %q", frameOf(in), frameOf(other), frameOf(none))
		}
	})
}

// TestCutSpans: spans come in order, one inside another is left out, two
// that overlap otherwise fail; a section takes each span inside it as its
// stand-in and fails on one that crosses its bounds.
func TestCutSpans(t *testing.T) {
	doc := []byte("0123456789")
	at := func(start, end int, with string) render.Span { return render.Span{Start: start, End: end, With: with} }
	spans, ok := cutSpans([]render.Span{at(6, 8, "b"), at(1, 5, "a"), at(2, 3, "x")})
	if !ok || len(spans) != 2 || spans[0].With != "a" || spans[1].With != "b" {
		t.Fatalf("spans %+v %v", spans, ok)
	}
	pieces, ok := cutSection(doc, 0, 10, spans)
	var got string
	for _, p := range pieces {
		got += string(p)
	}
	if !ok || got != "0a5b89" {
		t.Errorf("section %q %v", got, ok)
	}
	if _, ok := cutSection(doc, 3, 10, spans); ok {
		t.Error("a span across the section's start")
	}
	if pieces, ok := cutSection(doc, 8, 10, spans); !ok || len(pieces) != 1 || string(pieces[0]) != "89" {
		t.Errorf("a section without spans: %q %v", pieces, ok)
	}
	if _, ok := cutSpans([]render.Span{at(1, 5, "a"), at(4, 7, "b")}); ok {
		t.Error("overlapping spans")
	}
}
