//go:build e2e

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/yspoof/templstack/ui"
)

// spriteSVG is an icon sprite: a symbol to <use>, and a circle for <img>.
const spriteSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10">` +
	`<symbol id="dot" viewBox="0 0 10 10"><circle cx="5" cy="5" r="5"/></symbol><circle cx="5" cy="5" r="5"/></svg>`

// activeSVG marks itself when its script or its onload handler runs, and,
// inside an object, embed or iframe, its host page by the element's id.
const activeSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10" onload="document.documentElement.setAttribute('data-onload', 'ran')">` +
	`<script>document.documentElement.setAttribute("data-ran", "yes"); if (window.frameElement) parent.document.body.dataset[frameElement.id] = "ran";</script>` +
	`<rect width="10" height="10"/></svg>`

// activeXML marks itself when its XHTML script runs.
const activeXML = `<?xml version="1.0"?><root><script xmlns="http://www.w3.org/1999/xhtml">document.documentElement.setAttribute("data-ran", "yes")</script></root>`

// boxHost is the host page: the sprite as an image, a CSS background and a
// <use> reference, the active SVG in an object, an embed and an iframe, and
// a control object of the same file served without a policy. Its script
// writes what it saw on <body> a second after load.
const boxHost = `<!doctype html><html><body>
<img id="img" src="SPRITE">
<div style="width:10px;height:10px;background-image:url(SPRITE?background)"></div>
<svg width="10" height="10"><use id="use" href="SPRITE#dot" width="10" height="10"/></svg>
<object id="object" data="ACTIVE" type="image/svg+xml"></object>
<embed id="embed" src="ACTIVE" type="image/svg+xml">
<iframe id="iframe" src="ACTIVE"></iframe>
<object id="controlObject" data="/plain/active.svg" type="image/svg+xml"></object>
<script>
addEventListener("load", () => setTimeout(() => {
  const seen = document.body.dataset;
  seen.img = document.getElementById("img").naturalWidth > 0 ? "loaded" : "broken";
  const background = performance.getEntriesByType("resource").find(e => e.name.endsWith("?background"));
  seen.background = background && background.responseStatus === 200 ? "loaded" : "broken";
  seen.use = document.getElementById("use").getBBox().width > 0 ? "drawn" : "empty";
}, 1000));
</script>
</body></html>`

// TestFilesNoScriptInTheBrowser checks in headless Chrome what
// Content-Security-Policy: script-src 'none' on a set's SVG and XML files
// does. The sprite still works as an image, a CSS background and a <use>
// reference; the active SVG runs no script in an object, an embed or an
// iframe, and neither it nor the XML file does opened directly, where the
// same files served without the policy do (the controls).
func TestFilesNoScriptInTheBrowser(t *testing.T) {
	files := fstest.MapFS{
		"sprite.svg": {Data: []byte(spriteSVG)},
		"active.svg": {Data: []byte(activeSVG)},
		"active.xml": {Data: []byte(activeXML)},
	}
	set := ui.Files("/static/", files)
	mux := http.NewServeMux()
	mux.Handle("/static/", set)
	mux.HandleFunc("/plain/{name}", func(rw http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		file, ok := files[name]
		if !ok {
			http.NotFound(rw, r)
			return
		}
		contentType := "application/xml"
		if strings.HasSuffix(name, ".svg") {
			contentType = "image/svg+xml"
		}
		rw.Header().Set("Content-Type", contentType)
		rw.Write(file.Data)
	})
	mux.HandleFunc("/{$}", func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "text/html; charset=utf-8")
		page := strings.ReplaceAll(boxHost, "SPRITE", set.URL("sprite.svg"))
		rw.Write([]byte(strings.ReplaceAll(page, "ACTIVE", set.URL("active.svg"))))
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	host := dumpDOM(t, server.URL+"/")
	for _, want := range []string{`data-img="loaded"`, `data-background="loaded"`, `data-use="drawn"`, `data-control-object="ran"`} {
		if !strings.Contains(host, want) {
			t.Errorf("the host page lacks %s:\n%s", want, host)
		}
	}
	for _, unwanted := range []string{`data-object=`, `data-embed=`, `data-iframe=`} {
		if strings.Contains(host, unwanted) {
			t.Errorf("a script of the set ran: %s:\n%s", unwanted, host)
		}
	}
	for _, name := range []string{"active.svg", "active.xml"} {
		// The attributes the scripts would set, not their names: the dumped
		// document holds the scripts' own text.
		if dom := dumpDOM(t, server.URL+set.URL(name)); strings.Contains(dom, `data-ran="yes"`) || strings.Contains(dom, `data-onload="ran"`) {
			t.Errorf("%s opened directly ran its script:\n%s", name, dom)
		}
		if dom := dumpDOM(t, server.URL+"/plain/"+name); !strings.Contains(dom, `data-ran="yes"`) {
			t.Errorf("control: %s without the policy ran no script, so the probe proves nothing:\n%s", name, dom)
		}
	}
}
