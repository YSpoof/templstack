package ui_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

type wrapperKey struct{}

// A wrapper around ui.Page hands on a request with a value: the page's
// components read it from ctx and from ui.Request(ctx).
func TestRenderSeesTheHandedOnRequest(t *testing.T) {
	var fromCtx, fromRequest any
	page := ui.Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			fromCtx, fromRequest = ctx.Value(wrapperKey{}), ui.Request(ctx).Context().Value(wrapperKey{})
			return nil
		})
	})
	auth := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), wrapperKey{}, "u")))
	})
	auth.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if fromCtx != "u" || fromRequest != "u" {
		t.Errorf("ctx %v, ui.Request(ctx) %v; want u", fromCtx, fromRequest)
	}
}
