//go:build e2e

package e2e_test

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/ui"
)

// shardHoldRecorder records, for the test, what happens inside the ticker:
// the DOM changes, the clicks on its button with the tick shown at each,
// and the framework's events about it.
const shardHoldRecorder = `
const ticker = document.querySelector(".ticker");
const tick = () => document.querySelector("#tick").textContent;
globalThis.e2e = { mutations: 0, clicks: [], before: 0, shards: 0, tick };
new MutationObserver((records) => (e2e.mutations += records.length)).observe(ticker, { subtree: true, childList: true, characterData: true, attributes: true });
ticker.addEventListener("click", (e) => e.target.closest("#press") && e2e.clicks.push(tick()));
document.addEventListener("templstack:beforeshard", () => e2e.before++);
document.addEventListener("templstack:shard", () => e2e.shards++);
`

var (
	shardHoldRenders atomic.Int64
	// shardHoldTicker has the name and the wrapper of the example's polled
	// shard, whose updates its events.js holds while a pointer is down.
	shardHoldTicker = ui.NewShard0("runtimeevents.ticker", func() templ.Component {
		n := strconv.FormatInt(shardHoldRenders.Add(1), 10)
		return rawHTML(func(ctx context.Context) string {
			return `<p id="tick">` + n + `</p><button id="press" type="button">press ` + n + `</button>`
		})
	}, ui.Every(time.Second))
)

