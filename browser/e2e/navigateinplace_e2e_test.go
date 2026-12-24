//go:build e2e

package e2e_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui/gen"
)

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
