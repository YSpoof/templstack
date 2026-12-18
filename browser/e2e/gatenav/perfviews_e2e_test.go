//go:build e2e

package gatenav_test

// TestPerfViews measures what a navigation in place costs, from the click to
// the page swapped, on the gate pages (internal/gate: a layout, /rows/{n},
// /item/{id}, /small), in the two ways a page may be shown: "server" (the
// browser fetches the page's HTML, ui.ServerNavigation(true), the default)
// and "view" (the browser fetches the page's data and renders it itself,
// ui.ServerNavigation(false), a mode a build may not have yet). It is the
// measurement of gate 3 of the page views: an uncached view navigation must
// be no slower than a server navigation, at 1x CPU. It runs only when asked:
//
//	TEMPLSTACK_PERF=1 CAP_TIMEOUT=2400 scripts/e2e.sh -run TestPerfViews -v -timeout=30m
//
// PERF_ROUNDS is the timed navigations of a cell (default 15), after two
// that warm up. A cell is a pair of pages, a CPU rate and a network.
//
// Timing, all in the page's clock: t0 is the click (a listener in the
// capture phase on the document, for a click Chrome dispatched from a mouse
// press and release sent over the protocol); t1 is templstack:navigate,
// which the runtime dispatches once the swap is done and the page bound
// (and, with a view transition or a Navigation API transition, finished);
// t2 is the first animation frame after t1. The fetch is the navigation's
// PerformanceResourceTiming entry: requestStart to responseEnd, network and
// server; browser work is t1-t0 less the fetch. A navigation that came from
// the cache (no bytes transferred, a prefetch the pointer's rest caused)
// fails the run: every measured navigation is uncached.

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"text/tabwriter"
	"time"

	gatetree "github.com/yspoof/templstack/internal/gate"
	"github.com/yspoof/templstack/ui"
)

// perfViewsWarmups are the navigations of a cell before the timed ones.
const perfViewsWarmups = 2

// perfViewsDriver arms one sample: it listens for the click and for the
// navigation that follows, and leaves in perfSample a promise of the times
// and of what the event reported. A navigation that does not end in 20
// seconds ends the sample with timedOut. perfViews collects the view
// modules the page loaded since the driver was installed.
const perfViewsDriver = `globalThis.perfViews = new Set();
new PerformanceObserver((list) => {
  for (const e of list.getEntries()) if (e.name.includes("/view-")) perfViews.add(e.name);
}).observe({ type: "resource" });
globalThis.perfArm = (target) => {
  const { promise, resolve } = Promise.withResolvers();
  const sample = { t0: 0, t1: 0, t2: 0, render: null, swap: "", timedOut: false };
  const giveUp = setTimeout(() => resolve({ ...sample, timedOut: true }), 20000);
  document.addEventListener("click", () => {
    performance.clearResourceTimings();
    sample.t0 = performance.now();
  }, { capture: true, once: true });
  document.addEventListener("templstack:navigate", (event) => {
    sample.t1 = performance.now();
    sample.swap = event.detail.swap;
    sample.render = event.detail.render ?? null;
    requestAnimationFrame(() => {
      sample.t2 = performance.now();
      clearTimeout(giveUp);
      const entry = performance.getEntriesByType("resource").filter((e) => e.name === target && e.initiatorType === "fetch").at(-1);
      resolve({ ...sample, fetch: entry ? entry.responseEnd - entry.requestStart : -1, transferred: entry ? entry.transferSize : -1 });
    });
  }, { once: true });
  globalThis.perfSample = promise;
};`

// perfViewsSample is what the driver reports of one navigation.
type perfViewsSample struct {
	T0, T1, T2  float64
	Render      *string
	Swap        string
	TimedOut    bool
	Fetch       float64
	Transferred float64
}

// perfViewsPair is two pages the cell navigates between, the first one
// shown at the start: the links in the gate layout, by id, and the paths they
// lead to, from the first page to the second and back.
type perfViewsPair struct {
	name, start string
	ids, paths  [2]string
	routes      int // the routes of the two pages: the view modules they load
}

var perfViewsPairs = []perfViewsPair{
	{"rows 50 <-> 51", "/rows/50", [2]string{"rows51", "rows50"}, [2]string{"/rows/51", "/rows/50"}, 1},
	{"rows 500 <-> 501", "/rows/500", [2]string{"rows501", "rows500"}, [2]string{"/rows/501", "/rows/500"}, 1},
	{"small <-> item 7", "/small", [2]string{"item7", "small"}, [2]string{"/item/7", "/small"}, 2},
}

