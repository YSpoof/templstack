//go:build e2e

package e2e_test

import (
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

//go:embed navigateE2e.js
var driver string

// A classic script in the head, so it sees every console.error and
// console.warn from the start. The runtime warns before it falls back to a
// document load, so a warning is a failure here too.
//
// It also records, before any listener of the runtime can act, the scroll
// position at each popstate.
//
// e2eReady is the one way a driver waits for the runtime: it resolves true
// once the runtime marks <html data-templstack="ready">, at once when it did
// already, else at its templstack:ready event, which it dispatches when it
// sets the attribute, after its dynamic imports (exprs.js, navigate.js)
// loaded. After 20 seconds, within virtualTimeBudget, it resolves false and
// reports as an error what tells why: the document's state and visibility
// (a runtime whose start-up module failed waits for a hidden page to be
// shown before it reloads), the loads that failed and the errors nothing
// caught, and the scripts that finished loading, each with its status when
// that is not 200: 0 for a network error, such as ERR_NETWORK_CHANGED (a
// module whose body broke off has no entry at all).
const recorder = `globalThis.e2eErrors = [];
for (const level of ["error", "warn"]) {
  const original = console[level];
  console[level] = (...args) => { globalThis.e2eErrors.push(level + ": " + args.map(String).join(" ")); original(...args); };
}
globalThis.e2ePopstateScroll = [];
addEventListener("popstate", () => globalThis.e2ePopstateScroll.push(scrollY));
globalThis.e2eUncaught = [];
addEventListener("error", (e) => e2eUncaught.push(e.message || e.target.src || e.target.href || e.target.localName), true);
addEventListener("unhandledrejection", (e) => e2eUncaught.push(String(e.reason)));
globalThis.e2eReady = () => {
  if (document.documentElement.dataset.templstack === "ready") return Promise.resolve(true);
  const limit = 20000;
  const { promise, resolve } = Promise.withResolvers();
  const timer = setTimeout(() => {
    const scripts = performance.getEntriesByType("resource").filter((e) => new URL(e.name).pathname.endsWith(".js"))
      .map((e) => new URL(e.name).pathname + (e.responseStatus === 200 ? "" : "(" + e.responseStatus + ")"));
    console.error("e2eReady: the runtime was not ready after " + limit + " ms; document " + document.readyState + " and " + document.visibilityState +
      "; failed or uncaught: " + (e2eUncaught.join(" | ") || "none") + "; scripts loaded: " + scripts.join(" "));
    resolve(false);
  }, limit);
  document.addEventListener("templstack:ready", () => { clearTimeout(timer); resolve(true); }, { once: true });
  return promise;
};
`

// virtualTimeBudget is Chrome's --virtual-time-budget for the tests that read
// the page with --dump-dom: Chrome dumps the page once that much virtual time
// has passed, whether the driver wrote its result or not. Virtual time stands
// still while a request or a module load is under way, however long it takes
// on a loaded machine, and runs ahead while the page waits on timers only. It
// covers e2eReady's 20 seconds and the waits of a driver after it, so a late
// runtime is reported, not cut off.
const virtualTimeBudget = "--virtual-time-budget=40000"

// The counter of page B, written in the wire format by hand: the key is
// unique to this test, so no generated code is needed. A key is hexadecimal,
// as the attribute form of markers requires.
const scriptKey = "e2e0beef"

// Index 2 is a handler on the body of page E that fails on purpose, so its
// firing shows in the console.
const expressions = `[[(count) => () => { count.set($.add(count.get(), 1n)); }, "s"], [(count) => count.get(), "s"], ` +
	`[() => () => { throw new $.Panic("body handler fired"); }, ""]]`

// navToken is the token every page announces and its markers carry. A real
// server writes one per render; one for all pages is enough here.
const navToken = "NAVTOKENNAVTOKENNAVTOKEN26"

// page writes a complete document. Every page has the same head, so
// navigation between them happens in place.
func page(title, bodyClass, body string) string {
	return pageWith(title, "", "", ` class="`+bodyClass+`"`, body)
}

// describedPage is page with a description in the head region.
func describedPage(title, description, bodyClass, body string) string {
	return pageWith(title, description, "", ` class="`+bodyClass+`"`, body)
}

// navBuild is the build every page announces and every page response names
// in X-Templstack-Page.
const navBuild = "navbuild1"

// trackingSnippet is a common head snippet: an image in noscript, then a
// stylesheet. A parser with scripting off would end the head at the image,
// moving both into the body; the image must never be requested.
const trackingSnippet = `<noscript><img src="/e2e/pixel.gif" alt=""></noscript><link rel="stylesheet" href="/e2e/style.css">`

// headDigest stands for the digest the server computes of the head it
// renders: one for the common head, another for a head with extra elements.
func headDigest(extra string) string {
	if extra == "" {
		return "navhead1"
	}
	return "navhead2"
}

// pageWith writes a document with extra head elements and body attributes.
// The title and the description ("" for none) are in the head region at the
// end of the head, as the server writes them (ui/pagehead.go).
func pageWith(title, description, head, bodyAttributes, body string) string {
	if description != "" {
		description = `<meta name="description" content="` + description + `">`
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">` +
		`<script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + navToken + `" data-templstack-build="` + navBuild + `" data-templstack-head="` + headDigest(head) + `"></script>` +
		trackingSnippet + head +
		`<!--ts^ ` + navToken + `--><title>` + title + `</title>` + description + `<!--/ts^ ` + navToken + `-->` + `</head>` +
		`<body` + bodyAttributes + `>` + body +
		`<script type="module" src="/e2e/driver.js"></script></body></html>`
}

var (
	// No link carries an attribute of its own; the page list decides. Only
	// the links under data-templstack-preload="hover" are fetched ahead.
	// Pages A and B stand for two posts of one layout: each with its own
	// title and description in the head region.
	pageA = describedPage("A", "First", "pageA", `<h1>Page A</h1>
<nav data-templstack-preload="hover"><a id="toB" href="/b">To B</a>
<a id="preloadOff" href="/never" data-templstack-preload="off">Not prefetched</a></nav>
<a id="never" href="/never">Never prefetched</a>
<a id="outside" href="/outside">Outside the list</a>
<nav data-templstack-reload><a id="reloading" href="/reloading">In a reloading nav</a></nav>
<a id="missing" href="/missing">Missing</a>`)
	// No whitespace between the elements of page B: a swap that walks a live
	// child list while moving its nodes loses every other one.
	pageB = describedPage("B", "Second", "pageB", `<h1>Page B</h1>`+
		`<button id="plus" data-ts-`+scriptKey+`.0="`+navToken+` e click [[0,&quot;i&quot;,&quot;1&quot;]]">+</button>`+
		`<span id="count"><!--ts$ `+navToken+` `+scriptKey+`.1 [[0,"i","1"]]-->1<!--/ts$ `+navToken+`--></span>`+
		`<a id="toA" href="/a">To A</a>`)
	notFound = page("Not found", "notFound", `<h1>Not found</h1>`)
	// pageShadow is the page a link inside an open shadow root leads to.
	pageShadow = page("Shadow", "shadow", `<h1>Shadow</h1>`)
	// A page taller than the window, with a fragment link to its middle.
	pageTall = page("Tall", "tall", `<h1>Tall</h1><a id="frag" href="#middle">To the middle</a>`+
		`<div style="height:2000px"></div><div id="middle">Middle</div><div style="height:3000px"></div>`)
	pageTall2 = page("Tall 2", "tall2", `<h1>Tall 2</h1><div style="height:3000px"></div>`)
	pageSlow  = page("Slow", "slow", `<h1>Slow</h1>`)
	pageDeep  = page("Deep", "deep", `<h1>Deep</h1>`)
	// pageBare writes its own inline style: another head digest, so a
	// document load.
	pageBare = pageWith("Bare", "", `<style>body{margin:0}</style>`, ` class="bare"`, `<h1>Bare</h1>`)
	pageE    = pageWith("E", "", "", ` class="pageE" data-ts-`+scriptKey+`.2="`+navToken+` e click []"`, `<h1>Page E</h1>`)
	// pageForeign has the head of every page and markers with the token, as
	// an uploaded copy could: it is served without the page header, as an
	// attachment, or as a page of another build, and must never be shown.
	pageForeign = page("Foreign", "foreign", `<h1 id="foreign">Foreign</h1>`+
		`<button id="forged" data-ts-`+scriptKey+`.0="`+navToken+` e click [[0,&quot;i&quot;,&quot;1&quot;]]">+</button>`)
	// listPage holds a long list of links fetched ahead once visible, all in
	// the viewport, and one fetched ahead on hover and keyboard focus.
	listPage = page("List", "list", `<h1>List</h1><nav data-templstack-preload="hover"><a id="tab" href="/items/tab">Tab</a></nav>`+
		`<ul data-templstack-preload="visible">`+visibleItems()+`</ul>`)
	pageItem = page("Item", "item", `<h1>Item</h1>`)
)

// visibleItems are the links of listPage's visible list, to /items/0 to
// /items/19.
func visibleItems() string {
	var items strings.Builder
	for i := range listLength {
		fmt.Fprintf(&items, `<li><a id="item%d" href="/items/%d">%d</a></li>`, i, i, i)
	}
	return items.String()
}

const (
	listLength = 20
	// itemAnswer is how long an item takes, so that prefetches overlap.
	itemAnswer = 100 * time.Millisecond
)

// slowAnswer is how long /slow takes, longer than the driver's quick second
// click needs and shorter than the driver waits afterwards.
const slowAnswer = 300 * time.Millisecond

// requests counts the requests per path, and separately those that came
// from the runtime's navigation, by the header it sends. kinds records how
// the browser asked for each path otherwise, by its Sec-Fetch-Mode and
// Sec-Fetch-Dest headers: "navigate document" is a document load.
// itemsAtOnce and mostItemsAtOnce count the requests for /items/ under way,
// now and at most.
type requests struct {
	sync.Mutex
	all             map[string]int
	navigate        map[string]int
	kinds           map[string][]string
	itemsAtOnce     int
	mostItemsAtOnce int
}

// item serves an item slowly, counting the requests under way.
func (q *requests) item(w http.ResponseWriter) {
	q.Lock()
	q.itemsAtOnce++
	q.mostItemsAtOnce = max(q.mostItemsAtOnce, q.itemsAtOnce)
	q.Unlock()
	time.Sleep(itemAnswer)
	w.Write([]byte(pageItem))
	q.Lock()
	q.itemsAtOnce--
	q.Unlock()
}

func (q *requests) add(r *http.Request) {
	q.Lock()
	defer q.Unlock()
	q.all[r.URL.Path]++
	if r.Header.Get("X-Templstack-Navigate") == "1" {
		q.navigate[r.URL.Path]++
		return
	}
	q.kinds[r.URL.Path] = append(q.kinds[r.URL.Path], r.Header.Get("Sec-Fetch-Mode")+" "+r.Header.Get("Sec-Fetch-Dest"))
}

func (q *requests) snapshot() (all, navigate map[string]int) {
	q.Lock()
	defer q.Unlock()
	return maps.Clone(q.all), maps.Clone(q.navigate)
}

// hideNavigationAPI runs before the runtime and shadows window.navigation,
// so the runtime takes its History driver, as in a browser without the
// Navigation API.
const hideNavigationAPI = `Object.defineProperty(window, "navigation", { value: undefined, configurable: true });
`

// pageList is the page list the server serves as pages.js. /outside is not
// in it; /missing is, and answers with the not-found page.
const pageList = `export default ["!/feeds/rss","/feeds/{}","/a","/list","/items/{}","/bare","/attachment","/b","/deep/{...}","/e","/missing","/never","/noHeader","/otherBuild","/redirect","/reloading","/shadow","/shadowClosed","/slow","/tall","/tall2"];`

// server serves the pages. With hide, every page loads hideNavigationAPI
// first.
func server(q *requests, hide bool) http.Handler {
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle(ui.AssetsPath+"pages.js", script(pageList))
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/driver.js", script(driver))
	mux.Handle("/e2e/hide.js", script(hideNavigationAPI))
	mux.HandleFunc("/e2e/counts", func(w http.ResponseWriter, r *http.Request) {
		all, _ := q.snapshot()
		w.Header().Set("Content-Type", "application/json")
		json.MarshalWrite(w, all)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		q.add(r)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", navBuild)
		if hide {
			w = hidingWriter{w}
		}
		// The runtime's own requests carry this header; the browser's
		// document requests do not.
		runtime := r.Header.Get("X-Templstack-Navigate") == "1"
		switch r.URL.Path {
		case "/e2e/style.css":
			w.Header().Set("Content-Type", "text/css")
		case "/e2e/pixel.gif":
			w.WriteHeader(http.StatusNoContent)
		case "/bare":
			if !runtime {
				w.WriteHeader(http.StatusNoContent) // the browser's document load: the page stays
				return
			}
			w.Write([]byte(pageBare))
		case "/shadow":
			w.Write([]byte(pageShadow))
		case "/noHeader", "/attachment", "/otherBuild", "/shadowClosed", "/feeds/rss":
			if !runtime {
				// The browser's document load: no content, the page stays.
				w.WriteHeader(http.StatusNoContent)
				return
			}
			switch r.URL.Path {
			case "/noHeader":
				w.Header().Del("X-Templstack-Page")
			case "/attachment":
				w.Header().Del("X-Templstack-Page")
				w.Header().Set("Content-Disposition", `attachment; filename="copy.html"`)
			case "/otherBuild":
				w.Header().Set("X-Templstack-Page", "navbuild2")
			}
			w.Write([]byte(pageForeign))
		case "/a":
			w.Write([]byte(pageA))
		case "/b":
			w.Write([]byte(pageB))
		case "/tall":
			w.Write([]byte(pageTall))
		case "/tall2":
			w.Write([]byte(pageTall2))
		case "/slow":
			time.Sleep(slowAnswer)
			w.Write([]byte(pageSlow))
		case "/outside", "/reloading":
			// No content: a browser that follows the link stays on the
			// page, so the test sees that it was the browser's, by the
			// request without the navigation header, and goes on.
			w.WriteHeader(http.StatusNoContent)
		case "/redirect":
			if !runtime {
				w.WriteHeader(http.StatusNoContent) // the browser's document load: the page stays
				return
			}
			http.Redirect(w, r, "/b", http.StatusFound)
		case "/e":
			w.Write([]byte(pageE))
		case "/deep/x/y":
			// Two levels below the rest pattern /deep/{...}.
			w.Write([]byte(pageDeep))
		case "/list":
			w.Write([]byte(listPage))
		default:
			if strings.HasPrefix(r.URL.Path, "/items/") {
				q.item(w)
				return
			}
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(notFound))
		}
	})
	return mux
}

// hidingWriter adds the script that hides the Navigation API at the start of
// each page's head. Every page is written in one Write.
type hidingWriter struct{ http.ResponseWriter }

func (w hidingWriter) Write(page []byte) (int, error) {
	hidden := strings.Replace(string(page), "<head>", `<head><script src="/e2e/hide.js"></script>`, 1)
	if _, err := w.ResponseWriter.Write([]byte(hidden)); err != nil {
		return 0, err
	}
	return len(page), nil
}

func chrome(t *testing.T) string {
	t.Helper()
	candidates := []string{os.Getenv("CHROME"), "google-chrome-stable", "google-chrome", "chromium", "chromium-browser"}
	for _, name := range candidates {
		if name == "" {
			continue
		}
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	t.Fatal("the end-to-end test needs Google Chrome or Chromium; set CHROME to its path")
	return ""
}

var result = regexp.MustCompile(`(?s)<pre id="e2e">(.*?)</pre>`)
