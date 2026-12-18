//go:build e2e

package gatenav_test

// The fetch a press starts (prefetch.js, trigger press): a mouse's primary
// button going down on a link followed in place fetches its page as a
// prefetch, which the click on release uses. TestPrefetchOnPress checks it
// in headless Chrome; TestPerfPress measures what it saves, only when asked:
//
//	TEMPLSTACK_PERF=1 CAP_TIMEOUT=2400 scripts/e2e.sh -run TestPerfPress -v -timeout=30m
//
// PERF_ROUNDS is the timed navigations of a cell (default 15), after two
// that warm up; PERF_PRESS_MS the time the button stays down (default 80).
// The timer starts at the click, which Chrome dispatches on the release:
// what the visitor feels starts there.

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"text/tabwriter"
	"time"

	gatetree "github.com/yspoof/templstack/internal/gate"
)

// perfPressRequests records the page requests of navigations in place the
// server saw: their paths, and whether each was a prefetch.
type perfPressRequests struct {
	mu       sync.Mutex
	paths    []string
	prefetch []bool
}

func (r *perfPressRequests) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("X-Templstack-Navigate") != "" {
			r.mu.Lock()
			r.paths = append(r.paths, req.URL.Path)
			r.prefetch = append(r.prefetch, req.Header.Get("X-Templstack-Prefetch") == "1")
			r.mu.Unlock()
		}
		next.ServeHTTP(w, req)
	})
}

// counts returns how many page requests were seen, and how many of them
// were prefetches.
func (r *perfPressRequests) counts() (all, prefetches int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.prefetch {
		if p {
			prefetches++
		}
	}
	return len(r.paths), prefetches
}

// perfPressPreload sets data-templstack-preload on the html element: "off"
// turns the press's fetch off, "" leaves the default.
func perfPressPreload(c *cdp, value string) {
	if value == "" {
		c.evaluate(`document.documentElement.removeAttribute("data-templstack-preload"); "ok"`)
		return
	}
	c.evaluate(fmt.Sprintf(`document.documentElement.setAttribute("data-templstack-preload", %q); "ok"`, value))
}

// perfPressClick moves the mouse to the link with id, presses the left
// button, keeps it down for hold, and releases it.
func perfPressClick(c *cdp, id string, hold time.Duration) {
	var at []float64
	if err := json.Unmarshal([]byte(c.evaluate(fmt.Sprintf(`(() => {
  const r = document.getElementById(%q).getBoundingClientRect();
  return [r.x + r.width / 2, r.y + r.height / 2];
})()`, id))), &at); err != nil || len(at) != 2 {
		c.t.Fatalf("link %s: %v %v", id, at, err)
	}
	c.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": at[0], "y": at[1]})
	c.call("Input.dispatchMouseEvent", map[string]any{"type": "mousePressed", "x": at[0], "y": at[1], "button": "left", "buttons": 1, "clickCount": 1})
	time.Sleep(hold)
	c.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseReleased", "x": at[0], "y": at[1], "button": "left", "buttons": 0, "clickCount": 1})
}

// perfPressNavigate follows the link with id, to the page at target, with
// a press of hold, and returns what the driver (perfViewsDriver) saw.
func perfPressNavigate(c *cdp, id, target string, hold time.Duration) perfViewsSample {
	c.t.Helper()
	c.evaluate(fmt.Sprintf(`perfArm(%q)`, target))
	perfPressClick(c, id, hold)
	var s perfViewsSample
	if err := json.Unmarshal([]byte(c.evaluate(`perfSample`)), &s, json.MatchCaseInsensitiveNames(true)); err != nil {
		c.t.Fatal(err)
	}
	time.Sleep(60 * time.Millisecond) // whatever the page still does after the event
	return s
}

// TestPrefetchOnPress: a press of 80 ms on a link sends one page request,
// a prefetch, and the click on release shows the page in place with it.
func TestPrefetchOnPress(t *testing.T) {
	requests := &perfPressRequests{}
	server := httptest.NewServer(requests.wrap(gatetree.Handler()))
	defer server.Close()
	c, stop := openPage(t, server.URL+"/rows/50")
	defer stop()
	c.evaluate(perfViewsDriver + `"ok"`)
	c.evaluate(`document.querySelector("nav").dataset.mark = "kept"; "ok"`)
	s := perfPressNavigate(c, "rows51", server.URL+"/rows/51", 80*time.Millisecond)
	if s.TimedOut || s.Swap != "page" {
		t.Errorf("swap %q (timed out %v), want page", s.Swap, s.TimedOut)
	}
	if got := c.evaluate(`[location.pathname, document.querySelectorAll("ul.rows > li").length, document.querySelector("nav").dataset.mark]`); got != `["/rows/51",51,"kept"]` {
		t.Errorf("path, rows, mark = %s", got)
	}
	requests.mu.Lock()
	defer requests.mu.Unlock()
	if fmt.Sprint(requests.paths, requests.prefetch) != "[/rows/51] [true]" {
		t.Errorf("page requests %v, prefetch %v: want one, a prefetch", requests.paths, requests.prefetch)
	}
}

