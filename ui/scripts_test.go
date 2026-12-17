package ui

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// TestScriptsAttributes writes the script element in production and in
// development, inside a render: the render's token, then the program's
// build, then in development the process's identity. It switches
// render.Dev, so it must not run in parallel.
func TestScriptsAttributes(t *testing.T) {
	for _, dev := range []bool{false, true} {
		t.Cleanup(render.SwitchDev(dev))
		ctx := NewContext(context.Background())
		var buf bytes.Buffer
		if err := Scripts().Render(ctx, &buf); err != nil {
			t.Fatal(err)
		}
		want := preloadLinks("") + generatedLinks("exprs.js", "pages.js", "") + recoverElement("") + runtimeScriptStart() + ` data-templstack-token="` + render.From(ctx).Token() +
			`" data-templstack-build="` + currentBuild() + `"`
		if dev {
			want += ` data-templstack-dev="` + buildID + `"`
		}
		want += `></script>`
		if got := buf.String(); got != want {
			t.Errorf("development %v:\ngot  %s\nwant %s", dev, got, want)
		}
	}
}

// TestScriptsNonce: with templ's nonce in the context, the element carries
// it, escaped; without one it is as before. The head digest leaves its
// value out, so pages rendered with different nonces still compare equal.
func TestScriptsNonce(t *testing.T) {
	ctx := templ.WithNonce(NewContext(context.Background()), `a"b<c`)
	var buf bytes.Buffer
	if err := Scripts().Render(ctx, &buf); err != nil {
		t.Fatal(err)
	}
	want := preloadLinks(` nonce="a&#34;b&lt;c"`) + generatedLinks("exprs.js", "pages.js", ` nonce="a&#34;b&lt;c"`) + recoverElement(` nonce="a&#34;b&lt;c"`) + runtimeScriptStart() + ` nonce="a&#34;b&lt;c" data-templstack-token="` + render.From(ctx).Token() +
		`" data-templstack-build="` + currentBuild() + `"></script>`
	if got := buf.String(); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}

	serve := func(nonce string) string {
		rec := httptest.NewRecorder()
		Page(func(*http.Request) templ.Component {
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				ctx = templ.WithNonce(ctx, nonce)
				return layoutPage("t", "b").Render(ctx, w)
			})
		}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		body := rec.Body.String()
		if !strings.Contains(body, ` nonce="`+nonce+`"`) {
			t.Errorf("no nonce %q in %q", nonce, body)
		}
		return headAttr.FindStringSubmatch(body)[1]
	}
	if serve("n1") != serve("n2") {
		t.Error("pages with different nonces give different digests")
	}
}

// preloadLink is one link Scripts writes: its href and the rest of its
// attributes.
var preloadLink = regexp.MustCompile(`<link rel="modulepreload" href="([^"]*)"([^>]*)>`)

// Scenarios "Links of a page", "Modules not preloaded" and "Nonce", in
// both modes: the links precede the script element, in the runtime
// directory, one per module of the start-up graph the test walks itself,
// then exprs.js and pages.js (plain outside a page's render), each with the
// element's nonce and without crossorigin.
func TestScriptsPreloadLinks(t *testing.T) {
	want := append(bfs(staticAssets()), "exprs.js", "pages.js")
	for _, dev := range []bool{false, true} {
		t.Cleanup(render.SwitchDev(dev))
		var buf bytes.Buffer
		if err := Scripts().Render(templ.WithNonce(NewContext(context.Background()), "N1"), &buf); err != nil {
			t.Fatal(err)
		}
		out := buf.String()
		script := strings.Index(out, runtimeScriptStart())
		if script < 0 || !strings.HasPrefix(out[script:], runtimeScriptStart()+` nonce="N1"`) {
			t.Fatalf("development %v: no script element after the links in %s", dev, out)
		}
		var got []string
		for _, m := range preloadLink.FindAllStringSubmatchIndex(out, -1) {
			href, rest := out[m[2]:m[3]], out[m[4]:m[5]]
			name, ok := strings.CutPrefix(href, AssetsPath+runtimeDir()+"/")
			if !ok || m[1] > script || rest != ` nonce="N1"` {
				t.Errorf("development %v: link %s", dev, out[m[0]:m[1]])
			}
			got = append(got, name)
		}
		if !slices.Equal(got, want) {
			t.Errorf("development %v: links of\n%v\nwant\n%v", dev, got, want)
		}
		for _, name := range []string{"runtime.js", "dev.js", "debug.js", "workerRegister.js", "workerCache.js", "workerRemove.js"} {
			if slices.Contains(got, name) {
				t.Errorf("development %v: a link names %s", dev, name)
			}
		}
		for _, name := range []string{"dom.js", "exprs.js", "pages.js", "navigate.js"} {
			if !slices.Contains(got, name) {
				t.Errorf("development %v: no link names %s", dev, name)
			}
		}
		if strings.Contains(out, "crossorigin") {
			t.Errorf("development %v: crossorigin in %s", dev, out)
		}
	}
}
