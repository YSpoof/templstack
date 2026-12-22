//go:build e2e

package e2e_test

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"html"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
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

// TestNavigateInTheBrowser runs the same steps twice: with the Navigation API
// driver, which Chrome has, and with the History driver, the API hidden.
func TestNavigateInTheBrowser(t *testing.T) {
	gen.RegisterScript(scriptKey, expressions)
	for _, driver := range []string{"api", "history"} {
		t.Run(driver, func(t *testing.T) { navigateInTheBrowser(t, driver) })
	}
}

// navigateDump loads the page in Chrome from a server of its own, so that a
// repeated load counts requests from zero, and returns the dump and the
// requests the server saw.
func navigateDump(t *testing.T, driver string) ([]byte, *requests) {
	t.Helper()
	q := &requests{all: map[string]int{}, navigate: map[string]int{}, kinds: map[string][]string{}}
	srv := httptest.NewServer(server(q, driver == "history"))
	defer srv.Close()

	// The profile stays inside the repository; nothing is written elsewhere.
	profile, err := os.MkdirTemp("../testdata", "tmp")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(profile)

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, chrome(t),
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions", "--mute-audio",
		"--disable-dev-shm-usage", "--no-sandbox",
		"--user-data-dir="+profile, "--window-size=800,600",
		virtualTimeBudget, "--dump-dom", srv.URL+"/a")
	var stderr bytes.Buffer
	command.Stderr = &stderr
	dom, err := command.Output()
	if err != nil {
		t.Fatalf("chrome: %v\n%s", err, stderr.String())
	}
	return dom, q
}

