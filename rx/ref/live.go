package ref

import (
	"context"
	"io"
	"strings"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
)

// The forms below note, for a marker of the layouts that renders a value
// from live state (rx.LiveState, render.Context.Live), the span the frame
// digest leaves out: the value, never the marker.

// liveText notes the text between start and end, the comments of a
// reactive text, when captures hold live state.
func liveText(ctx context.Context, start, end string, captures []any) {
	if rc := render.From(ctx); rc.Live(captures) {
		rc.NoteCut(render.MarkedSpan(start, start, start, end))
	}
}

// liveBlock reports whether a block whose start comment is start renders
// its body from live state in captures, and notes the body and the
// identities of its end comment then.
func liveBlock(ctx context.Context, start string, captures []any) bool {
	rc := render.From(ctx)
	if !rc.Live(captures) {
		return false
	}
	open := strings.TrimSuffix(render.CommentStart(ctx, "ts%", ""), "-->")
	rc.NoteCut(render.MarkedSpan(start, start, open, strings.TrimSuffix(render.CommentEnd(ctx, "ts%"), "-->")))
	return true
}

// liveAttrs notes, when captures hold live state, the attribute at of
// attrs, which a marker follows in attrs, as the frame counts it: with in
// place of it. A checked attribute counts as open too: OpenRef renames it
// on a details element.
func liveAttrs(ctx context.Context, attrs templ.OrderedAttributes, at int, with templ.OrderedAttributes, captures []any) {
	if render.From(ctx).Live(captures) {
		cutAttr(ctx, attrs, at, with)
	}
}

// cutAttr notes the attribute at of attrs as liveAttrs does, for a value
// rendered from live state: once, as either checked or open for a checked
// attribute, so that each element bound counts one note.
func cutAttr(ctx context.Context, attrs templ.OrderedAttributes, at int, with templ.OrderedAttributes) {
	cut := func(attrs templ.OrderedAttributes) render.Cut {
		part := attributes(ctx, attrs[at:at+1])
		return render.ExactSpan(part+attributes(ctx, attrs[at+1:]), part, attributes(ctx, with))
	}
	c := cut(attrs)
	if attrs[at].Key == "checked" {
		open := append(templ.OrderedAttributes{}, attrs...)
		open[at].Key = "open"
		c = c.Or(cut(open))
	}
	render.From(ctx).NoteCut(c)
}

// attributes returns attrs as templ writes them in an element.
func attributes(ctx context.Context, attrs templ.OrderedAttributes) string {
	var b strings.Builder
	_ = templruntime.RenderAttributes(ctx, &b, io.Discard, "", attrs)
	return b.String()
}
