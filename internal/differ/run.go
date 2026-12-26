package differ

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// snap is the page region at one moment of a run (driver snapshot).
type snap struct {
	Raw    string  `json:"raw"`
	Markup *string `json:"markup"`
	Title  string  `json:"title"`
	Path   string  `json:"path"`
	// Kept are the keys of the elements with data-templstack-keep that
	// stayed the same nodes since the measured navigation began.
	Kept []string `json:"kept"`
}

// navigation is what templstack:navigate reported (driver follow).
type navigation struct {
	Swap     string  `json:"swap"`
	Render   *string `json:"render"`
	TimedOut bool    `json:"timedOut"`
	Added    bool    `json:"added"`
}

// outcome is one run of a page in one mode.
type outcome struct {
	failure string // why the run did not get to the end, "" when it did
	nav     navigation
	before  *snap  // the region once the navigation settled
	acted   string // what the interaction did, "" for none
	after   *snap  // the region once the interaction settled
	errors  []string
	// requests are the page requests of the measured navigation, as the
	// child recorded them.
	requests string
	// steps says how the warm-up went: what each step's navigation
	// reported, the requests it made, whether a view module loaded.
	steps []string
}

// render returns what templstack:navigate said rendered the page.
func (o outcome) render() string { return renderOf(o.nav) }

// renderOf returns what templstack:navigate said rendered the page of n.
func renderOf(n navigation) string {
	if n.Render == nil {
		return "none"
	}
	return *n.Render
}

// runPage runs the page at target in mode on a fresh server: it loads
// start as a document, navigates in place to target (the first navigation
// to a route only loads its view module, so a warm-up navigation and a back
// come first, in both modes alike: a link to target and one back to start), records the region, acts once and
// records it again. view is the target's view module (pages.js views), ""
// for none; a browser run fails when it does not load.
func runPage(c *cdp, mode, start, target, view string) (o outcome) {
	c.t.Helper()
	srv, err := startServer(c.t, mode, 2*time.Minute)
	if err != nil {
		return outcome{failure: err.Error()}
	}
	defer srv.stop()
	c.call("Network.clearBrowserCookies", map[string]any{})
	if !c.open(srv.url + start) {
		return outcome{failure: "the runtime was not ready on " + start + " after 20 seconds"}
	}
	// step runs expression into v; the first failure ends the run.
	step := func(what, expression string, v any) bool {
		if o.failure != "" {
			return false
		}
		if err := c.try(expression, v); err != nil {
			o.failure = what + ": " + err.Error()
		}
		return o.failure == ""
	}
	// navigate follows expression's navigation into nav, settled.
	navigate := func(what, expression string, nav *navigation) {
		if step(what, expression, nav) && nav.TimedOut {
			o.failure = what + ": no templstack:navigate in 20 seconds"
		}
		step(what+", settling", `differ.settle()`, nil)
	}
	var warm, back navigation
	step("driver", driverScript, nil)
	if mode == "browser" {
		// The view navigation starts once navigateView.js is loaded.
		var installed bool
		step("view navigation", `differ.installed()`, &installed)
		o.steps = append(o.steps, fmt.Sprintf("navigateView.js %v", installed))
	}
	srv.requests()
	navigate("warm-up navigation to "+target, `differ.follow(`+strconv.Quote(target)+`)`, &warm)
	o.steps = append(o.steps, fmt.Sprintf("warm-up %s/%s [%s]", renderOf(warm), warm.Swap, srv.requests()))
	if mode == "browser" && view != "" {
		var loaded bool
		step("view module", `differ.viewLoaded(`+strconv.Quote(view)+`)`, &loaded)
		o.steps = append(o.steps, fmt.Sprintf("view module %s loaded %v", view, loaded))
		if !loaded && o.failure == "" {
			o.failure = "the view module " + view + " of " + target + " did not load in 10 seconds"
		}
	}
	navigate("back to "+start, `differ.follow(`+strconv.Quote(start)+`)`, &back)
	o.steps = append(o.steps, fmt.Sprintf("back %s/%s [%s]", renderOf(back), back.Swap, srv.requests()))
	step("kept elements", `differ.markKept()`, nil)
	navigate("navigation to "+target, `differ.follow(`+strconv.Quote(target)+`)`, &o.nav)
	o.requests = srv.requests()
	if step("snapshot", `differ.snapshot()`, &o.before) && o.before != nil && len(o.before.Kept) > 0 {
		o.steps = append(o.steps, fmt.Sprintf("kept nodes %v", o.before.Kept))
	}
	if step("interaction", `differ.interact() ?? ""`, &o.acted) && o.acted != "" {
		step("settling after the interaction", `differ.settleInput()`, nil)
		step("snapshot after the interaction", `differ.snapshot()`, &o.after)
	}
	if err := c.try(`differErrors`, &o.errors); err != nil && o.failure == "" {
		o.failure = fmt.Sprintf("errors: %v", err)
	}
	return o
}

// shortErrors joins errors, each on one line and cut at 300 bytes, for the
// report.
func shortErrors(errors []string) string {
	var out []string
	for _, e := range errors {
		e = strings.Join(strings.Fields(e), " ")
		if len(e) > 300 {
			e = e[:300] + "…"
		}
		out = append(out, e)
	}
	return strings.Join(out, " | ")
}
