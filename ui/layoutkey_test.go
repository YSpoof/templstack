package ui_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui/gen"
)

// A layout and the page under it are one render: a key of URL state or of
// a snapshot that both declare panics on the page's declaration, so every
// request of the page answers its error page with status 500 and logs the
// panic. The error page renders inside its layouts instead of the page, in
// a render of its own: the layout's declaration there is its first. The
// generator refuses such a tree when both declarations run exactly once
// (internal/templgen keytree.go); a conditional one is left to this.
func TestLayoutAndPageDeclareOneKey(t *testing.T) {
	layout := func(declare func(context.Context)) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			declare(ctx)
			io.WriteString(w, "<nav>layout</nav>")
			return templ.GetChildren(ctx).Render(ctx, w)
		})
	}
	page := func(declare func(context.Context)) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			declare(ctx)
			_, err := io.WriteString(w, "<p>page</p>")
			return err
		})
	}
	errorPage := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, "<p>error page</p>")
		return err
	})
	query := func(ctx context.Context) { rx.Query(ctx, "page", 1) }
	for _, c := range []struct {
		name          string
		inLayout, own func(context.Context)
		logged        string
	}{
		{"same type", query, query, `Query: key \"page\" declared twice in this page`},
		{"other type", query, func(ctx context.Context) { rx.Query(ctx, "page", "") }, `Query: key \"page\" declared twice in this page`},
		{"flag", query, func(ctx context.Context) { rx.QueryFlag(ctx, "page") }, `QueryFlag: key \"page\" declared twice in this page`},
		{"snapshot", func(ctx context.Context) { rx.Snapshot(ctx, "draft", 1) }, func(ctx context.Context) { rx.Snapshot(ctx, "draft", 1) }, `Snapshot: key \"draft\" declared twice in this page`},
	} {
		t.Run(c.name, func(t *testing.T) {
			logs := captureLog(t)
			handler := gen.Route(func(*http.Request) templ.Component {
				return gen.Wrap(layout(c.inLayout), gen.PageRegion(page(c.own)))
			}, func(*http.Request, int) []func() templ.Component {
				return []func() templ.Component{func() templ.Component { return gen.Wrap(layout(c.inLayout), errorPage) }}
			})
			rec := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header.Set("Accept", "text/html") // a browser's: the error page
			handler.ServeHTTP(rec, r)
			body := rec.Body.String()
			if rec.Code != http.StatusInternalServerError || !strings.Contains(body, "<nav>layout</nav><p>error page</p>") || strings.Contains(body, "<p>page</p>") {
				t.Errorf("status %d, body %s", rec.Code, body)
			}
			if !strings.Contains(logs.String(), c.logged) {
				t.Errorf("log %s, want %s", logs, c.logged)
			}
		})
	}
	// URL state and a snapshot of one key are fine.
	logs := captureLog(t)
	handler := gen.Route(func(*http.Request) templ.Component {
		return gen.Wrap(layout(query), gen.PageRegion(page(func(ctx context.Context) { rx.Snapshot(ctx, "page", 1) })))
	}, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<p>page</p>") {
		t.Errorf("kinds apart: status %d, body %s, log %s", rec.Code, rec.Body, logs)
	}
}
