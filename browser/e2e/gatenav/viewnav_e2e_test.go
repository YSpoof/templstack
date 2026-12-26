//go:build e2e

package gatenav_test

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	gatetree "github.com/yspoof/templstack/internal/gate"
	"github.com/yspoof/templstack/ui"
)

// viewNavCatch records, in the page, what failed or was reported: uncaught
// errors, rejections and console.error calls, from the document's start.
const viewNavCatch = `globalThis.viewNavErrors = [];
addEventListener("error", (e) => viewNavErrors.push(String(e.message || e.target?.src || e.target?.localName)), true);
addEventListener("unhandledrejection", (e) => viewNavErrors.push(String(e.reason)));
{
  const report = console.error.bind(console);
  console.error = (...args) => { viewNavErrors.push(args.map(String).join(" ")); report(...args); };
}`

// viewNavRegion returns, in the page, the page region of doc as markup
// with its token: the nodes between its two comments, cloned into a
// container whose innerHTML serializes them.
const viewNavRegion = `globalThis.viewNavRegion = (doc) => {
  const walker = doc.createTreeWalker(doc.body, NodeFilter.SHOW_COMMENT);
  let start = null;
  let end = null;
  for (let n = walker.nextNode(); n !== null; n = walker.nextNode()) {
    if (start === null && /^ts& \S+ page$/.test(n.data)) start = n;
    else if (start !== null && n.data === "/ts& " + start.data.split(" ")[1]) { end = n; break; }
  }
  if (end === null) return null;
  const box = doc.createElement("div");
  for (let n = start.nextSibling; n !== end; n = n.nextSibling) box.append(n.cloneNode(true));
  return [start.data.split(" ")[1], box.innerHTML];
};`

// viewNavPayloads matches what differs by design between the server's
// markup and the view's, as internal/coherence/pages normalizes it.
var viewNavPayloads = []struct {
	re   *regexp.Regexp
	with string
}{
	{regexp.MustCompile(`<!--ts\$ ([^ ]+) ([^ ]+) [^>]*-->`), "<!--ts$ $1 $2 P-->"},
	{regexp.MustCompile(`<!--ts! ([^ ]+) ([^ ]+) ([^ ]+) [^>]*-->`), "<!--ts! $1 $2 $3 P-->"},
	{regexp.MustCompile(`<!--ts% ([^ ]+) ([^ ]+) [^>]*-->`), "<!--ts% $1 $2 P-->"},
	{regexp.MustCompile(`<!--/ts% ([^ ]+?)(?: [^>]*)?-->`), "<!--/ts% $1-->"},
	{regexp.MustCompile(`<!--ts%r ([^ ]+) [^>]*-->`), "<!--ts%r $1 -->"},
	{regexp.MustCompile(`(data-ts-[0-9a-f]+\.[0-9]+="[^ "]+ [^ "]+ [^ "]+) [^"]*"`), `$1 P"`},
	{regexp.MustCompile(`(data-ts-model="[^ "]+) [^"]*?((?: (?:lazy|debounce:[0-9]+))?)"`), `$1 P$2"`},
}

// viewNavNormalized returns region, [TOKEN, MARKUP], with the token
// replaced and the payloads normalized.
func viewNavNormalized(t *testing.T, region string) string {
	t.Helper()
	var r [2]string
	if err := json.Unmarshal([]byte(region), &r); err != nil {
		t.Fatalf("region %s: %v", region, err)
	}
	html := strings.ReplaceAll(r[1], r[0], "T")
	for _, p := range viewNavPayloads {
		html = p.re.ReplaceAllString(html, p.with)
	}
	return html
}

// viewNavServer counts the requests for pages (not under /_templstack/)
// by method, and answers the next page data request with a plain 500 when
// failNext is set.
type viewNavServer struct {
	mu       sync.Mutex
	seen     []string // "METHOD PATH" of each page request
	failNext atomic.Bool
}

func (s *viewNavServer) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/_templstack/") {
			s.mu.Lock()
			s.seen = append(s.seen, r.Method+" "+r.URL.Path)
			s.mu.Unlock()
			if r.Method == http.MethodPost && r.Header.Get("X-Templstack-Data") != "" && s.failNext.CompareAndSwap(true, false) {
				http.Error(w, "failed once", http.StatusInternalServerError)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// take returns the page requests seen since the last take.
func (s *viewNavServer) take() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	seen := s.seen
	s.seen = nil
	return seen
}

// viewNavStep is one navigation of the test and what it must give.
type viewNavStep struct {
	name     string
	act      string // JavaScript that starts the navigation
	path     string
	rows     int    // rows on the page shown, -1 for a page without rows
	render   string // detail.render
	requests string // the page requests, joined by ", "
}

// viewNavRun arms the driver, runs step's action, and checks the event,
// the page shown and the requests the server saw.
func viewNavRun(t *testing.T, c *cdp, s *viewNavServer, step viewNavStep) {
	t.Helper()
	s.take()
	c.evaluate(`perfArm(location.origin + ` + strconv.Quote(step.path) + `); ` + step.act + `; "ok"`)
	var got perfViewsSample
	if err := json.Unmarshal([]byte(c.evaluate(`perfSample`)), &got, json.MatchCaseInsensitiveNames(true)); err != nil {
		t.Fatal(err)
	}
	render := "none"
	if got.Render != nil {
		render = *got.Render
	}
	if got.TimedOut || got.Swap != "page" || render != step.render {
		t.Errorf("%s: swap %q, render %s, timed out %v; want page, %s", step.name, got.Swap, render, got.TimedOut, step.render)
	}
	want := fmt.Sprintf(`["%s",%d,"kept"]`, step.path, step.rows)
	if shown := c.evaluate(`[location.pathname, document.querySelectorAll("ul.rows > li").length || -1, document.querySelector("nav").dataset.mark]`); shown != want {
		t.Errorf("%s: path, rows, mark = %s, want %s", step.name, shown, want)
	}
	if seen := strings.Join(s.take(), ", "); seen != step.requests {
		t.Errorf("%s: page requests %q, want %q", step.name, seen, step.requests)
	}
}