// TestShardHoldInTheBrowser presses the ticker's button with a real pointer
// on a page running examples/runtime_events/events.js: while it is down a
// poll's answer is held and nothing inside the ticker changes; on release
// the click reaches its handler, then the update is applied. A press of
// the secondary button, or with Ctrl, holds nothing, and a contextmenu
// event releases a primary press's hold.
func TestShardHoldInTheBrowser(t *testing.T) {
	events, err := os.ReadFile("../../examples/runtime_events/events.js")
	if err != nil {
		t.Fatal(err)
	}
	page := inOrder(
		rawHTML(func(ctx context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Shard hold</title>`
		}),
		ui.Scripts(),
		rawHTML(func(ctx context.Context) string {
			return `<script type="module" src="/events.js"></script><script type="module" src="/e2e/recorder.js"></script></head>` +
				`<body><p class="trouble" hidden></p><div class="ticker">`
		}),
		shardHoldTicker.Component(),
		rawHTML(func(ctx context.Context) string { return `</div></body></html>` }),
	)
	// The runtime ends a hold by itself at holdLimit, and a press at
	// pressLimit. The page gets both as a day, past any wait that testscale
	// lengthens: only a release applies a held update.
	raised := map[string]string{}
	for name, limit := range map[string]string{"shardHold.js": "holdLimit = 5000", "press.js": "pressLimit = 10_000"} {
		source, err := os.ReadFile("../" + name)
		if err != nil {
			t.Fatal(err)
		}
		constant, _, _ := strings.Cut(limit, " = ")
		edited := strings.Replace(string(source), limit, constant+" = 86_400_000", 1)
		if edited == string(source) {
			t.Fatalf("%s: no %q to raise", name, limit)
		}
		raised[name] = edited
	}
	// By file name: ui.Scripts loads the runtime from a directory named by
	// its content.
	var served sync.Map
	assets := ui.Assets()
	mux := http.NewServeMux()
	mux.HandleFunc(ui.AssetsPath, func(w http.ResponseWriter, r *http.Request) {
		name := path.Base(r.URL.Path)
		if edited, ok := raised[name]; ok {
			served.Store(name, true)
			jsScript(edited)(w, r)
			return
		}
		assets.ServeHTTP(w, r)
	})
	mux.Handle("/events.js", jsScript(string(events)))
	mux.Handle("/e2e/recorder.js", jsScript(shardHoldRecorder))
	mux.Handle("GET /{$}", ui.Page(func(r *http.Request) templ.Component { return page }))
	srv := loggedServer(t, mux)
	defer srv.Close()

	c, stop := openPage(t, srv.URL+"/")
	defer stop()
	for name := range raised {
		if _, ok := served.Load(name); !ok {
			t.Fatalf("the page did not load %s with its limit raised", name)
		}
	}
	read := func(expression string, into any) {
		if err := json.Unmarshal([]byte(c.evaluate(expression)), into); err != nil {
			t.Fatal(err)
		}
	}
	var box struct{ X, Y float64 }
	read(`(() => { const r = document.querySelector("#press").getBoundingClientRect(); return { X: r.x + r.width / 2, Y: r.y + r.height / 2 }; })()`, &box)
	mouse := func(kind, button string, modifiers int) {
		c.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": box.X, "y": box.Y, "button": button, "modifiers": modifiers, "clickCount": 1})
	}
	until := func(check string, limit time.Duration) bool {
		limit = testscale.Limit(limit)
		for start := time.Now(); c.evaluate(check) != "true"; time.Sleep(25 * time.Millisecond) {
			if time.Since(start) > limit {
				return false
			}
		}
		return true
	}
	type seen struct {
		Mutations, Shards int
		Tick              string
		Clicks            []string
	}
	const now = `({ Mutations: e2e.mutations, Shards: e2e.shards, Tick: e2e.tick(), Clicks: e2e.clicks })`

	mouse("mousePressed", "left", 0)
	var pressed seen
	read(`(() => { e2e.mutations = 0; e2e.before = 0; e2e.shards = 0; return `+now+`; })()`, &pressed)
	// The next poll comes within a second; its answer is held.
	if !until(`e2e.before > 0`, 4*time.Second) {
		t.Fatal("no templstack:beforeshard while the button was down")
	}
	time.Sleep(700 * time.Millisecond)
	var held seen
	read(now, &held)
	if held.Mutations != 0 || held.Shards != 0 || held.Tick != pressed.Tick {
		t.Errorf("while held: %+v, want no change from tick %s", held, pressed.Tick)
	}
	mouse("mouseReleased", "left", 0)
	if !until(`e2e.shards > 0`, 3*time.Second) {
		t.Fatal("the held update was not applied after the release")
	}
	var after seen
	read(now, &after)
	// The click came first, with the tick of the press; then the update.
	if len(after.Clicks) != 1 || after.Clicks[0] != pressed.Tick || after.Mutations == 0 || after.Tick == pressed.Tick {
		t.Errorf("after the release: %+v, want one click at tick %s, then a new tick", after, pressed.Tick)
	}

	reset := `(() => { e2e.mutations = 0; e2e.shards = 0; return true; })()`

	// A press that opens the context menu gets no pointerup: it must hold
	// nothing, so the ticker changes while it is down.
	for _, press := range []struct {
		button    string
		modifiers int
	}{{"right", 0}, {"left", 2}} {
		mouse("mousePressed", press.button, press.modifiers)
		c.evaluate(reset)
		if !until(`e2e.shards > 0 && e2e.mutations > 0`, 3*time.Second) {
			t.Errorf("%s button, modifiers %d: the update was held", press.button, press.modifiers)
		}
		mouse("mouseReleased", press.button, press.modifiers)
	}

	// A contextmenu after a primary press releases its hold, the button
	// still down.
	mouse("mousePressed", "left", 0)
	c.evaluate(`(() => { e2e.before = 0; return true; })()`)
	if !until(`e2e.before > 0`, 3*time.Second) {
		t.Fatal("no templstack:beforeshard while the button was down")
	}
	c.evaluate(reset)
	c.evaluate(`document.querySelector("#press").dispatchEvent(new MouseEvent("contextmenu", { bubbles: true, cancelable: true }))`)
	if !until(`e2e.shards > 0`, 3*time.Second) {
		t.Error("contextmenu did not release the hold")
	}
	mouse("mouseReleased", "left", 0)
}
