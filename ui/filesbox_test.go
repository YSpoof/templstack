package ui_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	internalrender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// boxedFiles returns a set's files: types a browser opens as a document
// that can run script, and others.
func boxedFiles() fstest.MapFS {
	svg := `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script>` + strings.Repeat("<g/>", 200) + `</svg>`
	return fstest.MapFS{
		"icons.svg":   {Data: []byte(svg)},
		"img/DOC.SVG": {Data: []byte(svg)},
		"feed.xml":    {Data: []byte(`<?xml version="1.0"?><feed>` + strings.Repeat("<entry/>", 200) + `</feed>`)},
		// Past maxHeld: streamed from fsys, not kept in memory.
		"big.svg":          {Data: []byte(svg + strings.Repeat(" ", 4<<20))},
		"logo.png":         {Data: []byte("\x89PNG not really")},
		"app.js":           {Data: []byte(`export const x = 1;`)},
		"app.css":          {Data: []byte(`body { color: red; }`)},
		"data.json":        {Data: []byte(`{"a": 1}`)},
		"notes.md":         {Data: []byte(`# notes`)},
		"page.html":        {Data: []byte(`<script>alert(1)</script>`)},
		"site.webmanifest": {Data: []byte(`{}`)},
	}
}

const noScript = "script-src 'none'"

// An SVG or XML file of a set, opened as a document, runs no script: every
// answer for it carries Content-Security-Policy: script-src 'none', on GET,
// HEAD, 304 and range answers, gzip or not, at the hashed and the plain
// address, in both modes.
func TestFilesNoScriptDocuments(t *testing.T) {
	for _, dev := range []bool{false, true} {
		t.Cleanup(internalrender.SwitchDev(dev))
		set := ui.Files("/static/", boxedFiles())
		for _, name := range []string{"icons.svg", "img/DOC.SVG", "feed.xml", "big.svg"} {
			targets := []string{"/static/" + name}
			if !dev {
				targets = append(targets, set.URL(name))
			}
			for _, target := range targets {
				first := fileRequest(set, http.MethodGet, target)
				if first.Code != http.StatusOK {
					t.Fatalf("development %v: %s: %d", dev, target, first.Code)
				}
				gzipped := fileRequest(set, http.MethodGet, target, "Accept-Encoding", "gzip")
				if name != "big.svg" && gzipped.Header().Get("Content-Encoding") != "gzip" {
					t.Errorf("development %v: %s: not gzip-compressed: %v", dev, target, gzipped.Header())
				}
				// In development mode a streamed file has no ETag: no 304.
				revalidated := http.StatusNotModified
				if first.Header().Get("ETag") == "" {
					revalidated = http.StatusOK
				}
				for _, c := range []struct {
					what string
					rec  *httptest.ResponseRecorder
					code int
				}{
					{"GET", first, http.StatusOK},
					{"gzip", gzipped, http.StatusOK},
					{"HEAD", fileRequest(set, http.MethodHead, target), http.StatusOK},
					{"304", fileRequest(set, http.MethodGet, target, "If-None-Match", first.Header().Get("ETag")), revalidated},
					{"range", fileRequest(set, http.MethodGet, target, "Range", "bytes=0-3"), http.StatusPartialContent},
				} {
					if got := c.rec.Header().Values("Content-Security-Policy"); c.rec.Code != c.code || !slices.Equal(got, []string{noScript}) {
						t.Errorf("development %v: %s %s: %d, Content-Security-Policy %q", dev, c.what, target, c.rec.Code, got)
					}
				}
			}
		}
		// Other types keep no such header: images, scripts, stylesheets,
		// data, text, and HTML, which goes as text/plain.
		for _, name := range []string{"logo.png", "app.js", "app.css", "data.json", "notes.md", "page.html", "site.webmanifest"} {
			if rec := fileRequest(set, http.MethodGet, "/static/"+name); rec.Code != http.StatusOK || rec.Header().Values("Content-Security-Policy") != nil {
				t.Errorf("development %v: %s: %d %v", dev, name, rec.Code, rec.Header())
			}
		}
	}
}

// A policy an application sets before the set serves stays: the set adds
// its own beside it, and browsers enforce both.
func TestFilesNoScriptBesideApplicationPolicy(t *testing.T) {
	set := ui.Files("/static/", boxedFiles())
	const own = "default-src 'self'"
	wrapped := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Security-Policy", own)
		set.ServeHTTP(rw, r)
	})
	for target, want := range map[string][]string{
		set.URL("icons.svg"): {own, noScript},
		"/static/feed.xml":   {own, noScript},
		set.URL("logo.png"):  {own},
		"/static/app.js":     {own},
	} {
		if got := fileRequest(wrapped, http.MethodGet, target).Header().Values("Content-Security-Policy"); !slices.Equal(got, want) {
			t.Errorf("%s: Content-Security-Policy %q, want %q", target, got, want)
		}
	}
}
