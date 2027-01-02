//go:build e2e

package e2e_test

import (
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// firstDraft is the draft e2eFirst.save keeps, which every page renders,
// and firstLog what the server did, in order: "save TEXT" once a save is
// kept, "page PATH" or "prefetch PATH" once a page is answered.
var (
	firstMu    sync.Mutex
	firstDraft string
	firstLog   []string
	_          = ui.NewProc1("e2eFirst.save", func(cx *ui.Cx, text string) bool {
		time.Sleep(300 * time.Millisecond) // a save slower than a page
		firstMu.Lock()
		defer firstMu.Unlock()
		firstDraft = text
		firstLog = append(firstLog, "save "+text)
		return true
	})
)

// firstPage writes page name of mode (before: the leave handler has
// on.BeforeFetch; history: the same under the History driver; plain: it has
// not; plainHistory: neither, under the History driver): the draft the server holds, a field
// whose leave handler saves it, a link to the other page and one to this
// page, both fetched ahead on hover.
func firstPage(mode, name, draft string) string {
	marker := func(index, kind, target, payload string) string {
		return ` data-ts-` + leaveKey + `.` + index + `="` + html.EscapeString(leaveToken+" "+kind+" "+target+" "+payload) + `"`
	}
	trigger := map[string]string{"before": "leave/beforeFetch", "history": "leave/beforeFetch", "plain": "leave", "plainHistory": "leave"}[mode]
	head := `<script src="/e2e/recorder.js"></script>`
	if mode == "history" || mode == "plainHistory" {
		head += `<script>` + hideNavigationAPI + `</script>`
	}
	other := map[string]string{"one": "two", "two": "one"}[name]
	link := func(id, to string) string {
		return `<a id="` + id + `" href="/first/` + mode + `/` + to + `" style="display:block;padding:20px">` + to + `</a>`
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>` + name + `</title>` +
		head +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + leaveToken + `" data-templstack-build="leave1" data-templstack-head="leavehead"></script>` +
		`</head><body data-templstack-preload="hover"><main id="` + name + `">` +
		`<p id="shown">` + html.EscapeString(draft) + `</p>` + link("other", other) + link("same", name) +
		`<form` + marker("1", "t", trigger, `[[0,"t",""],"e2eFirst.save"]`) + `><input id="draft"` + marker("0", "e", "input", `[[0,"t",""]]`) + `></form>` +
		`</main></body></html>`
}

// firstServer serves the pages and forgets the draft and the log first.
func firstServer() *http.ServeMux {
	firstMu.Lock()
	firstDraft, firstLog = "", nil
	firstMu.Unlock()
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, anyBuild(ui.Assets()))
	mux.HandleFunc(ui.AssetsPath+"pages.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(`export default ["/first/{}/one","/first/{}/two"];`))
	})
	mux.HandleFunc("/e2e/recorder.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(recorder))
	})
	mux.HandleFunc("/first/{mode}/{page}", func(w http.ResponseWriter, r *http.Request) {
		mode, page := r.PathValue("mode"), r.PathValue("page")
		if (mode != "before" && mode != "history" && mode != "plain" && mode != "plainHistory") || (page != "one" && page != "two") {
			http.NotFound(w, r)
			return
		}
		firstMu.Lock()
		draft := firstDraft
		kind := "page"
		if r.Header.Get("X-Templstack-Prefetch") != "" {
			kind = "prefetch"
		}
		firstLog = append(firstLog, kind+" "+r.URL.Path)
		firstMu.Unlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "leave1")
		w.Write([]byte(firstPage(mode, page, draft)))
	})
	return mux
}