// perfViewsNetwork is a network condition: latency in ms, throughput in
// bytes per second, -1 for no limit; unthrottled is the plain localhost.
type perfViewsNetwork struct {
	name        string
	latency     int
	down, up    int
	unthrottled bool
}

var perfViewsNetworks = []perfViewsNetwork{
	{name: "localhost", down: -1, up: -1, unthrottled: true},
	{name: "40ms 10/5Mbit", latency: 40, down: 10_000_000 / 8, up: 5_000_000 / 8},
}

// perfViewsMode is a way of showing a page: the server's, the view's.
type perfViewsMode struct {
	name       string
	serverOnly bool
	render     string // what templstack:navigate reports in detail.render
}

var perfViewsModes = []perfViewsMode{
	{"server", true, "server"},
	{"view", false, "browser"},
}

// perfViewsCell is a pair of pages under a CPU rate and a network.
type perfViewsCell struct {
	pair perfViewsPair
	cpu  int
	net  perfViewsNetwork
}

// perfViewsResult is what a cell measured in a mode: its samples, or the
// reason it has none.
type perfViewsResult struct {
	reason                    string
	click, frame, fetch, work []float64
}

// perfViewsRequests counts what the server saw, for the checks that the
// navigations measured were not fetched ahead.
type perfViewsRequests struct{ prefetches atomic.Int64 }

func (r *perfViewsRequests) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("X-Templstack-Prefetch") != "" {
			r.prefetches.Add(1)
		}
		next.ServeHTTP(w, req)
	})
}

// perfViewsClick moves the mouse straight to the link with id and clicks it
// at once: the pointer does not rest on the link long enough for the
// prefetch to start.
func perfViewsClick(c *cdp, id string) {
	var at []float64
	if err := json.Unmarshal([]byte(c.evaluate(fmt.Sprintf(`(() => {
  const r = document.getElementById(%q).getBoundingClientRect();
  return [r.x + r.width / 2, r.y + r.height / 2];
})()`, id))), &at); err != nil || len(at) != 2 {
		c.t.Fatalf("link %s: %v %v", id, at, err)
	}
	c.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": at[0], "y": at[1]})
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		c.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": at[0], "y": at[1], "button": "left", "buttons": 1, "clickCount": 1})
	}
}

// perfViewsNavigate follows the link with id, to the page at target, and
// returns what the driver saw.
func perfViewsNavigate(c *cdp, id, target string) perfViewsSample {
	c.t.Helper()
	perfPressPreload(c, "off") // the press would fetch the page ahead
	c.evaluate(fmt.Sprintf(`perfArm(%q)`, target))
	perfViewsClick(c, id)
	var s perfViewsSample
	if err := json.Unmarshal([]byte(c.evaluate(`perfSample`)), &s, json.MatchCaseInsensitiveNames(true)); err != nil {
		c.t.Fatal(err)
	}
	time.Sleep(60 * time.Millisecond) // whatever the page still does after the event
	return s
}

