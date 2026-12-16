package ui

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// The frame digest and what a page adds to its document beyond its region:
// the code modules its markers use are named by the signal table's member m
// and preloaded from the head. Neither is part of the frame, so two pages of
// one layout chain whose regions use different code modules share the
// digest, as does a page that uses none.
func TestFrameDigestLeavesCodeModulesOut(t *testing.T) {
	uses := func(modules ...string) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for _, m := range modules {
				render.From(ctx).UseCode(m)
			}
			return regionPage(1, "<p>code</p>").Render(ctx, w)
		})
	}
	a := framePage(t, shownFrame, uses("code-aaaaaaaaaaaaaaaaaaaaaaaa.js"))
	b := framePage(t, shownFrame, uses("code-bbbbbbbbbbbbbbbbbbbbbbbb.js", "code-cccccccccccccccccccccccc.js"))
	none := framePage(t, shownFrame, uses())
	for name, page := range map[string]string{"a": a, "b": b} {
		if !strings.Contains(page, `"m":["code`) {
			t.Errorf("%s: no member m in the table:\n%s", name, page)
		}
	}
	if strings.Contains(none, `"m":`) {
		t.Errorf("a page without code modules names some:\n%s", none)
	}
	if frameOf(a) == "" || frameOf(a) != frameOf(b) || frameOf(a) != frameOf(none) {
		t.Errorf("frames differ: %q %q %q", frameOf(a), frameOf(b), frameOf(none))
	}
}