func navigateInTheBrowser(t *testing.T, driver string) {
	var q *requests
	found := driverResult(t, func() (dom []byte) {
		dom, q = navigateDump(t, driver)
		return dom
	})
	t.Logf("the driver saw %s", html.UnescapeString(string(found)))
	var seen map[string]any
	if err := json.Unmarshal([]byte(html.UnescapeString(string(found))), &seen); err != nil {
		t.Fatal(err)
	}

	want := map[string]any{
		"ready":  true,
		"driver": driver,

		"neverRequested":        0.0,
		"controlClickLeftAlone": true,

		// Followed by the browser: a link outside the list and one inside
		// <nav data-templstack-reload>. The document stays (204), so the marker
		// too.
		"outsideRequested":        1.0,
		"reloadingRequested":      1.0,
		"markerAfterBrowserLinks": true,

		"pathAfterClick":    "/b",
		"addressAfterClick": "/b",
		"titleAfterClick":   "B",
		// The head region follows the page: the title and the description.
		"descriptionAfterClick": "Second",
		"headingAfterClick":     "Page B",
		"bodyClassAfterClick":   "pageB",
		"markerAfterClick":      true,
		"requestsForBHovered":   1.0,
		"requestsForB":          1.0,
		// h1, button, span, link and the driver's script element.
		"elementsAfterClick": 5.0,

		"countBefore": "1",
		"countAfter":  "2",

		"pathAfterBack":        "/a",
		"addressAfterBack":     "/a",
		"titleAfterBack":       "A",
		"descriptionAfterBack": "First",
		"headingAfterBack":     "Page A",
		"bodyClassAfterBack":   "pageA",
		"markerAfterBack":      true,

		"pathMissing":    "/missing",
		"addressMissing": "/missing",
		"headingMissing": "Not found",
		"markerMissing":  true,
		// The not-found page's region holds its title and no description;
		// the style a script added to the head stays.
		"titleMissing":       "Not found",
		"descriptionMissing": "",
		"injectedStays":      true,

		// a. Back restores the scroll position.
		"scrollBeforeLink": 1200.0,
		"scrollAfterLink":  0.0,
		"pathTallBack":     "/tall",
		"scrollAfterBack":  1200.0,
		// At popstate the page left still has its own position.
		"scrollAtTallBackPopstate": 700.0,
		"pathForwardTall2":         "/tall2",
		"scrollAfterForward":       700.0,

		// b. A fragment link, then back and forward. The scrollAt keys are
		// the position when popstate arrives, recorded before the runtime's
		// listener. As observed, Chrome fires popstate for a fragment link
		// before it scrolls to the fragment (0), and with manual restoration
		// it does not scroll at all on back or forward within the document:
		// the position at popstate is the one being left (2098, then 0).
		"scrollAtFragmentPopstate": 0.0,
		"atMiddleAfterFragment":    true,
		"scrollAtBackPopstate":     2098.0,
		"scrollAfterFragmentBack":  0.0,
		"scrollAtForwardPopstate":  0.0,
		"atMiddleAfterForward":     true,
		"markerAfterFragments":     true,

		// c. Two quick clicks, the first destination slow.
		"pathAfterTwoClicks":     "/b",
		"navigationsInTwoClicks": []any{"/b"},
		"headingAfterTwoClicks":  "Page B",

		// d. A redirected link loads as a document.
		"redirectRequests": 2.0,
		"redirectStayed":   true,
		"redirectWarned":   true,

		// e. A handler on the old body.
		"bodyHandlerFiredBefore":   true,
		"oldBodyHandlerFiredAfter": false,

		// A path two levels below a rest pattern is followed in place.
		"pathDeep":    "/deep/x/y",
		"headingDeep": "Deep",
		"markerDeep":  true,

		// f. Responses that are not pages of this build load as documents:
		// nothing of them is shown, the document stays (204 to the browser).
		"refused": map[string]any{
			"/noHeader":   map[string]any{"requests": 2.0, "shown": false, "marker": true},
			"/attachment": map[string]any{"requests": 2.0, "shown": false, "marker": true},
			"/otherBuild": map[string]any{"requests": 2.0, "shown": false, "marker": true},
		},
		"refusedWarnings": 4.0,
		// The link followed last, to /noHeader, and the html element carry
		// no pending mark once the document load starts.
		"marksAfterDocumentLoad": []any{false, false},

		// g. A link inside an open shadow root: followed in place, one
		// entry added.
		"shadowPath":     "/shadow",
		"shadowHeading":  "Shadow",
		"shadowAdded":    1.0,
		"shadowRequests": 1.0,
		"shadowMarker":   true,
		// A link inside a closed shadow root: the browser's.
		"closedShadowRequests": 1.0,
		"closedShadowMarker":   true,
		"feedRequests":         1.0,
		"bareRequests":         2.0,
		"bareShown":            false,

		// h. Prefetch triggers: a long visible list fetches 8 of its links
		// ahead (two at a time, checked below); a keyboard focus on a hover
		// link fetches it; a click on a fetched item uses that page.
		"visibleRequested": 8.0,
		"visibleAfterWait": 8.0,
		"focusVisible":     true,
		"focusRequested":   1.0,
		"pathItem":         "/items/7",
		"itemAfterClick":   1.0,
		"headingItem":      "Item",

		"consoleErrors": []any{},
	}
	// The positions at popstate (scrollAt...Popstate) observe the browser
	// for the History driver, which works through popstate. The Navigation
	// API driver does not use popstate, and there Chrome reports other
	// positions at it that vary between runs (1200 at the fragment link in
	// most runs, 0 in some), so they are not checked; the positions after
	// each step are.
	//
	// Also unchecked with the Navigation API: back from the fragment entry,
	// a traversal Chrome handles itself, restores the position Chrome stored
	// for the page's entry. After an in-place back that position lags behind
	// the page's (Chrome seems to update it only when it renders frames, and
	// under virtual time it renders none): 0 and 1200 were both observed.
	if driver == "api" {
		for key := range want {
			if strings.HasPrefix(key, "scrollAt") || key == "scrollAfterFragmentBack" {
				delete(want, key)
				delete(seen, key)
			}
		}
	}
	for key, value := range want {
		if !reflect.DeepEqual(seen[key], value) {
			t.Errorf("%s: saw %#v, want %#v", key, seen[key], value)
		}
	}
	for key, value := range seen {
		if _, ok := want[key]; !ok {
			t.Errorf("unexpected %s: %#v", key, value)
		}
	}

	// One document load of /a, then navigation in place; /b once for the
	// prefetch and the click of the first step (the driver checks that), then
	// once each in steps c and e (step d redirects to it, which the runtime
	// does not follow). /tall and /tall2 come and go in step a.
	// /slow was requested at most once and abandoned.
	all, navigate := q.snapshot()
	// The links the runtime leaves to the browser are document loads of the
	// server's answer. The answer is 204, so the document stays and the
	// driver goes on: a document load the driver itself starts keeps Chrome
	// from ever dumping the page under --virtual-time-budget, so the new
	// document cannot be observed from the page; the request shows it.
	q.Lock()
	for _, path := range []string{"/outside", "/reloading", "/shadowClosed", "/noHeader", "/feeds/rss", "/bare", "/redirect"} {
		if got := q.kinds[path]; len(got) == 0 || got[len(got)-1] != "navigate document" {
			t.Errorf("%s: the browser asked for it as %q, want a document load (navigate document)", path, got)
		}
	}
	q.Unlock()
	counts := map[string][2]int{
		"/a": {2, 1}, "/b": {3, 3}, "/missing": {1, 1}, "/never": {0, 0}, "/outside": {1, 0}, "/reloading": {1, 0},
		"/tall": {3, 3}, "/tall2": {2, 2}, "/redirect": {2, 1}, "/e": {1, 1}, "/deep/x/y": {1, 1},
		// Responses that are not pages of this build: the runtime's request,
		// then the browser's document load.
		"/noHeader": {4, 2}, "/attachment": {2, 1}, "/otherBuild": {2, 1},
		// A link inside an open shadow root is followed in place; one inside
		// a closed shadow root is the browser's.
		"/shadow": {1, 1}, "/shadowClosed": {1, 0},
		// Covered by /feeds/{} and named by !/feeds/rss: never a page.
		"/feeds/rss": {1, 0},
		// Another inline style in the head: fetched by the runtime, then
		// loaded as a document.
		"/bare": {2, 1},
		// The image in the head's noscript: never.
		"/e2e/pixel.gif": {0, 0},
		// h. Fetched ahead once each, the click on /items/0 included.
		"/list": {1, 1}, "/items/tab": {1, 1}, "/items/7": {1, 1}, "/items/8": {0, 0},
	}
	items := 0
	for i := range listLength {
		items += all[fmt.Sprintf("/items/%d", i)]
	}
	if items != 8 {
		t.Errorf("the visible list: %d requests, want 8", items)
	}
	q.Lock()
	most := q.mostItemsAtOnce
	q.Unlock()
	if most != 2 {
		t.Errorf("the visible list: %d requests at once, want 2", most)
	}
	// The second quick click may abort /slow before its request is sent.
	if all["/slow"] > 1 {
		t.Errorf("/slow: %d requests, want at most 1", all["/slow"])
	}
	for path, want := range counts {
		if got := [2]int{all[path], navigate[path]}; got != want {
			t.Errorf("%s: %d requests, %d by navigation; want %d and %d", path, got[0], got[1], want[0], want[1])
		}
	}
}