// perfViewsRun measures one cell in one mode: it opens the pair's first page,
// applies the cell's conditions, navigates the warm-ups and the timed
// rounds, and returns the samples, or the reason there are none.
func perfViewsRun(t *testing.T, c *cdp, base string, cell perfViewsCell, mode perfViewsMode, rounds int, requests *perfViewsRequests) perfViewsResult {
	t.Helper()
	c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": 1})
	c.call("Network.emulateNetworkConditions", map[string]any{"offline": false, "latency": 0, "downloadThroughput": -1, "uploadThroughput": -1})
	perfOpen(t, c, base+cell.pair.start)
	if !mode.serverOnly {
		perfViewsInstalled(t, c)
	}
	c.evaluate(perfViewsDriver + `"ok"`)
	c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": cell.cpu})
	c.call("Network.emulateNetworkConditions", map[string]any{"offline": false, "latency": cell.net.latency, "downloadThroughput": cell.net.down, "uploadThroughput": cell.net.up})
	var result perfViewsResult
	prefetched := requests.prefetches.Load()
	for i := range perfViewsWarmups + rounds {
		if i == perfViewsWarmups && !mode.serverOnly {
			perfViewsLoaded(t, c, cell.pair.routes)
		}
		id := cell.pair.ids[i%2]
		s := perfViewsNavigate(c, id, base+cell.pair.paths[i%2])
		switch {
		case s.TimedOut:
			t.Fatalf("%s, %s, %dx: %s: no templstack:navigate in 20 seconds", mode.name, cell.pair.name, cell.cpu, id)
		case s.Swap != "page":
			t.Errorf("%s, %s: %s: swap %q, want page", mode.name, cell.pair.name, id, s.Swap)
		case i < perfViewsWarmups:
			// The first navigation to a route goes through the server and
			// loads its view module (design-views-navigate.md decision 6).
			continue
		case s.Render == nil && !mode.serverOnly:
			return perfViewsResult{reason: "view mode: not available on this build"}
		case s.Render != nil && *s.Render != mode.render:
			return perfViewsResult{reason: "not a " + mode.name + " navigation: render " + *s.Render}
		case s.Transferred == 0:
			t.Fatalf("%s, %s: %s: answered from the cache", mode.name, cell.pair.name, id)
		case s.Fetch < 0:
			t.Fatalf("%s, %s: %s: no resource timing for the navigation's fetch", mode.name, cell.pair.name, id)
		}
		if i < perfViewsWarmups {
			continue
		}
		result.click = append(result.click, s.T1-s.T0)
		result.frame = append(result.frame, s.T2-s.T0)
		result.fetch = append(result.fetch, s.Fetch)
		result.work = append(result.work, s.T1-s.T0-s.Fetch)
	}
	if n := requests.prefetches.Load() - prefetched; n != 0 {
		t.Fatalf("%s, %s: %d prefetches: the navigations were not all uncached", mode.name, cell.pair.name, n)
	}
	return result
}

// perfViewsInstalled waits until the page has loaded the view navigation
// (navigateView.js), which navigatePage.js imports once the page list names
// views: a click before it is a server navigation that loads no view
// module.
func perfViewsInstalled(t *testing.T, c *cdp) {
	t.Helper()
	if loaded := c.evaluate(`(async () => {
  const wait = (ms) => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ms); return promise; };
  for (let i = 0; i < 1000; i++) {
    if (performance.getEntriesByType("resource").some((e) => e.name.endsWith("/navigateView.js") && e.responseEnd > 0)) {
      await wait(200);
      return true;
    }
    await wait(10);
  }
  return false;
})()`); loaded != "true" {
		t.Fatal("the view navigation did not load in 10 seconds")
	}
}

// perfViewsLoaded waits until the page has loaded the view modules of
// routes routes, and a little more for their checks and code modules.
func perfViewsLoaded(t *testing.T, c *cdp, routes int) {
	t.Helper()
	if loaded := c.evaluate(fmt.Sprintf(`(async () => {
  const wait = (ms) => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ms); return promise; };
  for (let i = 0; i < 1000 && perfViews.size < %d; i++) await wait(10);
  await wait(200);
  return perfViews.size;
})()`, routes)); loaded != strconv.Itoa(routes) {
		t.Fatalf("view modules loaded: %s, want %d", loaded, routes)
	}
}

// perfViewsMedian formats samples as "median [min-max]".
func perfViewsMedian(samples []float64) string {
	s := slices.Sorted(slices.Values(samples))
	return fmt.Sprintf("%.1f [%.1f-%.1f]", s[len(s)/2], s[0], s[len(s)-1])
}

// perfViewsMedianOf returns the median of samples.
func perfViewsMedianOf(samples []float64) float64 {
	s := slices.Sorted(slices.Values(samples))
	return s[len(s)/2]
}

