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

// The content names of exprs.js and pages.js on the script element are
// those of the build, the same on every page of it: two pages of one layout
// chain whose regions differ share the head digest and the frame digest.
// (Pages of two trees name other files: their head digests differ,
// treetest's TestContentNamesInTheHead.)
func TestDigestsKeepContentNames(t *testing.T) {
	a := framePage(t, shownFrame, regionPage(1, "<p>a</p>"))
	b := framePage(t, shownFrame, regionPage(3, "<p>bb</p>"))
	for name, page := range map[string]string{"a": a, "b": b} {
		if !strings.Contains(page, contentAttributes()) {
			t.Errorf("%s: no content names:\n%s", name, page)
		}
	}
	headA, headB := headDigestAttr.FindStringSubmatch(a), headDigestAttr.FindStringSubmatch(b)
	if headA == nil || headB == nil || headA[1] != headB[1] {
		t.Errorf("head digests differ: %v %v", headA, headB)
	}
	if frameOf(a) == "" || frameOf(a) != frameOf(b) {
		t.Errorf("frames differ: %q %q", frameOf(a), frameOf(b))
	}
}
