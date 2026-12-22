package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// fetchPage serves page for a GET of "/" with the headers and returns the
// recorded answer.
func fetchPage(h http.Handler, headers ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	for i := 0; i+1 < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

// noncePage is the test page with a nonce in its render's context.
func noncePage(*http.Request) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return layoutPage("t", "b").Render(templ.WithNonce(ctx, "N1"), w)
	})
}

// A navigation in place leaves out the module preload links, which the
// runtime already loaded; the rest of the page, the head digest included,
// is the document's. A document request and a request that names no
// navigation keep the links.
func TestNavigationAnswerLeavesOutPreloadLinks(t *testing.T) {
	h := Page(noncePage)
	doc := fetchPage(h)
	if !strings.Contains(doc.Body.String(), `rel="modulepreload"`) {
		t.Fatal("a document answer has no preload links")
	}
	for _, headers := range [][]string{
		{navigateHeader, "1"},
		{navigateHeader, "1", prefetchHeader, "1"},
	} {
		nav := fetchPage(h, headers...)
		if nav.Code != http.StatusOK || strings.Contains(nav.Body.String(), "modulepreload") {
			t.Errorf("%v: %d, links in %s", headers, nav.Code, nav.Body)
		}
		if a, b := headAttr.FindStringSubmatch(nav.Body.String()), headAttr.FindStringSubmatch(doc.Body.String()); a == nil || b == nil || a[1] != b[1] {
			t.Errorf("%v: head digest %v, document's %v", headers, a, b)
		}
		if !strings.Contains(nav.Body.String(), runtimeScriptStart()+` nonce="N1"`) {
			t.Errorf("%v: no script element with the nonce in %s", headers, nav.Body)
		}
	}
	if other := fetchPage(h, navigateHeader, "0"); !strings.Contains(other.Body.String(), "modulepreload") {
		t.Error("a request with X-Templstack-Navigate: 0 got the short form")
	}
}

// Both bodies exist, so a page answer, an error page included, varies by
// the navigate header, once, next to a Vary the application set; a failure
// varies by Accept too, which chooses the error page or the plain answer.
func TestPageAnswersVaryByNavigate(t *testing.T) {
	vary := func(rec *httptest.ResponseRecorder) []string { return rec.Header().Values("Vary") }
	errorPage := statusPages(showStatus("err"))
	for _, test := range []struct {
		what   string
		h      http.Handler
		status int
		vary   []string
	}{
		{"page", servePage(pageFn(layoutPage("t", "b")), nil), http.StatusOK, []string{navigateHeader}},
		{"error page", servePage(pageFn(NotFound(nil)), errorPage), http.StatusNotFound, []string{navigateHeader}},
		{"fail", servePage(pageFn(Fail(403)), errorPage), http.StatusForbidden, []string{"Accept", navigateHeader}},
	} {
		for _, headers := range [][]string{nil, {navigateHeader, "1"}} {
			rec := fetchPage(test.h, headers...)
			if rec.Code != test.status || !slices.Equal(vary(rec), test.vary) {
				t.Errorf("%s %v: %d, Vary %q", test.what, headers, rec.Code, vary(rec))
			}
		}
	}
	around := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Cookie")
		Page(pageFn(layoutPage("t", "b"))).ServeHTTP(w, r)
	})
	if got := vary(fetchPage(around)); !slices.Equal(got, []string{"Cookie", navigateHeader}) {
		t.Errorf("with an application's Vary: %q", got)
	}
}

// Only the framework's own preload links go: one the application wrote in
// its head stays in a navigation answer.
func TestNavigationAnswerKeepsApplicationLinks(t *testing.T) {
	page := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, `<!DOCTYPE html><html><head><link rel="modulepreload" href="/app.js">`); err != nil {
			return err
		}
		if err := Scripts().Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "</head><body>b</body></html>")
		return err
	})
	body := fetchPage(Page(pageFn(page)), navigateHeader, "1").Body.String()
	if !strings.Contains(body, `<link rel="modulepreload" href="/app.js">`) || strings.Contains(body, AssetsPath+runtimeDir()+"/exprs") {
		t.Errorf("navigation answer: %s", body)
	}
}

// HEAD with the navigate header varies too, and the redirect a page answers
// to a navigation names the header once.
func TestVaryByNavigateOfHeadAndRedirect(t *testing.T) {
	r := httptest.NewRequest(http.MethodHead, "/", nil)
	r.Header.Set(navigateHeader, "1")
	rec := httptest.NewRecorder()
	Page(pageFn(layoutPage("t", "b"))).ServeHTTP(rec, r)
	if got := rec.Header().Values("Vary"); rec.Code != http.StatusOK || !slices.Equal(got, []string{navigateHeader}) {
		t.Errorf("HEAD: %d, Vary %q", rec.Code, got)
	}
	rec = fetchPage(Page(pageFn(Redirect("/login"))), navigateHeader, "1")
	if got := rec.Header().Values("Vary"); rec.Code != http.StatusNoContent || !slices.Equal(got, []string{navigateHeader}) {
		t.Errorf("redirect: %d, Vary %q", rec.Code, got)
	}
}