// viewNavLoaded waits until the page has loaded a view module since the
// last navigation started (the driver clears the resource timings at the
// click), then for the load of the route of the page on screen to settle,
// its checks and code module included (navigateView.js loadModule).
func viewNavLoaded(t *testing.T, c *cdp) {
	t.Helper()
	if loaded := c.evaluate(`(async () => {
  const wait = (ms) => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ms); return promise; };
  for (let i = 0; i < 500; i++) {
    if (performance.getEntriesByType("resource").some((e) => e.name.includes("/view-") && e.responseEnd > 0)) {
      const url = new URL("navigateView.js", document.querySelector('script[type="module"][src$="/runtime.js"]').src);
      const views = await (await import(url)).viewsOf(document);
      await views.loadModule(new URL(location.href));
      return true;
    }
    await wait(10);
  }
  return false;
})()`); loaded != "true" {
		t.Fatal("no view module loaded in 5 seconds")
	}
}

// TestGateViewNavigation: on the gate pages, with ui.ServerNavigation(false),
// a link to a page of the same route is rendered in the browser from one
// POST, the region's markup equal to the server's render of that page, in
// both directions and through back and forward; a POST answered with a
// plain 500 is made again as one GET; with the default, the same click is a
// server navigation of one GET.
func TestGateViewNavigation(t *testing.T) {
	ui.ServerNavigation(false)
	defer ui.ServerNavigation(true)
	s := &viewNavServer{}
	server := httptest.NewServer(s.wrap(gatetree.Handler()))
	defer server.Close()
	c, stop := openPage(t, server.URL+"/small")
	defer stop()
	c.call("Page.enable", map[string]any{})
	c.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": viewNavCatch})
	perfOpen(t, c, server.URL+"/rows/50")
	perfViewsInstalled(t, c)
	c.evaluate(perfViewsDriver + viewNavRegion + `document.querySelector("nav").dataset.mark = "kept"; "ok"`)
	click := func(id string) string { return `document.getElementById(` + strconv.Quote(id) + `).click()` }

	// The first navigation to the route goes through the server and loads
	// the route's view module (design-views-navigate.md decision 6), which
	// the next one waits for.
	viewNavRun(t, c, s, viewNavStep{"first, through the server", click("rows51"), "/rows/51", 51, "server", "GET /rows/51"})
	viewNavLoaded(t, c)
	for _, step := range []viewNavStep{
		{"view back to 50", click("rows50"), "/rows/50", 50, "browser", "POST /rows/50"},
		{"view to 51", click("rows51"), "/rows/51", 51, "browser", "POST /rows/51"},
	} {
		viewNavRun(t, c, s, step)
	}

	// The region the view rendered is the server's render of the page.
	response, err := http.Get(server.URL + "/rows/51")
	if err != nil {
		t.Fatal(err)
	}
	page, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	s.take()
	shown := viewNavNormalized(t, c.evaluate(`viewNavRegion(document)`))
	served := viewNavNormalized(t, c.evaluate(`viewNavRegion(new DOMParser().parseFromString(`+strconv.Quote(string(page))+`, "text/html"))`))
	if shown != served {
		t.Errorf("region rendered in the browser differs from the server's:\nbrowser %s\nserver  %s", shown, served)
	}
	if strings.Count(shown, `<li data-templstack-key=`) != 51 {
		t.Errorf("region does not hold 51 rows: %.300s", shown)
	}

	for _, step := range []viewNavStep{
		{"back", `history.back()`, "/rows/50", 50, "browser", "POST /rows/50"},
		{"forward", `history.forward()`, "/rows/51", 51, "browser", "POST /rows/51"},
		{"another route, through the server", click("item7"), "/item/7", -1, "server", "GET /item/7"},
	} {
		viewNavRun(t, c, s, step)
	}
	viewNavLoaded(t, c)
	viewNavRun(t, c, s, viewNavStep{"a page of another route, then", click("rows51"), "/rows/51", 51, "browser", "POST /rows/51"})
	s.failNext.Store(true)
	viewNavRun(t, c, s, viewNavStep{"a POST answered 500, then GET", click("rows500"), "/rows/500", 500, "server", "POST /rows/500, GET /rows/500"})
	if errors := c.evaluate(`viewNavErrors.filter((e) => !e.includes("the server renders it"))`); errors != "[]" {
		t.Errorf("errors in the page: %s", errors)
	}

	// The default: the same click is the server's, with no POST.
	ui.ServerNavigation(true)
	perfOpen(t, c, server.URL+"/rows/50")
	c.evaluate(perfViewsDriver + `document.querySelector("nav").dataset.mark = "kept"; "ok"`)
	s.take()
	for _, step := range []viewNavStep{
		{"server mode to 51", click("rows51"), "/rows/51", 51, "server", "GET /rows/51"},
		{"server mode to 50", click("rows50"), "/rows/50", 50, "server", "GET /rows/50"},
	} {
		viewNavRun(t, c, s, step)
	}
	if errors := c.evaluate(`viewNavErrors`); errors != "[]" {
		t.Errorf("errors in the page, server mode: %s", errors)
	}
}
