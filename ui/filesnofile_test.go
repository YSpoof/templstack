package ui_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	internalrender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// Content-Security-Policy: script-src 'none' goes on the answers that carry
// an SVG or XML file's bytes, as ServeHTTP sets it once the file is found;
// the answers that carry none of them, which are not a document a browser
// opens (a 404, a 405, a directory), have no policy. A 416, which a range
// the file cannot satisfy makes, comes after the policy is set: it carries
// it, held in memory or streamed.
func TestFilesNoScriptOtherAnswers(t *testing.T) {
	for _, dev := range []bool{false, true} {
		t.Cleanup(internalrender.SwitchDev(dev))
		set := ui.Files("/static/", boxedFiles())
		hashed := "/static/" + strings.Repeat("0", 24) + "/icons.svg"
		for _, c := range []struct {
			what, method, target string
			header               []string
			code                 int
			policy               []string
		}{
			{"missing svg", "GET", "/static/none.svg", nil, 404, nil},
			{"missing xml in a directory", "GET", "/static/img/none.xml", nil, 404, nil},
			{"missing svg, HEAD", "HEAD", "/static/none.svg", nil, 404, nil},
			{"another hash", "GET", hashed, nil, 404, nil},
			{"another spelling", "GET", "/static/%69cons.svg", nil, 404, nil},
			{"outside the set", "GET", "/other/icons.svg", nil, 404, nil},
			{"directory", "GET", "/static/img/", nil, 404, nil},
			{"directory without slash", "GET", "/static/img", nil, 404, nil},
			{"the set's path", "GET", "/static/", nil, 404, nil},
			{"POST to an svg", "POST", "/static/icons.svg", nil, 405, nil},
			{"PUT to an xml", "PUT", "/static/feed.xml", nil, 405, nil},
			{"DELETE of an svg", "DELETE", "/static/icons.svg", nil, 405, nil},
			{"POST to a missing svg", "POST", "/static/none.svg", nil, 405, nil},
			{"range past the end of a held svg", "GET", "/static/icons.svg", []string{"Range", "bytes=99999-"}, 416, []string{noScript}},
			{"range past the end of a held xml", "GET", "/static/feed.xml", []string{"Range", "bytes=99999-"}, 416, []string{noScript}},
			{"range past the end of a streamed svg", "GET", "/static/big.svg", []string{"Range", "bytes=99999999-"}, 416, []string{noScript}},
			{"range past the end of an image", "GET", "/static/logo.png", []string{"Range", "bytes=99999-"}, 416, nil},
		} {
			rec := fileRequest(set, c.method, c.target, c.header...)
			if got := rec.Header().Values("Content-Security-Policy"); rec.Code != c.code || !slices.Equal(got, c.policy) {
				t.Errorf("development %v: %s: %d, Content-Security-Policy %q, want %d, %q", dev, c.what, rec.Code, got, c.code, c.policy)
			}
		}
	}
}

// A file whose name only looks like an SVG or XML document is sent by its
// last extension's type, the table's, else application/octet-stream, never
// sniffed (X-Content-Type-Options: nosniff): .svgz, .xhtml, .xht, .xsl,
// .xslt, .rdf and .mht are no type the set knows, so a browser downloads
// them instead of opening them as a document; .svg.html and .xml.txt are
// text/plain; .xml.svg and a .SVG in capitals are SVG, and carry the
// policy. No type that a browser opens as a document that runs script goes
// without it.
func TestFilesDocumentLookalikes(t *testing.T) {
	for _, dev := range []bool{false, true} {
		t.Cleanup(internalrender.SwitchDev(dev))
		want := map[string]struct{ contentType, policy string }{
			"a.svgz":      {"application/octet-stream", ""},
			"A.SVGZ":      {"application/octet-stream", ""},
			"a.xhtml":     {"application/octet-stream", ""},
			"a.xht":       {"application/octet-stream", ""},
			"a.xsl":       {"application/octet-stream", ""},
			"a.xslt":      {"application/octet-stream", ""},
			"a.rdf":       {"application/octet-stream", ""},
			"a.mht":       {"application/octet-stream", ""},
			"a.svg.html":  {"text/plain; charset=utf-8", ""},
			"a.xml.txt":   {"text/plain; charset=utf-8", ""},
			"a.html.svg":  {"image/svg+xml", noScript},
			"a.xml.svg":   {"image/svg+xml", noScript},
			"a.SvG":       {"image/svg+xml", noScript},
			"a.XML":       {"application/xml", noScript},
			"a.svg.xml":   {"application/xml", noScript},
			"a.svg.":      {"application/octet-stream", ""},
			"a.svg.bak":   {"application/octet-stream", ""},
			"a.html":      {"text/plain; charset=utf-8", ""},
			"a.HTM":       {"text/plain; charset=utf-8", ""},
			"a.pdf":       {"application/pdf", ""},
			"svg":         {"application/octet-stream", ""},
			"dir/.hidden": {"", ""},
		}
		files := fstest.MapFS{}
		for name := range want {
			files[name] = &fstest.MapFile{Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)}
		}
		set := ui.Files("/static/", files)
		for name, w := range want {
			rec := fileRequest(set, http.MethodGet, "/static/"+name)
			if w.contentType == "" {
				if rec.Code != http.StatusNotFound {
					t.Errorf("development %v: %s: %d, want 404 (a dot file)", dev, name, rec.Code)
				}
				continue
			}
			var policy []string
			if w.policy != "" {
				policy = []string{w.policy}
			}
			h := rec.Header()
			if rec.Code != http.StatusOK || h.Get("Content-Type") != w.contentType || h.Get("X-Content-Type-Options") != "nosniff" || !slices.Equal(h.Values("Content-Security-Policy"), policy) {
				t.Errorf("development %v: %s: %d %q nosniff %q, policy %q, want %q, policy %q", dev, name, rec.Code, h.Get("Content-Type"), h.Get("X-Content-Type-Options"), h.Values("Content-Security-Policy"), w.contentType, policy)
			}
		}
	}
}