func TestPerfViews(t *testing.T) {
	if os.Getenv("TEMPLSTACK_PERF") == "" {
		t.Skip("set TEMPLSTACK_PERF=1 to measure")
	}
	rounds := perfEnv("PERF_ROUNDS", 15)
	requests := &perfViewsRequests{}
	server := httptest.NewServer(requests.wrap(gatetree.Handler()))
	defer server.Close()
	defer ui.ServerNavigation(true)
	c, stop := openPageFor(t, server.URL+"/rows/50", time.Hour)
	defer stop()
	c.call("Network.enable", map[string]any{})
	defer c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": 1})

	var cells []perfViewsCell
	for _, pair := range perfViewsPairs {
		for _, cpu := range []int{1, 4} {
			for _, net := range perfViewsNetworks {
				cells = append(cells, perfViewsCell{pair, cpu, net})
			}
		}
	}
	results := make(map[string][]perfViewsResult)
	for _, mode := range perfViewsModes {
		ui.ServerNavigation(mode.serverOnly)
		for _, cell := range cells {
			results[mode.name] = append(results[mode.name], perfViewsRun(t, c, server.URL, cell, mode, rounds, requests))
		}
	}
	c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": 1})
	c.call("Network.emulateNetworkConditions", map[string]any{"offline": false, "latency": 0, "downloadThroughput": -1, "uploadThroughput": -1})

	var report strings.Builder
	fmt.Fprintf(&report, "click -> swapped, ms: median [min-max] of %d uncached navigations after %d warm-ups\n", rounds, perfViewsWarmups)
	fmt.Fprintf(&report, "click = click to templstack:navigate; frame = click to the next animation frame; fetch = request start to response end; work = click less fetch\n")
	w := tabwriter.NewWriter(&report, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "pages\tcpu\tnetwork\tserver click\tserver frame\tserver fetch\tserver work\tview click\tview frame\tview fetch\tview work\tview/server click\t")
	for i, cell := range cells {
		server, view := results["server"][i], results["view"][i]
		columns := func(r perfViewsResult) string {
			if r.reason != "" {
				return "-\t-\t-\t-"
			}
			return strings.Join([]string{perfViewsMedian(r.click), perfViewsMedian(r.frame), perfViewsMedian(r.fetch), perfViewsMedian(r.work)}, "\t")
		}
		ratio := "-"
		if server.reason == "" && view.reason == "" {
			ratio = fmt.Sprintf("%.2f", perfViewsMedianOf(view.click)/perfViewsMedianOf(server.click))
		}
		fmt.Fprintf(w, "%s\t%dx\t%s\t%s\t%s\t%s\t%s\t\n", cell.pair.name, cell.cpu, cell.net.name, columns(server), columns(view), ratio, view.reason)
	}
	w.Flush()
	for _, pair := range []string{"rows 500 <-> 501", "rows 50 <-> 51"} {
		fmt.Fprintf(&report, "gate 3: view <= server at 1x, localhost, %s: %s\n", pair, perfViewsGate(cells, results, pair))
	}
	t.Log("\n" + report.String())
}

// perfViewsGate decides the gate for pair at 1x on localhost: pass when the
// view's median click -> navigate is no more than the server's, fail when
// it is more, not available when the view navigation did not run.
func perfViewsGate(cells []perfViewsCell, results map[string][]perfViewsResult, pair string) string {
	for i, cell := range cells {
		if cell.pair.name != pair || cell.cpu != 1 || !cell.net.unthrottled {
			continue
		}
		server, view := results["server"][i], results["view"][i]
		switch {
		case view.reason != "" || server.reason != "":
			return "not available (" + perfViewsReason(server, view) + ")"
		case perfViewsMedianOf(view.click) <= perfViewsMedianOf(server.click):
			return "pass"
		default:
			return "fail"
		}
	}
	return "not available (no such cell)"
}

// perfViewsReason names the reason a pair of results has no comparison.
func perfViewsReason(server, view perfViewsResult) string {
	if server.reason != "" {
		return "server: " + server.reason
	}
	return view.reason
}

// TestGateNavigatesInPlace is the measurement's smoke test: in headless
// Chrome the gate's links move between two pages of one route as a region
// swap, with no document load, in each direction.
func TestGateNavigatesInPlace(t *testing.T) {
	server := httptest.NewServer(gatetree.Handler())
	defer server.Close()
	c, stop := openPage(t, server.URL+"/rows/50")
	defer stop()
	c.evaluate(perfViewsDriver + `"ok"`)
	for _, step := range []struct {
		id, path string
		rows     int
	}{{"rows51", "/rows/51", 51}, {"rows50", "/rows/50", 50}} {
		c.evaluate(`document.querySelector("nav").dataset.mark = "kept"; perfArm(location.origin + ` + fmt.Sprintf("%q", step.path) + `)`)
		perfViewsClick(c, step.id)
		var s perfViewsSample
		if err := json.Unmarshal([]byte(c.evaluate(`perfSample`)), &s, json.MatchCaseInsensitiveNames(true)); err != nil {
			t.Fatal(err)
		}
		if s.TimedOut || s.Swap != "page" {
			t.Errorf("%s: swap %q (timed out %v), want page", step.id, s.Swap, s.TimedOut)
		}
		if got := c.evaluate(`[location.pathname, document.querySelectorAll("ul.rows > li").length, document.querySelector("nav").dataset.mark]`); got != fmt.Sprintf(`["%s",%d,"kept"]`, step.path, step.rows) {
			t.Errorf("%s: path, rows, mark = %s", step.id, got)
		}
	}
}
