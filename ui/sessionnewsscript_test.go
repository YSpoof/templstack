package ui

import (
	"context"
	"github.com/yspoof/templstack/internal/render"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// newsElement is the element of sessionNewsScript.js with nonce, the
// attribute or "".
func newsElement(nonce string) string {
	return `<script type="module" src="` + AssetsPath + runtimeDir() + `/sessionNewsScript.js"` + nonce + `></script>`
}

// TestSessionNewsScript: the element, in the runtime directory, with the
// nonce of the context, also in a plain handler outside ui.Handler, whose
// context holds nothing of the framework.
func TestSessionNewsScript(t *testing.T) {
	for name, tc := range map[string]struct {
		ctx  context.Context
		want string
	}{
		"without a nonce":   {context.Background(), newsElement("")},
		"with a nonce":      {templ.WithNonce(context.Background(), "N1"), newsElement(` nonce="N1"`)},
		"the nonce escaped": {templ.WithNonce(context.Background(), `a"b`), newsElement(` nonce="a&#34;b"`)},
		// A shard's answer holds no document: its scripts never run.
		"in a shard's render": {render.With(context.Background(), &render.Context{ShardRender: true}), ""},
	} {
		var b strings.Builder
		if err := SessionNewsScript().Render(tc.ctx, &b); err != nil || b.String() != tc.want {
			t.Errorf("%s: %q, %v; want %q", name, b.String(), err, tc.want)
		}
	}
}

// TestSessionNewsScriptServed: the address the element names, and the module
// it imports beside it, answer a script cached for good.
func TestSessionNewsScriptServed(t *testing.T) {
	for _, name := range []string{"sessionNewsScript.js", "sessionMark.js"} {
		rec := httptest.NewRecorder()
		Assets().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, AssetsPath+runtimeDir()+"/"+name, nil))
		h := rec.Header()
		if rec.Code != http.StatusOK || h.Get("Cache-Control") != "public, max-age=31536000, immutable" || !strings.HasPrefix(h.Get("Content-Type"), "text/javascript") {
			t.Errorf("%s: %d, %v", name, rec.Code, h)
		}
	}
}

// TestSessionNewsScriptBesideRuntime: a page that loads the runtime gets no
// element, under a layout that calls Scripts and in the framework's document;
// a csr=false page, whose Scripts writes nothing, gets it in both.
func TestSessionNewsScriptBesideRuntime(t *testing.T) {
	page := PageRegion(SessionNewsScript())
	handlers := map[string]http.Handler{
		"a layout":             Page(func(*http.Request) templ.Component { return Wrap(layoutOf(shownFrame), page) }),
		"the default document": Page(func(*http.Request) templ.Component { return Document(page) }),
	}
	check := func(want int) {
		t.Helper()
		for name, h := range handlers {
			rec := getPage(h, "/x", nil)
			if got := strings.Count(rec.Body.String(), newsElement("")); rec.Code != http.StatusOK || got != want {
				t.Errorf("%s: %d, %d elements, want %d:\n%s", name, rec.Code, got, want, rec.Body)
			}
		}
	}
	check(0)
	withRouteMode(t, link.CSROff)
	check(1)
}
