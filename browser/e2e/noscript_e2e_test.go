//go:build e2e

package e2e_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/ui"
)

// noscriptPage writes a document with the head every page of this test
// shares, so navigation between them happens in place.
func noscriptPage(body string) string {
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + navToken + `" data-templstack-build="` + navBuild + `" data-templstack-head="navhead1"></script>` +
		`<title>Noscript</title></head><body>` + body + `</body></html>`
}

// noscriptServer serves /from, with a link to /to, whose body holds markup
// inside a noscript that ends its parent: on a load the browser reads the
// noscript's content as text, but a parser with scripting off, as
// navigation's DOMParser, would close the div at the noscript's </div> and
// make the image a sibling outside the noscript.
func noscriptServer() http.Handler {
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc(ui.AssetsPath+"pages.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(`export default ["/from","/to"];`))
	})
	pages := map[string]string{
		"/from": noscriptPage(`<h1>From</h1><a id="go" href="/to">To</a>`),
		"/to":   noscriptPage(`<h1 id="to">To</h1><div id="box"><noscript></div><img id="pwn" src="/x" onerror="window.pwned=1"></noscript></div>`),
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		page, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", navBuild)
		w.Write([]byte(page))
	})
	return mux
}

// TestBodyNoscriptInTheBrowser follows a link to a page whose body holds
// markup in a noscript that a parser with scripting off would carry out of
// it: the image must not reach the live document, in place or after a
// document load, and its handler must never run.
func TestBodyNoscriptInTheBrowser(t *testing.T) {
	srv := loggedServer(t, anyBuild(noscriptServer()))
	defer srv.Close()
	c, stop := openPage(t, srv.URL+"/from")
	defer stop()
	// The click may end in a document load, which ends an evaluation under
	// way: the page is read in evaluations of their own.
	c.evaluate(`window.inPlace = true; setTimeout(() => document.querySelector("#go").click()); true`)
	for i := 0; c.evaluate(`document.readyState === "complete" && !!document.querySelector("#to")`) != "true"; i++ {
		if i == int(testscale.Limit(5*time.Second)/(25*time.Millisecond)) {
			t.Fatal("the link did not lead to /to")
		}
		time.Sleep(25 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond) // for the image's error, had it loaded
	got := c.evaluate(`[location.pathname, window.inPlace === true ? "in place" : "loaded", window.pwned === 1 ? "pwned" : "", document.querySelector("#pwn") ? "img" : "", document.querySelector("#box")?.outerHTML ?? ""].join("|")`)
	t.Logf("after the link: %s", got)
	if fields := strings.Split(strings.Trim(got, `"`), "|"); fields[0] != "/to" || fields[2] != "" || fields[3] != "" {
		t.Errorf("after the link: path, way, handler run, image in the document: %q", fields[:4])
	}
}
