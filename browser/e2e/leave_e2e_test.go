//go:build e2e

package e2e_test

import (
	_ "embed"
	"encoding/json/v2"
	"html"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed leaveE2e.js
var leaveDriver string

// leaveKey is the script key of this test's expression table: 0 writes the
// field's text into its signal, 1 is the leave handler, which saves it.
const leaveKey = "e2e1ea7e"

const leaveExpressions = `[` +
	`[(s) => (e) => { s.set(e.value()); }, ["st"]],` +
	`[(s, p) => async () => { (await p.call(s.get())); }, ["st", "p"]]` +
	`]`

const leaveToken = "LEAVETOKENLEAVETOKENLEAVE1"

// leaveSaved holds what e2eLeave.save completed, in order; a call whose
// request was aborted is marked so.
var (
	leaveMu    sync.Mutex
	leaveSaved []string
	_          = ui.NewProc1("e2eLeave.save", func(cx *ui.Cx, text string) bool {
		wait := 300 * time.Millisecond
		switch {
		case strings.Contains(text, "slow"):
			wait = 5 * time.Second // longer than the limit
		case strings.Contains(text, "wait"):
			wait = time.Second
		}
		select {
		case <-time.After(wait):
		case <-cx.Done():
			text += " aborted"
		}
		leaveMu.Lock()
		leaveSaved = append(leaveSaved, text)
		leaveMu.Unlock()
		return true
	})
)

// leavePage writes page one or two of mode (api, history, or click: the
// Navigation API without the driver script, for real input over the
// DevTools Protocol): a link to the other page and a form whose field is
// bound to a signal and whose leave handler saves it.
func leavePage(mode, name string) string {
	head := `<script src="/e2e/recorder.js"></script>`
	if mode == "history" {
		head += `<script>` + hideNavigationAPI + `</script>`
	}
	marker := func(index, kind, target, payload string) string {
		return ` data-ts-` + leaveKey + `.` + index + `="` + html.EscapeString(leaveToken+" "+kind+" "+target+" "+payload) + `"`
	}
	other := map[string]string{"one": "two", "two": "one"}[name]
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>` + name + `</title>` + head +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + leaveToken + `" data-templstack-build="leave1" data-templstack-head="leavehead"></script>` +
		leaveDriverScript(mode) + `</head><body><main id="` + name + `">` +
		`<a id="to" href="/leave/` + mode + `/` + other + `">` + other + `</a>` +
		`<form` + marker("1", "t", "leave", `[[0,"t",""],"e2eLeave.save"]`) + `><input id="draft"` + marker("0", "e", "input", `[[0,"t",""]]`) + `></form>` +
		`</main></body></html>`
}

// leaveDriverScript is the driver's script element, none in mode click.
func leaveDriverScript(mode string) string {
	if mode == "click" {
		return ""
	}
	return `<script type="module" src="/e2e/leave.js"></script>`
}

// leaveServer serves the pages, the driver and what was saved, which it
// forgets first: each run of a test starts with nothing saved.
func leaveServer() *http.ServeMux {
	leaveMu.Lock()
	leaveSaved = nil
	leaveMu.Unlock()
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, anyBuild(ui.Assets()))
	mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/leave/{}/one","/leave/{}/two"];`))
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/leave.js", script(leaveDriver))
	mux.HandleFunc("/e2e/saved", func(w http.ResponseWriter, r *http.Request) {
		leaveMu.Lock()
		defer leaveMu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.MarshalWrite(w, append([]string{}, leaveSaved...))
	})
	mux.HandleFunc("/leave/{mode}/{page}", func(w http.ResponseWriter, r *http.Request) {
		mode, page := r.PathValue("mode"), r.PathValue("page")
		if (mode != "api" && mode != "history" && mode != "click") || (page != "one" && page != "two") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "leave1")
		w.Write([]byte(leavePage(mode, page)))
	})
	return mux
}

