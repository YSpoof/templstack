//go:build e2e

package e2e_test

import (
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

const regionShardToken = "REGIONSHARDTOKENREGIONSHA2"

// regionShardPage writes page name: a layout holding the deferred shard
// app.menu (its placeholder), around a page region with a sign-out link.
// Every page has one frame: the layout renders the same bytes whoever is
// signed in, as a deferred menu does.
func regionShardPage(name string) string {
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><link rel="icon" href="data:,">` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + regionShardToken + `" data-templstack-build="rs1" data-templstack-head="rshead" data-templstack-frame="rsframe"></script>` +
		`<!--ts^ ` + regionShardToken + `--><title>` + name + `</title><!--/ts^ ` + regionShardToken + `--></head>` +
		`<body><nav><!--ts# ` + regionShardToken + ` app.menu 1 defer []--><span id="menu">loading</span><!--/ts# ` + regionShardToken + `--></nav>` +
		`<!--ts& ` + regionShardToken + ` page--><main><h1>` + name + `</h1><a id="out" href="/out">Sign out</a></main><!--/ts& ` + regionShardToken + `-->` +
		`</body></html>`
}

// TestLayoutShardAfterSignOut is the audit's input: the layout's deferred
// menu loaded signed in; a link in the page signs out and redirects to a
// page of the same frame, so only the page region is replaced: the menu
// asks again and shows the signed-out content.
func TestLayoutShardAfterSignOut(t *testing.T) {
	var signedIn atomic.Bool
	signedIn.Store(true)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath+"pages.js", jsScript(`export default ["/one","/two","/out"];`))
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc("POST "+ui.AssetsPath+"shard/app.menu", func(w http.ResponseWriter, r *http.Request) {
		who := "signed out"
		if signedIn.Load() {
			who = "signed in"
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Token", "REGIONSHARDANSWERTOKENREG2")
		w.Write([]byte(`<span id="menu">` + who + `</span>`))
	})
	mux.HandleFunc("/out", func(w http.ResponseWriter, r *http.Request) {
		signedIn.Store(false)
		w.Header().Set("X-Templstack-Page", "rs1")
		w.Header().Set("X-Templstack-Redirect", "/two")
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/{page}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "rs1")
		w.Write([]byte(regionShardPage(r.PathValue("page"))))
	})
	server := loggedServer(t, mux)
	defer server.Close()
	c, stop := openPageFor(t, server.URL+"/one", time.Minute)
	defer stop()
	perfOpen(t, c, server.URL+"/one")
	got := c.evaluate(`(async () => {
  const until = async (done) => { for (let i = 0; i < 300 && !done(); i++) await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 10); return promise; })(); };
  await until(() => document.getElementById("menu").textContent === "signed in");
  const before = document.getElementById("menu").textContent;
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", (event) => resolve(event.detail.swap), { once: true });
  document.getElementById("out").click();
  const swap = await promise;
  await until(() => document.getElementById("menu").textContent !== "signed in");
  return [before, swap, location.pathname, document.getElementById("menu").textContent].join(" | ");
})()`)
	if want := `"signed in | page | /two | signed out"`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if strings.Contains(got, "loading") {
		t.Error("the menu shows its placeholder")
	}
}
