package ui

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
)

// cutValue is what the resources of the cut tests return before their
// argument: the data that changes on the server.
var cutValue = "3"

// A live resource and one that is not, both reading cutValue.
var (
	liveResCut  = NewResource1("uiLiveResTest.cut", func(cx *Cx, s string) (string, error) { return cutValue + s, nil }, Live())
	plainResCut = NewResource1("uiLiveResTest.cutPlain", func(cx *Cx, s string) (string, error) { return cutValue + s, nil })
)

// cutForms are layouts that show the resource q for the argument other, as
// a consumer, in each form the frame cuts.
var cutForms = map[string]func(q Resource1[string, string], other string) templ.Component{
	"text": func(q Resource1[string, string], other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			return ref.TextRef("0000000a.5", q.Get(ref.Consumed(ctx), other), q, other).Render(ctx, w)
		})
	},
	"attribute": func(q Resource1[string, string], other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			return element(ctx, w, "meter", ref.AttrRef(ctx, "data-at", "0000000a.6", q.Get(ref.Consumed(ctx), other), q, other))
		})
	},
	"block": func(q Resource1[string, string], other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			if err := ref.BlockOpen(ctx, w, "0000000a.9", q, other); err != nil {
				return err
			}
			for _, c := range strings.Split(q.Get(ref.Consumed(ctx), other), "") {
				if _, err := io.WriteString(w, "<i>"+c+"</i>"); err != nil {
					return err
				}
			}
			return ref.BlockClose(ctx, w)
		})
	},
}

// cutDigest returns the frame digest of the page of visitor ("" for none)
// whose layout shows q for other in form while q's data is value.
func cutDigest(t *testing.T, visitor, value string, form func(Resource1[string, string], string) templ.Component, q Resource1[string, string], other string) string {
	t.Helper()
	old := cutValue
	cutValue = value
	defer func() { cutValue = old }()
	return frameOf(liveStatePage(t, visitor, form(q, other), regionPage(0, "")))
}

// A layout's live resource counts by its arguments, not its value, on a
// page that names its visitor: two renders whose data differs share the
// frame, so a region swap keeps the layout and the browser asks again by
// the generation; other arguments, a resource that is not live, or a page
// of no named visitor make the frame differ.
func TestFrameDigestLeavesLiveResourceOut(t *testing.T) {
	for name, form := range cutForms {
		base := cutDigest(t, "v1", "3", form, liveResCut, "x")
		if base == "" {
			t.Fatalf("%s: no frame", name)
		}
		if moved := cutDigest(t, "v1", "7", form, liveResCut, "x"); moved != base {
			t.Errorf("%s: the live value makes the frame differ", name)
		}
		if other := cutDigest(t, "v1", "3", form, liveResCut, "y"); other == base {
			t.Errorf("%s: other arguments leave the frame as it is", name)
		}
		if a, b := cutDigest(t, "v1", "3", form, plainResCut, "x"), cutDigest(t, "v1", "7", form, plainResCut, "x"); a == b {
			t.Errorf("%s: a resource that is not live leaves the frame as it is", name)
		}
		if a, b := cutDigest(t, "", "3", form, liveResCut, "x"), cutDigest(t, "", "7", form, liveResCut, "x"); a == "" || a == b {
			t.Errorf("%s: a page of no named visitor: frames %q %q", name, a, b)
		}
	}
	// A read the browser does not follow counts with its value.
	static := func(q Resource1[string, string], other string) templ.Component {
		return part(func(ctx context.Context, w io.Writer) error {
			_, err := io.WriteString(w, "<p>"+q.Get(ctx, other)+"</p>")
			return err
		})
	}
	if a, b := cutDigest(t, "v1", "3", static, liveResCut, "x"), cutDigest(t, "v1", "7", static, liveResCut, "x"); a == b {
		t.Error("a static read leaves the frame as it is")
	}
}