// perfPressResult is what a cell measured with the press's fetch on or off.
type perfPressResult struct{ click, frame []float64 }

// perfPressRun measures one cell with preload ("off" or the default) and
// checks that each navigation made exactly one page request, a prefetch
// when the press fetches.
func perfPressRun(t *testing.T, c *cdp, base string, cell perfViewsCell, preload string, rounds int, hold time.Duration, requests *perfPressRequests) perfPressResult {
	t.Helper()
	c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": 1})
	c.call("Network.emulateNetworkConditions", map[string]any{"offline": false, "latency": 0, "downloadThroughput": -1, "uploadThroughput": -1})
	perfOpen(t, c, base+cell.pair.start)
	c.evaluate(perfViewsDriver + `"ok"`)
	c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": cell.cpu})
	c.call("Network.emulateNetworkConditions", map[string]any{"offline": false, "latency": cell.net.latency, "downloadThroughput": cell.net.down, "uploadThroughput": cell.net.up})
	all, prefetches := requests.counts()
	var result perfPressResult
	for i := range perfViewsWarmups + rounds {
		perfPressPreload(c, preload)
		id := cell.pair.ids[i%2]
		s := perfPressNavigate(c, id, base+cell.pair.paths[i%2], hold)
		if s.TimedOut || s.Swap != "page" {
			t.Fatalf("%s, %s: swap %q (timed out %v), want page", cell.pair.name, id, s.Swap, s.TimedOut)
		}
		if i >= perfViewsWarmups {
			result.click = append(result.click, s.T1-s.T0)
			result.frame = append(result.frame, s.T2-s.T0)
		}
	}
	navigations := perfViewsWarmups + rounds
	wantPrefetches := navigations
	if preload == "off" {
		wantPrefetches = 0
	}
	afterAll, afterPrefetches := requests.counts()
	if afterAll-all != navigations || afterPrefetches-prefetches != wantPrefetches {
		t.Fatalf("%s, %s, preload %q: %d page requests, %d prefetches, want %d and %d", cell.pair.name, cell.net.name, preload, afterAll-all, afterPrefetches-prefetches, navigations, wantPrefetches)
	}
	return result
}

func TestPerfPress(t *testing.T) {
	if os.Getenv("TEMPLSTACK_PERF") == "" {
		t.Skip("set TEMPLSTACK_PERF=1 to measure")
	}
	rounds := perfEnv("PERF_ROUNDS", 15)
	hold := time.Duration(perfEnv("PERF_PRESS_MS", 80)) * time.Millisecond
	load := func() string {
		text, _ := os.ReadFile("/proc/loadavg")
		return strings.Join(strings.Fields(string(text))[:3], " ")
	}
	requests := &perfPressRequests{}
	server := httptest.NewServer(requests.wrap(gatetree.Handler()))
	defer server.Close()
	c, stop := openPageFor(t, server.URL+"/rows/50", time.Hour)
	defer stop()
	c.call("Network.enable", map[string]any{})
	defer c.call("Emulation.setCPUThrottlingRate", map[string]any{"rate": 1})

	var report strings.Builder
	fmt.Fprintf(&report, "load before: %s\n", load())
	fmt.Fprintf(&report, "click (release) -> templstack:navigate, ms: median [min-max] of %d navigations after %d warm-ups, button down %v\n", rounds, perfViewsWarmups, hold)
	w := tabwriter.NewWriter(&report, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "pages\tcpu\tnetwork\twithout click\twith click\twithout frame\twith frame\twith/without click\t")
	for _, pair := range perfViewsPairs[:2] {
		for _, net := range perfViewsNetworks {
			cell := perfViewsCell{pair, 1, net}
			off := perfPressRun(t, c, server.URL, cell, "off", rounds, hold, requests)
			on := perfPressRun(t, c, server.URL, cell, "", rounds, hold, requests)
			fmt.Fprintf(w, "%s\t%dx\t%s\t%s\t%s\t%s\t%s\t%.2f\t\n", pair.name, cell.cpu, net.name,
				perfViewsMedian(off.click), perfViewsMedian(on.click), perfViewsMedian(off.frame), perfViewsMedian(on.frame),
				perfViewsMedianOf(on.click)/perfViewsMedianOf(off.click))
		}
	}
	c.call("Network.emulateNetworkConditions", map[string]any{"offline": false, "latency": 0, "downloadThroughput": -1, "uploadThroughput": -1})
	w.Flush()
	fmt.Fprintf(&report, "load after: %s\n", load())
	t.Log("\n" + report.String())
}
