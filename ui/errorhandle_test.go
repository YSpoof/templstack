package ui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui/internal/link"
)

// errHandleQ is the URL state a layout and the error page under it share.
var errHandleQ = rx.NewQueryState("q", "")

// An error page under a layout that uses a handle, and that uses the same
// handle itself, renders: the path that names no page answers a request for
// HTML with it, and both show the request's value of the handle's key.
func TestErrorPageSharesAHandleWithItsLayout(t *testing.T) {
	shows := func(id string) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, err := fmt.Fprintf(w, `<p id=%q>%s</p>`, id, errHandleQ.Use(ctx).Get())
			return err
		})
	}
	layout := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := shows("layout").Render(ctx, w); err != nil {
			return err
		}
		return templ.GetChildren(ctx).Render(templ.ClearChildren(ctx), w)
	})
	pages := link.ErrorPages(func(*http.Request, int) []func() templ.Component {
		return []func() templ.Component{func() templ.Component {
			return Wrap(errRootLayout, Wrap(layout, shows("page")))
		}}
	})
	mux := http.NewServeMux()
	mux.Handle("/", routeNotFound(pages))
	h := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
	status, body, header := acceptSend(h, http.MethodGet, "/nothing?q=zig", []string{"text/html"})
	if status != http.StatusNotFound || header.Get("Content-Type") != "text/html; charset=utf-8" || !strings.Contains(body, `<p id="layout">zig</p><p id="page">zig</p>`) {
		t.Errorf("%d %q %v", status, body, header)
	}
}
