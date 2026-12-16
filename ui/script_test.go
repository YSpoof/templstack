package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// TestScript: the element, with the render's nonce when there is one, the
// src escaped as an attribute.
func TestScript(t *testing.T) {
	render := func(ctx context.Context, src string) (string, error) {
		var b strings.Builder
		err := Script(src).Render(ctx, &b)
		return b.String(), err
	}
	for name, tc := range map[string]struct {
		ctx       context.Context
		src, want string
	}{
		"without a nonce": {context.Background(), "/static/0123/app.js",
			`<script type="module" src="/static/0123/app.js"></script>`},
		"with a nonce": {templ.WithNonce(context.Background(), "N1"), "/static/0123/app.js",
			`<script type="module" src="/static/0123/app.js" nonce="N1"></script>`},
		"the nonce escaped": {templ.WithNonce(context.Background(), `a"b`), "/app.js",
			`<script type="module" src="/app.js" nonce="a&#34;b"></script>`},
		"the src escaped": {context.Background(), `/app.js?a=1&b="2"`,
			`<script type="module" src="/app.js?a=1&amp;b=&#34;2&#34;"></script>`},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := render(tc.ctx, tc.src)
			if err != nil || got != tc.want {
				t.Errorf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
	// Only a path of the site: no scheme, no other host.
	for _, src := range []string{"", "javascript:alert(1)", " JaVa\tScript:alert(1)", "//evil.example/a.js", `/\evil.example/a.js`, "/\t/evil.example/a.js", "/a b.js", "https://cdn.example/a.js", "app.js", "data:text/javascript,1"} {
		got, err := render(context.Background(), src)
		if err == nil || got != "" {
			t.Errorf("Script(%q) wrote %q, %v; want an error and nothing written", src, got, err)
		}
	}
}

// TestScriptHeadDigest: the script the helper writes counts toward the
// head digest by its address; its nonce does not.
func TestScriptHeadDigest(t *testing.T) {
	digest := func(nonce, src string) string {
		rec := httptest.NewRecorder()
		Page(func(*http.Request) templ.Component {
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				ctx = templ.WithNonce(ctx, nonce)
				if _, err := io.WriteString(w, "<!DOCTYPE html><html><head>"); err != nil {
					return err
				}
				if err := Script(src).Render(ctx, w); err != nil {
					return err
				}
				if err := Scripts().Render(ctx, w); err != nil {
					return err
				}
				_, err := io.WriteString(w, "</head><body></body></html>")
				return err
			})
		}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		m := headAttr.FindStringSubmatch(rec.Body.String())
		if m == nil {
			t.Fatalf("no head digest in %s", rec.Body.String())
		}
		return m[1]
	}
	if digest("n1", "/a.js") != digest("n2", "/a.js") {
		t.Error("two renders with different nonces give different head digests")
	}
	if digest("n1", "/a.js") == digest("n1", "/b.js") {
		t.Error("another script gives the same head digest")
	}
}
