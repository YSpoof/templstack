package ui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// setStyles makes css the program's stylesheet for one test; "" means none.
func setStyles(t *testing.T, css string) {
	t.Helper()
	t.Cleanup(ResetStyles(t))
	if css != "" {
		registerStyles(css)
	}
}

const testCSS = "/* built */p{color:red}"

// fingerprint is the name of testCSS below AssetsPath.
func fingerprint() string {
	sum := sha256.Sum256([]byte(testCSS))
	return "styles-" + hex.EncodeToString(sum[:12]) + ".css"
}

func stylesHTML(t *testing.T) (string, error) {
	t.Helper()
	var b strings.Builder
	err := Styles().Render(context.Background(), &b)
	return b.String(), err
}

func TestStylesLink(t *testing.T) {
	setDev(t, false)
	setStyles(t, testCSS)
	got, err := stylesHTML(t)
	if want := `<link rel="stylesheet" href="/_templstack/` + fingerprint() + `">`; err != nil || got != want {
		t.Errorf("Styles = %q, %v; want %q", got, err, want)
	}
	setDev(t, true)
	got, err = stylesHTML(t)
	if want := `<link rel="stylesheet" href="/_templstack/styles.css">`; err != nil || got != want {
		t.Errorf("development: Styles = %q, %v; want %q", got, err, want)
	}
	// A rebuilt stylesheet keeps the development link.
	setStyles(t, testCSS+"a{}")
	if again, _ := stylesHTML(t); again != got {
		t.Errorf("development after a rebuild: %q, want %q", again, got)
	}
}

func TestStylesMissing(t *testing.T) {
	setStyles(t, "")
	got, err := stylesHTML(t)
	want := "ui.Styles: no stylesheet in this program; add styles/app.css beside app.templ and run templstack generate"
	if err == nil || err.Error() != want || got != "" {
		t.Errorf("Styles = %q, %v; want the error %q", got, err, want)
	}
}

func TestRegisterStylesTwice(t *testing.T) {
	setStyles(t, testCSS)
	registerStyles(testCSS) // the same content again is fine
	defer func() {
		if r := recover(); r == nil || !strings.Contains(r.(string), "a second, different stylesheet") {
			t.Errorf("recovered %v, want the panic", r)
		}
	}()
	registerStyles(testCSS + "a{}")
}

func serveAsset(method, path string, header http.Header) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, nil)
	for k, v := range header {
		req.Header[k] = v
	}
	Assets().ServeHTTP(rec, req)
	return rec
}

func TestStylesServed(t *testing.T) {
	setStyles(t, testCSS)
	immutable, revalidate := "public, max-age=31536000, immutable", "no-cache"
	for _, c := range []struct{ path, cache string }{
		{"/_templstack/" + fingerprint(), immutable},
		{"/_templstack/styles.css", revalidate},
	} {
		rec := serveAsset(http.MethodGet, c.path, nil)
		h := rec.Header()
		if rec.Code != 200 || rec.Body.String() != testCSS {
			t.Errorf("%s: %d %q", c.path, rec.Code, rec.Body.String())
		}
		if h.Get("Content-Type") != "text/css; charset=utf-8" || h.Get("Cache-Control") != c.cache || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("ETag") == "" {
			t.Errorf("%s: headers %v", c.path, h)
		}
		// Revalidation with the ETag: 304.
		again := serveAsset(http.MethodGet, c.path, http.Header{"If-None-Match": {h.Get("ETag")}})
		if again.Code != http.StatusNotModified || again.Body.Len() != 0 {
			t.Errorf("%s with its ETag: %d %q", c.path, again.Code, again.Body.String())
		}
		head := serveAsset(http.MethodHead, c.path, nil)
		if head.Code != 200 || head.Body.Len() != 0 || head.Header().Get("Content-Type") != "text/css; charset=utf-8" {
			t.Errorf("%s HEAD: %d %q", c.path, head.Code, head.Body.String())
		}
		post := serveAsset(http.MethodPost, c.path, nil)
		if post.Code != http.StatusMethodNotAllowed || post.Header().Get("Allow") != "GET, HEAD" {
			t.Errorf("%s POST: %d %v", c.path, post.Code, post.Header())
		}
	}
	for _, path := range []string{"/_templstack/styles-000000000000000000000000.css", "/_templstack/styles-.css", "/_templstack/styles-" + fingerprint()} {
		// Scenario "Old stylesheet": the 404 is not cached.
		if rec := serveAsset(http.MethodGet, path, nil); rec.Code != 404 || rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d, Cache-Control %q; want 404, no-store", path, rec.Code, rec.Header().Get("Cache-Control"))
		}
	}
	setStyles(t, "")
	for _, path := range []string{"/_templstack/styles.css", "/_templstack/" + fingerprint()} {
		if rec := serveAsset(http.MethodGet, path, nil); rec.Code != 404 {
			t.Errorf("no stylesheet: %s: %d, want 404", path, rec.Code)
		}
	}
}

// The JavaScript files keep their headers beside the stylesheet.
func TestStylesLeaveScripts(t *testing.T) {
	setStyles(t, testCSS)
	rec := serveAsset(http.MethodGet, "/_templstack/runtime.js", nil)
	h := rec.Header()
	if rec.Code != 200 || h.Get("Content-Type") != "text/javascript; charset=utf-8" || h.Get("Cache-Control") != "no-cache" || h.Get("X-Content-Type-Options") != "" {
		t.Errorf("runtime.js: %d %v", rec.Code, h)
	}
}

// styledPage is layoutPage with the stylesheet link, or without it.
func styledPage(title, body string, styled bool) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "<!DOCTYPE html><html><head><title>"+title+"</title>"); err != nil {
			return err
		}
		if styled {
			if err := Styles().Render(ctx, w); err != nil {
				return err
			}
		}
		if err := Scripts().Render(ctx, w); err != nil {
			return err
		}
		_, err := io.WriteString(w, "</head><body>"+body+"</body></html>")
		return err
	})
}

// Two pages with the stylesheet link share the head digest, so one is shown
// in place of the other; a page without it differs. head.go is unchanged:
// the link counts like any stylesheet.
func TestStylesHeadDigest(t *testing.T) {
	setStyles(t, testCSS)
	for _, dev := range []bool{false, true} {
		setDev(t, dev)
		digest := func(c templ.Component) string {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Host = "localhost"
			Page(func(*http.Request) templ.Component { return c }).ServeHTTP(rec, req)
			m := headAttr.FindStringSubmatch(rec.Body.String())
			if m == nil {
				t.Fatalf("no digest in %d %q", rec.Code, rec.Body.String())
			}
			return m[1]
		}
		one, two, plain := digest(styledPage("A", "one", true)), digest(styledPage("B", "two", true)), digest(styledPage("A", "one", false))
		if one != two || one == plain {
			t.Errorf("development %v: digests %s %s, without the link %s; want the first two equal and the third different", dev, one, two, plain)
		}
	}
}