// TestLeaveHookInTheBrowser leaves a page in place, under each driver, by a
// link, by back, and by a link with a leave handler slower than the limit.
// The event's listener runs first and sees the old page's field; it appends
// "!" to the field, so the handler's call, which runs after it, saves the
// text with "!". The swap waits for the call (300 ms), at most 2 seconds;
// the slow call is not aborted and completes after the swap.
func TestLeaveHookInTheBrowser(t *testing.T) {
	gen.RegisterScript(leaveKey, leaveExpressions)
	for _, mode := range []string{"api", "history"} {
		t.Run(mode, func(t *testing.T) {
			seen := realTimeResult(t, leaveServer(), "/leave/"+mode+"/one")
			want := map[string]any{
				"api":   mode == "api",
				"loads": 1.0,
				// What the event's listener saw: the destination, and the old
				// page with its field and typed text.
				"events": []any{
					"/leave/" + mode + "/two one " + mode + " first",
					"/leave/" + mode + "/one two " + mode + " second",
					"/leave/" + mode + "/two one " + mode + " slow",
				},
				"paths": []any{"/leave/" + mode + "/two", "/leave/" + mode + "/one", "/leave/" + mode + "/two"},
				// What the server had saved when each destination was shown.
				"savedAtShow": []any{
					[]any{mode + " first!"},
					[]any{mode + " first!", mode + " second!"},
					[]any{mode + " first!", mode + " second!"},
				},
				"waited":      []any{true, true},
				"slowLimited": true,
				"savedAtEnd":  []any{mode + " first!", mode + " second!", mode + " slow!"},
				"errors":      []any{},
			}
			for key, value := range want {
				if !reflect.DeepEqual(seen[key], value) {
					t.Errorf("%s: saw %#v, want %#v", key, seen[key], value)
				}
			}
			for key, value := range seen {
				if _, ok := want[key]; !ok {
					t.Errorf("unexpected %s: %#v (took %v)", key, value, seen["ms"])
				}
			}
		})
	}
}

// TestLeaveOnceOnSecondClickInTheBrowser clicks a link with real input
// under the Navigation API, and clicks it again while the leave handler's
// save (1 second) holds the swap: the second navigation replaces the first
// and the leave runs once (review finding 2 of add-leave-hook).
func TestLeaveOnceOnSecondClickInTheBrowser(t *testing.T) {
	gen.RegisterScript(leaveKey, leaveExpressions)
	srv := httptest.NewServer(leaveServer())
	defer srv.Close()
	c, stop := openPage(t, srv.URL+"/leave/click/one")
	defer stop()
	time.Sleep(500 * time.Millisecond) // the page list
	c.evaluate(`(() => {
  globalThis.e2eLeaves = 0;
  document.addEventListener("templstack:leave", () => globalThis.e2eLeaves++);
  const field = document.querySelector("#draft");
  field.value = "click wait";
  field.dispatchEvent(new Event("input", { bubbles: true }));
  return typeof navigation;
})()`)
	click := func() {
		var at struct{ X, Y float64 }
		if err := json.Unmarshal([]byte(c.evaluate(`(() => { const r = document.querySelector("#to").getBoundingClientRect(); return { X: r.x + r.width / 2, Y: r.y + r.height / 2 }; })()`)), &at); err != nil {
			t.Fatal(err)
		}
		for _, kind := range []string{"mousePressed", "mouseReleased"} {
			c.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": at.X, "y": at.Y, "button": "left", "clickCount": 1})
		}
	}
	click()
	time.Sleep(300 * time.Millisecond)
	if got := c.evaluate(`[document.querySelector("main").id, globalThis.e2eLeaves].join(" ")`); got != `"one 1"` {
		t.Fatalf("during the wait: page and leaves = %s, want \"one 1\"", got)
	}
	click() // during the wait
	for i := 0; c.evaluate(`document.querySelector("main")?.id`) != `"two"`; i++ {
		if i == 400 {
			t.Fatal("page two was not shown within 10 seconds")
		}
		time.Sleep(25 * time.Millisecond)
	}
	time.Sleep(1500 * time.Millisecond) // a second save would have completed
	leaveMu.Lock()
	var saved []string
	for _, text := range leaveSaved {
		if strings.HasPrefix(text, "click ") {
			saved = append(saved, text)
		}
	}
	leaveMu.Unlock()
	got := c.evaluate(`[location.pathname, globalThis.e2eLeaves, (globalThis.e2eErrors ?? []).length].join(" ")`)
	t.Logf("after the second click: %s, saved %q", got, saved)
	if got != `"/leave/click/two 1 0"` || !reflect.DeepEqual(saved, []string{"click wait"}) {
		t.Errorf("path, leaves, errors = %s and saved %q; want \"/leave/click/two 1 0\" and one save", got, saved)
	}
}
