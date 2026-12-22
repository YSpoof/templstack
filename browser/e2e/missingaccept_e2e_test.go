//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
	"html"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed missingAcceptE2e.js
var missingAcceptDriver string

// missingAcceptLayout is the root layout: the head with the runtime, a bar
// with the links the driver clicks, the page, and the driver.
var missingAcceptLayout = templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
	if _, err := io.WriteString(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Missing</title><script src="/e2e/recorder.js"></script>`); err != nil {
		return err
	}
	if err := ui.Scripts().Render(ctx, w); err != nil {
		return err
	}
	if _, err := io.WriteString(w, `</head><body><nav id="layout"><a id="toMissing" href="/absent/path">Missing</a> <a id="toHome" href="/">Home</a></nav><main>`); err != nil {
		return err
	}
	if err := templ.GetChildren(ctx).Render(ctx, w); err != nil {
		return err
	}
	_, err := io.WriteString(w, `</main><script type="module" src="/e2e/missingAccept.js"></script></body></html>`)
	return err
})

// missingAcceptHome is the home page.
func missingAcceptHome(*http.Request) templ.Component {
	return ui.Wrap(missingAcceptLayout, ui.PageRegion(rawHTML(func(context.Context) string {
		return `<h1 id="heading">Home</h1>`
	})))
}

// missingAcceptErrorPages is the root's error page, as the generated route
// handler lists it: for the path that names nothing, inside the layout.
func missingAcceptErrorPages(*http.Request, int) []func() templ.Component {
	return []func() templ.Component{func() templ.Component {
		return ui.Wrap(missingAcceptLayout, ui.PageRegion(rawHTML(func(ctx context.Context) string {
			return `<h1 id="heading">Not found</h1><p id="where">Nothing lives at ` + html.EscapeString(ui.Request(ctx).URL.Path) + `.</p>`
		})))
	}}
}

// missingAcceptSeen is a request the server answered, with what it saw
// and sent.
type missingAcceptSeen struct {
	method, path, accept, navigate, mode, dest string
	status                                     int
	vary, cache                                string
}

// missingAcceptLog records the requests for pages, not for the runtime's
// files or the test's own.
type missingAcceptLog struct {
	sync.Mutex
	seen []missingAcceptSeen
}

// missingAcceptWriter keeps the status and the headers of the answer.
type missingAcceptWriter struct {
	http.ResponseWriter
	status int
	header http.Header
}

func (w *missingAcceptWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.header = w.Header().Clone()
	w.ResponseWriter.WriteHeader(status)
}

func (w *missingAcceptWriter) Write(b []byte) (int, error) {
	w.WriteHeader(http.StatusOK)
	return w.ResponseWriter.Write(b)
}

func (w *missingAcceptWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (l *missingAcceptLog) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, ui.AssetsPath) || strings.HasPrefix(r.URL.Path, "/e2e/") {
			next.ServeHTTP(w, r)
			return
		}
		rec := &missingAcceptWriter{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		rec.WriteHeader(http.StatusOK)
		l.Lock()
		defer l.Unlock()
		l.seen = append(l.seen, missingAcceptSeen{
			method: r.Method, path: r.URL.Path, accept: r.Header.Get("Accept"), navigate: r.Header.Get("X-Templstack-Navigate"),
			mode: r.Header.Get("Sec-Fetch-Mode"), dest: r.Header.Get("Sec-Fetch-Dest"),
			status: rec.status, vary: strings.Join(rec.header.Values("Vary"), ","), cache: rec.header.Get("Cache-Control"),
		})
	})
}

// of returns the requests for path, in order.
func (l *missingAcceptLog) of(path string) []missingAcceptSeen {
	l.Lock()
	defer l.Unlock()
	var got []missingAcceptSeen
	for _, s := range l.seen {
		if s.path == path {
			got = append(got, s)
		}
	}
	return got
}

// missingAcceptMux serves the home page and the error page of every other
// path. The page list the browser follows in place (gen.RegisterPages, whose
// pages.js the page announces) holds / and every path under /absent/, which
// names no page: a route tree's list holds a path that a rest or parameter
// pattern covers, and the error page answers the one that no page serves.
func missingAcceptMux(l *missingAcceptLog) *http.ServeMux {
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	inner := http.NewServeMux()
	inner.Handle(ui.AssetsPath, ui.Assets())
	inner.Handle("/e2e/recorder.js", script(recorder))
	inner.Handle("/e2e/missingAccept.js", script(missingAcceptDriver))
	inner.Handle("/{$}", ui.Page(missingAcceptHome))
	inner.Handle("/", gen.RouteNotFound(missingAcceptErrorPages))
	mux := http.NewServeMux()
	mux.Handle("/", l.wrap(inner))
	return mux
}

// TestMissingPageInPlaceByAccept: the error page answers a GET only for a
// request that asks for HTML, and the runtime's navigation in place asks
// with Accept: text/html, so a link to a path that names nothing shows the
// error page in place, under both navigation modes; the page's own fetch
// with the browser's default Accept (*/*) gets the plain answer, one that
// asks for HTML the page, and a document load of the path shows the page
// (docs/errorpage.md).
func TestMissingPageInPlaceByAccept(t *testing.T) {
	gen.RegisterPages("/", "/absent/{...}")
	for _, mode := range []struct {
		name   string
		server bool
	}{{"server", true}, {"views", false}} {
		t.Run(mode.name, func(t *testing.T) {
			ui.ServerNavigation(mode.server)
			t.Cleanup(func() { ui.ServerNavigation(true) })
			t.Run("inPlace", func(t *testing.T) { missingAcceptInPlace(t) })
			t.Run("document", func(t *testing.T) { missingAcceptDocument(t) })
		})
	}
}

// missingAcceptInPlace follows the link, fetches, and goes Back, in one tab.
func missingAcceptInPlace(t *testing.T) {
	var l missingAcceptLog
	t.Cleanup(func() {
		if t.Failed() {
			l.Lock()
			t.Logf("the server saw %+v", l.seen)
			l.Unlock()
		}
	})
	seen := realTimeResult(t, missingAcceptMux(&l), "/")
	home := map[string]any{"path": "/", "heading": "Home", "where": nil, "layout": "kept", "marker": "kept"}
	gone := map[string]any{"path": "/absent/path", "heading": "Not found", "where": "Nothing lives at /absent/path.", "layout": "kept", "marker": "kept"}
	want := map[string]any{
		"ready": true,
		"home":  home,
		// 1. The link: the error page in place, the document not reloaded
		// (the marker on window), the layout kept, the status 404.
		"event":   map[string]any{"url": "/absent/path", "status": 404.0},
		"inPlace": gone,
		// 2. fetch's own Accept: the plain answer.
		"plain": map[string]any{"status": 404.0, "type": "text/plain; charset=utf-8", "cache": "no-store", "vary": "Accept", "body": "404 page not found\n"},
		// 3. Accept: text/html: the page.
		"afterFetches": gone,
		// 5. Back: the home page, in place.
		"back":   map[string]any{"path": "/", "heading": "Home", "where": nil, "layout": "kept", "marker": "kept"},
		"errors": []any{}, "uncaught": []any{},
	}
	// The page's Vary also names the header of the runtime's requests.
	htmlAnswer, _ := seen["html"].(map[string]any)
	delete(seen, "html")
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
	if htmlAnswer["status"] != 404.0 || htmlAnswer["cache"] != "private, no-cache" || htmlAnswer["errorPage"] != true ||
		!strings.HasPrefix(htmlAnswer["type"].(string), "text/html") || !strings.Contains(htmlAnswer["vary"].(string), "Accept") {
		t.Errorf("fetch with Accept: text/html saw %v, want the 404 error page, Vary: Accept, private, no-cache", htmlAnswer)
	}

	navigation := l.of("/absent/path")
	if len(navigation) != 1 {
		t.Fatalf("/absent/path: %d requests %+v, want the navigation's one", len(navigation), navigation)
	}
	t.Logf("navigation in place: %+v", navigation[0])
	if s := navigation[0]; s.method != "GET" || s.accept != "text/html" || s.navigate != "1" || s.status != 404 || !strings.Contains(s.vary, "Accept") || s.cache != "private, no-cache" {
		t.Errorf("navigation in place: server saw %+v, want GET with Accept text/html and X-Templstack-Navigate 1, answered 404, Vary Accept, private, no-cache", s)
	}
	fetches := l.of("/absent/other")
	if len(fetches) != 2 {
		t.Fatalf("/absent/other: %d requests %+v, want 2", len(fetches), fetches)
	}
	t.Logf("fetch, default Accept: %+v", fetches[0])
	t.Logf("fetch, Accept text/html: %+v", fetches[1])
	if s := fetches[0]; s.accept != "*/*" || s.navigate != "" || s.status != 404 || s.vary != "Accept" || s.cache != "no-store" {
		t.Errorf("fetch with the default Accept: server saw %+v, want Accept */*, answered 404, Vary Accept, no-store", s)
	}
	if s := fetches[1]; s.accept != "text/html" || s.navigate != "" || s.status != 404 || !strings.Contains(s.vary, "Accept") || s.cache != "private, no-cache" {
		t.Errorf("fetch with Accept: text/html: server saw %+v, want that header, answered 404, Vary Accept, private, no-cache", s)
	}
}

// missingAcceptDocument loads the path as the first document of a tab, as a
// typed address does: Chrome's own Accept for a navigation.
func missingAcceptDocument(t *testing.T) {
	var l missingAcceptLog
	seen := realTimeResult(t, missingAcceptMux(&l), "/absent/doc")
	want := map[string]any{
		"ready": true, "path": "/absent/doc", "heading": "Not found", "where": "Nothing lives at /absent/doc.",
		"layout": nil, "marker": nil, "errors": []any{}, "uncaught": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
	documents := l.of("/absent/doc")
	if len(documents) != 1 {
		t.Fatalf("/absent/doc: %d requests %+v, want 1", len(documents), documents)
	}
	t.Logf("document load: %+v", documents[0])
	s := documents[0]
	if s.method != "GET" || s.dest != "document" || s.navigate != "" || s.status != 404 || !strings.Contains(s.vary, "Accept") || s.cache != "private, no-cache" ||
		!slices.Contains(strings.Split(s.accept, ","), "text/html") {
		t.Errorf("document load: server saw %+v, want a GET of dest document whose Accept names text/html, answered 404, Vary Accept, private, no-cache", s)
	}
}
