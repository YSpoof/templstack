package ui_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

var headDigestAttr = regexp.MustCompile(`data-templstack-head="([0-9a-f]{24})"`)

// reactiveHead is a page whose head has a reactive attribute on a meta and
// on a stylesheet link, as generated code writes them: marker attributes
// that carry the render's token. With broken, its head cannot be scanned.
func reactiveHead(broken bool) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		color := rx.State(ctx, "red")
		write := func(s string) {
			_, _ = io.WriteString(w, s)
		}
		write(`<!DOCTYPE html><html><head><meta name="theme-color"`)
		if err := templruntime.RenderAttributes(ctx, w, w, "meta", ref.AttrRef(ctx, "content", "0000000a.0", color.Get(), color)); err != nil {
			return err
		}
		write(`><link rel="stylesheet"`)
		if err := templruntime.RenderAttributes(ctx, w, w, "link", ref.AttrRef(ctx, "href", "0000000a.1", "/"+color.Get()+".css", color)); err != nil {
			return err
		}
		write(">")
		if err := ui.Scripts().Render(ctx, w); err != nil {
			return err
		}
		if broken {
			write("<!-- never closed")
		}
		write("</head><body></body></html>")
		return nil
	})
}

// TestHeadDigestWithoutToken: the render's token is left out of the whole
// digest form, so two renders of a page with reactive head attributes, or
// with a head that cannot be scanned, give one digest.
func TestHeadDigestWithoutToken(t *testing.T) {
	for _, broken := range []bool{false, true} {
		digest := func() string {
			rec := httptest.NewRecorder()
			ui.Page(func(*http.Request) templ.Component { return reactiveHead(broken) }).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
			m := headDigestAttr.FindStringSubmatch(rec.Body.String())
			if m == nil {
				t.Fatalf("broken %v: no digest in %q", broken, rec.Body.String())
			}
			return m[1]
		}
		if a, b := digest(), digest(); a != b {
			t.Errorf("broken %v: two renders give %s and %s", broken, a, b)
		}
	}
}