// TestLeaveBeforeFetchInTheBrowser types into the field, rests a real
// pointer on a link until the server answered its prefetch (the link to the
// page on screen is not fetched ahead), then clicks it:
// with on.BeforeFetch the destination, the other page or the same address,
// shows what was typed, every time, under both drivers, and is requested
// after the save; the
// prefetched copy is not used. Without the option the destination is the
// copy fetched before the save, so it shows the draft before it.
func TestLeaveBeforeFetchInTheBrowser(t *testing.T) {
	gen.RegisterScript(leaveKey, leaveExpressions)
	srv := loggedServer(t, firstServer())
	defer srv.Close()
	for _, c := range []struct {
		mode    string
		repeats int
	}{{"before", 10}, {"history", 10}, {"plain", 3}, {"plainHistory", 3}} {
		t.Run(c.mode, func(t *testing.T) {
			stale := 0
			page, stop := openPage(t, srv.URL+"/first/"+c.mode+"/one")
			defer stop()
			// The page list loads beside the runtime, after it is ready; until
			// then a hover fetches nothing ahead. The runtime imports the same
			// module, and sets the list a few microtasks after it evaluated.
			page.evaluate(`import("` + ui.AssetsPath + `pages.js").then(() => true)`)
			for i := range c.repeats {
				for _, id := range []string{"other", "same"} {
					text := fmt.Sprintf("%s %s %d", c.mode, id, i)
					shown := leaveFirstRun(t, page, c.mode, id, text)
					switch {
					case !strings.HasPrefix(c.mode, "plain") && shown != text:
						t.Errorf("%s: the destination shows %q, want %q", text, shown, text)
					case shown != text:
						stale++
					}
				}
			}
			if strings.HasPrefix(c.mode, "plain") && stale == 0 {
				t.Errorf("without on.BeforeFetch no destination showed the draft before the save")
			}
			t.Logf("%s: %d of %d destinations showed an earlier draft", c.mode, stale, 2*c.repeats)
		})
	}
}

// leaveFirstRun types text, hovers the link id until its prefetch was
// answered (other) or 150 ms (same), clicks it, and returns the draft the destination shows once it
// is on screen. With on.BeforeFetch it checks the server's order: the save,
// then the destination's request; without it, that the copy fetched ahead
// was used.
func leaveFirstRun(t *testing.T, c *cdp, mode, id, text string) string {
	t.Helper()
	c.evaluate(`(() => {
  const field = document.querySelector("#draft");
  field.value = ` + string(must(json.Marshal(text))) + `;
  field.dispatchEvent(new Event("input", { bubbles: true }));
  document.body.dataset.old = "";
})()`)
	var at struct{ X, Y float64 }
	if err := json.Unmarshal([]byte(c.evaluate(`(() => { const r = document.querySelector("#`+id+`").getBoundingClientRect(); return { X: r.x + r.width / 2, Y: r.y + r.height / 2 }; })()`)), &at); err != nil {
		t.Fatal(err)
	}
	path := strings.Trim(c.evaluate(`new URL(document.querySelector("#`+id+`").href).pathname`), `"`)
	firstMu.Lock()
	logged := len(firstLog)
	firstMu.Unlock()
	c.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": 1, "y": 1})
	c.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": at.X, "y": at.Y})
	since := func() []string {
		firstMu.Lock()
		defer firstMu.Unlock()
		return slices.Clone(firstLog[logged:])
	}
	// The page on screen is never fetched ahead: its own address is fetched
	// at the click.
	if id == "other" {
		waitFor(t, fmt.Sprintf("%s: the prefetch, logged after entry %d", text, logged), func() bool { return slices.Contains(since(), "prefetch "+path) })
	} else {
		time.Sleep(150 * time.Millisecond)
	}
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		c.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": at.X, "y": at.Y, "button": "left", "clickCount": 1})
	}
	waitFor(t, text+": the destination", func() bool { return c.evaluate(`document.body.dataset.old === undefined`) == "true" })
	var shown string
	if err := json.Unmarshal([]byte(c.evaluate(`document.querySelector("#shown").textContent`)), &shown); err != nil {
		t.Fatal(err)
	}
	log := since()
	saved, fetched := slices.Index(log, "save "+text), slices.Index(log, "page "+path)
	switch {
	case !strings.HasPrefix(mode, "plain"):
		if saved < 0 || fetched < saved {
			t.Errorf("%s: the server's order is %q, want the save before the page", text, log)
		}
	case id == "other":
		// Without the option the navigation claims the copy fetched ahead
		// for its destination as it begins, under both drivers: the leave
		// handler's call forgets the other fetched pages, not that copy.
		if fetched >= 0 {
			t.Errorf("%s: the server's order is %q, want the prefetched copy used, no second request", text, log)
		}
	case fetched < 0 || (saved >= 0 && saved < fetched):
		// The page on screen is never fetched ahead: its own address is
		// requested at the click, before the slow save completes.
		t.Errorf("%s: the server's order is %q, want the page requested before the save", text, log)
	}
	return shown
}

// waitFor polls done every 25 ms for up to 10 seconds (testscale); a timeout
// reports the server's log.
func waitFor(t *testing.T, what string, done func() bool) {
	t.Helper()
	polls := int(testscale.Limit(10*time.Second) / (25 * time.Millisecond))
	for i := 0; !done(); i++ {
		if i == polls {
			firstMu.Lock()
			defer firstMu.Unlock()
			t.Fatalf("timed out waiting for %s; the server's log: %q", what, firstLog)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// must returns v and panics on err.
func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}
