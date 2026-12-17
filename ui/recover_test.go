package ui

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// recoverElement is the element of recover.js with nonce, the attribute
// or "".
func recoverElement(nonce string) string {
	return `<script src="` + AssetsPath + runtimeDir() + `/recover.js" defer` + nonce + `></script>`
}

// TestScriptsRecover (runtime-load-recovery): Scripts writes the element of
// recover.js right before the runtime's, in the runtime directory, deferred,
// with the render's nonce; the file is served there immutable, as a
// script.
func TestScriptsRecover(t *testing.T) {
	for _, nonce := range []string{"", "N1"} {
		ctx := NewContext(context.Background())
		attr := ""
		if nonce != "" {
			ctx, attr = templ.WithNonce(ctx, nonce), ` nonce="`+nonce+`"`
		}
		var buf bytes.Buffer
		if err := Scripts().Render(ctx, &buf); err != nil {
			t.Fatal(err)
		}
		if out := buf.String(); !strings.Contains(out, recoverElement(attr)+runtimeScriptStart()) {
			t.Errorf("nonce %q: no recover.js element right before the runtime's in %s", nonce, out)
		}
	}
	rec := httptest.NewRecorder()
	Assets().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, AssetsPath+runtimeDir()+"/recover.js", nil))
	h := rec.Header()
	if rec.Code != http.StatusOK || h.Get("Cache-Control") != "public, max-age=31536000, immutable" || !strings.HasPrefix(h.Get("Content-Type"), "text/javascript") {
		t.Errorf("recover.js: %d, %v", rec.Code, h)
	}
}

// TestRecoverOnlyForGet: the answer to a GET or HEAD carries the element;
// a page rendered for a POST (a form's submission), whose reload would send
// it again, and the answer to a navigation in place do not. The head digest
// is the same for all.
func TestRecoverOnlyForGet(t *testing.T) {
	page := Page(func(*http.Request) templ.Component { return layoutPage("t", "b") })
	serve := func(method string, header map[string]string) (body, digest string) {
		t.Helper()
		r := httptest.NewRequest(method, "/", nil)
		for k, v := range header {
			r.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		page.ServeHTTP(rec, r)
		m := headAttr.FindStringSubmatch(rec.Body.String())
		if m == nil {
			t.Fatalf("%s %v: no digest in %d %q", method, header, rec.Code, rec.Body)
		}
		return rec.Body.String(), m[1]
	}
	get, digest := serve(http.MethodGet, nil)
	if !strings.Contains(get, recoverElement("")) {
		t.Errorf("GET: no recover.js element in %s", get)
	}
	for name, header := range map[string]map[string]string{
		"POST":       nil,
		"navigation": {navigateHeader: "1"},
	} {
		method := http.MethodGet
		if name == "POST" {
			method = http.MethodPost
		}
		body, got := serve(method, header)
		if strings.Contains(body, "recover.js") {
			t.Errorf("%s: the answer names recover.js: %s", name, body)
		}
		if got != digest {
			t.Errorf("%s: head digest %s, want the GET answer's %s", name, got, digest)
		}
	}
}

// TestHeadDigestLeavesRecoverOut: two heads that differ only by the
// element of recover.js, with or without a nonce, have the same digest;
// another script in its place counts.
func TestHeadDigestLeavesRecoverOut(t *testing.T) {
	digest := func(head string) string {
		t.Helper()
		got, found := headDigest([]byte(doc(base + head)))
		if !found {
			t.Fatalf("no head in %q", head)
		}
		return got
	}
	without := digest("")
	for _, head := range []string{recoverElement(""), recoverElement(` nonce="n"`)} {
		if got := digest(head); got != without {
			t.Errorf("%s: digest %s, want %s", head, got, without)
		}
	}
	if digest(`<script src="`+AssetsPath+runtimeDir()+`/other.js" defer></script>`) == without {
		t.Error("another script of the runtime directory leaves the digest unchanged")
	}
}
