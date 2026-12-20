//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed shardsE2e.js
var shardsDriver string

// shardsKey is the script key of this test's hand-written expression table.
const shardsKey = "e2e5ad00"

// shardsExpressions is the table; the comment on each line gives its index.
const shardsExpressions = `[` +
	`[(add) => async () => { (await add.call("milk")); }, "p"],` + // 0: a call whose procedure refreshes the list
	`[(mark, list) => async () => { (await mark.call()); list.refresh(); }, "ph"],` + // 1: a call, then the handler refreshes
	`[(toggle, i) => async () => { (await toggle.call(i)); }, "pi"],` + // 2: a checkbox inside the list it refreshes
	`[(panel) => () => { panel.refresh(); }, "h"],` + // 3: a refresh of the keep page's panel
	`[(s) => s.get(), "s"],` + // 4: the held page's effect reads the name
	`[() => (v) => { (globalThis.e2eSaved ??= []).push(v); }, ""],` + // 5: and records each value it saves
	`[(page) => () => { page.set(1n); }, "s"],` + // 6: on.Change(page.Set(1))
	`[(sort) => () => { sort.set("date"); }, "s"]` + // 7: an ancestor's on.Change(sort.Set("date"))
	`]`

// The server's data behind the shards of these pages.
var shardsData struct {
	sync.Mutex
	items  []string
	marked bool
}

// html writes text as a component, unescaped: the pages are written by hand.
func rawHTML(f func(ctx context.Context) string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, err := io.WriteString(w, f(ctx))
		return err
	})
}

// then renders components one after the other.
func inOrder(cs ...templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for _, c := range cs {
			if err := c.Render(ctx, w); err != nil {
				return err
			}
		}
		return nil
	})
}

// handler writes the attribute of an event handler of this test's table.
func handler(ctx context.Context, index, event, payload string) string {
	return ` data-ts-` + shardsKey + `.` + index + `="` + html.EscapeString(render.From(ctx).Marker("e "+event+" "+payload)) + `"`
}

var (
	// shardsList shows the items and whether they are marked.
	shardsList = ui.NewShard0("e2eShards.list", func() templ.Component {
		return rawHTML(func(ctx context.Context) string {
			shardsData.Lock()
			defer shardsData.Unlock()
			var b strings.Builder
			b.WriteString(`<ul id="list">`)
			for _, item := range shardsData.items {
				b.WriteString(`<li>` + html.EscapeString(item) + `</li>`)
			}
			b.WriteString(`</ul><p id="marked">`)
			if shardsData.marked {
				b.WriteString("yes")
			} else {
				b.WriteString("no")
			}
			b.WriteString(`</p>`)
			return b.String()
		})
	})
	// shardsAdd adds an item and names the list stale.
	shardsAdd = ui.NewProc1("e2eShards.add", func(cx *ui.Cx, title string) string {
		shardsData.Lock()
		shardsData.items = append(shardsData.items, title)
		shardsData.Unlock()
		cx.Refresh(shardsList)
		return ""
	})
	// shardsMark marks the list without naming it: the handler refreshes.
	shardsMark = ui.NewProc0("e2eShards.mark", func(cx *ui.Cx) bool {
		shardsData.Lock()
		shardsData.marked = true
		shardsData.Unlock()
		return true
	})
)

// The todo list of the page /toggle: each item's button, inside the list,
// calls a procedure that marks it done and names the list stale. The second
// item's call takes longer, so the first's refresh replaces the list while
// the second is under way.
var (
	shardsDone  [2]bool
	shardsTodos = ui.NewShard0("e2eShards.todos", func() templ.Component {
		return rawHTML(func(ctx context.Context) string {
			shardsData.Lock()
			defer shardsData.Unlock()
			var b strings.Builder
			for i, done := range shardsDone {
				state := "open"
				if done {
					state = "done"
				}
				n := strconv.Itoa(i)
				b.WriteString(`<li id="item` + n + `">` + state + `<button id="toggle` + n + `"` + handler(ctx, "2", "click", `["e2eShards.toggle","`+n+`"]`) + `>toggle</button></li>`)
			}
			return b.String()
		})
	})
	shardsToggle = ui.NewProc1("e2eShards.toggle", func(cx *ui.Cx, i int) bool {
		time.Sleep(time.Duration(i+1) * 200 * time.Millisecond)
		shardsData.Lock()
		shardsDone[i] = true
		shardsData.Unlock()
		cx.Refresh(shardsTodos)
		return true
	})
)

// shardsSlowGate holds the slow shard's answer until the driver saw its
// fallback; shardsServer sets a new one.
var shardsSlowGate atomic.Pointer[gate]

// The deferred shards: one slow, one that fails.
var (
	shardsSlow = ui.NewShard0("e2eShards.slow", func() templ.Component {
		shardsSlowGate.Load().wait()
		return rawHTML(func(ctx context.Context) string { return `<p id="slow">loaded</p>` })
	})
	shardsBroken = ui.NewShard0("e2eShards.broken", func() templ.Component {
		panic("a deferred shard that fails")
	})
)

// The shards of the options: a debounced search and a polled counter.
var (
	shardsSearch = ui.NewShard1("e2eShards.search", func(q rx.Signal[string]) templ.Component {
		return rawHTML(func(ctx context.Context) string { return `<p id="query">` + html.EscapeString(q.Get()) + `</p>` })
	}, ui.Debounce(300*time.Millisecond))
	shardsTicks atomic.Int64
	shardsClock = ui.NewShard0("e2eShards.clock", func() templ.Component {
		n := shardsTicks.Add(1)
		return rawHTML(func(ctx context.Context) string { return `<p id="ticks">` + strconv.FormatInt(n, 10) + `</p>` })
	}, ui.Every(time.Second))
)

// shardsPanel is the shard of /keep: a kept player with a field, a menu
// that keeps its class, and a stamp that changes with every render.
var (
	shardsRenders atomic.Int64
	shardsPanel   = ui.NewShard0("e2eShards.panel", func() templ.Component {
		n := strconv.FormatInt(shardsRenders.Add(1), 10)
		return rawHTML(func(ctx context.Context) string {
			return `<div id="player" data-templstack-keep="` + keepMark(ctx) + `"><input id="note"><span>server ` + n + `</span></div>` +
				`<nav id="menu" class="closed" data-templstack-keep="` + keepMark(ctx, "class") + `"><a href="/x">link ` + n + `</a></nav>` +
				`<p id="stamp">` + n + `</p>`
		})
	})
)

// shardsHeld is the shard of /held: a field bound to the page's signal 0
// with a debounce, an effect that saves it (records each value), and a
// stamp that changes with every render. It renders again by itself every
// second: a handler's click would make the focused field's waiting write
// before it ran (handlers.js), and nothing would be left to hand over.
var (
	shardsHeldRenders atomic.Int64
	shardsHeld        = ui.NewShard0("e2eShards.held", func() templ.Component {
		n := strconv.FormatInt(shardsHeldRenders.Add(1), 10)
		return rawHTML(func(ctx context.Context) string {
			rc := render.From(ctx)
			return `<input id="heldName" value="old" data-ts-model="` + html.EscapeString(rc.Marker(`[[0,"t","old"]] debounce:2500`)) + `">` +
				`<!--ts! ` + rc.Marker(shardsKey+`.4 `+shardsKey+`.5 [[[0,"t","old"]],[]]`) + `-->` +
				`<p id="heldStamp">` + n + `</p>`
		})
	}, ui.Every(time.Second))
)

// shardsRows is the shard of /handlers: a field, and rows whose inline
// handlers (templ's onclick={ templ.JSFuncCall(...) }) name the render, so
// every render changes them. The driver never clicks them: writing the
// attribute is the Trusted Types sink, not running it.
var (
	shardsRowRenders atomic.Int64
	shardsRows       = ui.NewShard0("e2eShards.rows", func() templ.Component {
		n := strconv.FormatInt(shardsRowRenders.Add(1), 10)
		return rawHTML(func(ctx context.Context) string {
			var b strings.Builder
			b.WriteString(`<input id="typed"><ul id="rows">`)
			for i := range 3 {
				b.WriteString(`<li><button onclick="remove(` + n + `, ` + strconv.Itoa(i) + `)">x</button></li>`)
			}
			b.WriteString(`</ul><p id="rowsStamp">` + n + `</p>`)
			return b.String()
		})
	})
)

// shardsOneTask is the shard of /oneTask over q, page and sort; it records
// the values of each render, the page's first included.
var (
	shardsOneTaskRenders struct {
		sync.Mutex
		seen []string
	}
	shardsOneTask = ui.NewShard3("e2eShards.oneTask", func(q rx.Signal[string], page rx.Signal[int], sort rx.Signal[string]) templ.Component {
		values := q.Get() + " " + strconv.Itoa(page.Get()) + " " + sort.Get()
		shardsOneTaskRenders.Lock()
		shardsOneTaskRenders.seen = append(shardsOneTaskRenders.seen, values)
		shardsOneTaskRenders.Unlock()
		return rawHTML(func(ctx context.Context) string { return `<p id="oneTask">` + html.EscapeString(values) + `</p>` })
	})
)

// keepMark is the mark { Keep(names...)... } writes in the render of ctx.
func keepMark(ctx context.Context, names ...string) string {
	return ref.KeepRef(ctx, names...).Items()[0].Value.(string)
}

// shardsCounter is the shard of /state: it counts its renders in a signal
// of its own scope that no marker captures and only Go code reads. The
// browser holds it all the same and sends it back, so the count goes on.
var shardsCounter = ui.NewShard0("e2eShards.counter", func() templ.Component {
	return rawHTML(func(ctx context.Context) string {
		renders := rx.State(ctx, 0)
		renders.Set(renders.Get() + 1)
		if renders.Get() > 1 {
			return `<p id="count">` + strconv.Itoa(renders.Get()) + `</p>`
		}
		return `<p id="count">first</p>`
	})
})

// shardsFar is the lazy shard of /lazy.
var shardsFar = ui.NewShard0("e2eShards.far", func() templ.Component {
	return rawHTML(func(ctx context.Context) string { return `<p id="far">loaded</p>` })
})

// visibility lets a driver hide the document: the runtime reads
// visibilityState through Document.prototype, so the getter there answers
// "hidden" while globalThis.e2eHidden is set.
const visibility = `{
  const real = Object.getOwnPropertyDescriptor(Document.prototype, "visibilityState");
  Object.defineProperty(Document.prototype, "visibilityState", {
    configurable: true,
    get() { return globalThis.e2eHidden ? "hidden" : real.get.call(this); },
  });
}`

// shardsPage is a document with body in it, the runtime and the driver.
func shardsPage(title string, body ...templ.Component) templ.Component {
	head := rawHTML(func(ctx context.Context) string {
		return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>` + title + `</title><script src="/e2e/recorder.js"></script>` +
			`<script src="/e2e/visibility.js"></script>`
	})
	open := rawHTML(func(ctx context.Context) string { return `</head><body>` })
	end := rawHTML(func(ctx context.Context) string {
		return `<script type="module" src="/e2e/shards.js"></script></body></html>`
	})
	return inOrder(append(append([]templ.Component{head, ui.Scripts(), open}, body...), end)...)
}

// shardsPages are the pages of this test by path.
var shardsPages = map[string]func() templ.Component{
	"/refresh": func() templ.Component {
		buttons := rawHTML(func(ctx context.Context) string {
			return `<button id="add"` + handler(ctx, "0", "click", `["e2eShards.add"]`) + `>add</button>` +
				`<button id="mark"` + handler(ctx, "1", "click", `["e2eShards.mark","e2eShards.list"]`) + `>mark</button>`
		})
		return shardsPage("Refresh", buttons, shardsList.Component())
	},
	"/toggle": func() templ.Component {
		return shardsPage("Toggle", rawHTML(func(ctx context.Context) string { return `<ul>` }), shardsTodos.Component(),
			rawHTML(func(ctx context.Context) string { return `</ul>` }))
	},
	"/keep": func() templ.Component {
		button := rawHTML(func(ctx context.Context) string {
			return `<button id="again"` + handler(ctx, "3", "click", `["e2eShards.panel"]`) + `>again</button>`
		})
		return shardsPage("Keep", button, shardsPanel.Component())
	},
	"/transition": func() templ.Component {
		button := rawHTML(func(ctx context.Context) string {
			return `<button id="again"` + handler(ctx, "3", "click", `["e2eShards.panel"]`) + `>again</button><section data-templstack-transition>`
		})
		return shardsPage("Transition", button, shardsPanel.Component(), rawHTML(func(ctx context.Context) string { return `</section>` }))
	},
	"/handlers": func() templ.Component {
		button := rawHTML(func(ctx context.Context) string {
			return `<button id="again"` + handler(ctx, "3", "click", `["e2eShards.rows"]`) + `>again</button>`
		})
		return shardsPage("Handlers", button, shardsRows.Component())
	},
	"/held": func() templ.Component { return shardsPage("Held", shardsHeld.Component()) },
	"/state": func() templ.Component {
		button := rawHTML(func(ctx context.Context) string {
			return `<button id="again"` + handler(ctx, "3", "click", `["e2eShards.counter"]`) + `>again</button>`
		})
		return shardsPage("State", button, shardsCounter.Component())
	},
	"/debounce": func() templ.Component {
		return shardsPage("Debounce", templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			q := rx.State(ctx, "")
			model := render.From(ctx).Marker(`[[0,"t",""]]`)
			if _, err := io.WriteString(w, `<input id="search" data-ts-model="`+html.EscapeString(model)+`">`); err != nil {
				return err
			}
			return shardsSearch.Component(q).Render(ctx, w)
		}))
	},
	// A field with Bind(q, Debounce(2s)) and on.Change(page.Set(1)) inside a
	// div with on.Change(sort.Set("date")): q, page and sort feed one shard.
	"/oneTask": func() templ.Component {
		return shardsPage("One task", templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			q, page, sort := rx.State(ctx, ""), rx.State(ctx, 3), rx.State(ctx, "name")
			rc := render.From(ctx)
			field := `<div` + handler(ctx, "7", "change", `[[2,"t","name"]]`) + `><input id="oneTaskField" data-ts-model="` +
				html.EscapeString(rc.Marker(`[[0,"t",""]] debounce:2000`)) + `"` + handler(ctx, "6", "change", `[[1,"i","3"]]`) + `></div>`
			if _, err := io.WriteString(w, field); err != nil {
				return err
			}
			return shardsOneTask.Component(q, page, sort).Render(ctx, w)
		}))
	},
	"/poll": func() templ.Component { return shardsPage("Poll", shardsClock.Component()) },
	"/lazy": func() templ.Component {
		return shardsPage("Lazy", rawHTML(func(ctx context.Context) string { return `<div style="height:300vh">spacer</div>` }),
			shardsFar.Lazy(rawHTML(func(ctx context.Context) string { return `<p id="farFallback" style="height:50px">later</p>` })))
	},
	"/defer": func() templ.Component {
		return shardsPage("Defer",
			shardsSlow.Defer(rawHTML(func(ctx context.Context) string { return `<p id="slowFallback">loading</p>` })),
			shardsBroken.Defer(rawHTML(func(ctx context.Context) string { return `<p id="brokenFallback">try later</p>` })))
	},
}

func shardsServer() *http.ServeMux {
	// Each server starts from the same data, so a test runs again (-count).
	shardsData.Lock()
	shardsData.items, shardsData.marked, shardsDone = nil, false, [2]bool{}
	shardsData.Unlock()
	shardsTicks.Store(0)
	shardsRenders.Store(0)
	shardsRowRenders.Store(0)
	shardsHeldRenders.Store(0)
	shardsOneTaskRenders.Lock()
	shardsOneTaskRenders.seen = nil
	shardsOneTaskRenders.Unlock()
	slow := newGate()
	shardsSlowGate.Store(slow)
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/shards.js", script(shardsDriver))
	mux.Handle("/e2e/visibility.js", script(visibility))
	mux.HandleFunc("POST /e2e/releaseSlow", slow.release)
	for path, page := range shardsPages {
		mux.Handle("GET "+path, ui.Page(func(r *http.Request) templ.Component { return page() }))
	}
	return mux
}

// TestShardsInTheBrowser opens each page of the shard features; its driver
// acts as a visitor and reports what it saw.
func TestShardsInTheBrowser(t *testing.T) {
	gen.RegisterScript(shardsKey, shardsExpressions)
	srv := httptest.NewServer(shardsServer())
	defer srv.Close()
	for path, want := range map[string]map[string]any{
		"/refresh": {
			"ready": true, "before": "", "markedBefore": "no",
			// The procedure named the list: one shard request after the call.
			"afterAdd": "milk", "shardRequestsAfterAdd": 1.0,
			// The handler refreshed the list after a call that named nothing.
			"markedAfter": "yes", "shardRequestsAfterMark": 2.0,
			"consoleErrors": []any{},
		},
		"/toggle": {
			"ready": true, "before": "open,open",
			// The second call's answer still refreshes the list that the
			// first call's refresh replaced while it was under way.
			"after":         "done,done",
			"consoleErrors": []any{},
		},
		"/keep": {
			"ready": true,
			// The panel rendered again: the kept player is the same node with
			// its state and typed text; the menu keeps its class, its link
			// follows the answer.
			"stampChanged": true, "samePlayer": true, "playerState": "playing", "note": "hello",
			"playerText": "server 1", "menuClass": "open", "menuLink": "link 2", "noteFocused": true,
			"consoleErrors": []any{},
		},
		"/held": {
			"ready": true,
			// Typed, then the shard's poll rendered it again inside the
			// debounce: the field kept its text and focus, and the effect
			// saved the text once, when the wait ended.
			"rendered": true, "keptField": true, "savedBefore": "", "saved": "new",
			"consoleErrors": []any{},
		},
		"/state": {
			"ready": true,
			// The count only Go code reads went on over three renders again.
			"first": "first", "counts": "2,3,4",
			"consoleErrors": []any{},
		},
		"/debounce": {
			"ready": true,
			// Six keystrokes 50 ms apart: one request, for the last value.
			"shown": "golang", "searchRequests": 1.0, "noRequestWhileTyping": true,
			"consoleErrors": []any{},
		},
		"/poll": {
			"ready": true, "polled": true,
			// No poll while hidden; one soon after the document shows.
			"pollsWhileHidden": 0.0, "resumed": true,
			"consoleErrors": []any{},
		},
		"/lazy": {
			"ready": true,
			// Not requested at page start.
			"waitsBelowTheFold": true,
			"consoleErrors":     []any{},
		},
		"/defer": {
			"ready": true,
			// The page is shown with the fallback; the content replaces it.
			"fallbackFirst": true, "slowLoaded": "loaded", "slowFallbackGone": true,
			// The failing shard keeps its fallback and is reported once.
			"brokenFallback": "try later", "brokenReports": 1.0,
			"consoleErrors": []any{},
		},
	} {
		t.Run(strings.TrimPrefix(path, "/"), func(t *testing.T) {
			seen := reactiveDump(t, srv.URL+path)
			if path == "/defer" && shardsSlowGate.Load().missed.Load() {
				t.Errorf("the driver did not release the slow shard within %v", gateLimit)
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
		})
	}
	// Typed, then Tab: Chrome's own change event, which runs a microtask
	// checkpoint between its listeners (the binding's write, the field's
	// handler, the div's). The shard over the three values sends one request.
	t.Run("oneTask", func(t *testing.T) {
		c, stop := openPage(t, srv.URL+"/oneTask")
		defer stop()
		c.evaluate(`document.querySelector("#oneTaskField").focus()`)
		c.call("Input.insertText", map[string]any{"text": "go"})
		for _, kind := range []string{"keyDown", "keyUp"} {
			c.call("Input.dispatchKeyEvent", map[string]any{"type": kind, "key": "Tab", "code": "Tab", "windowsVirtualKeyCode": 9, "nativeVirtualKeyCode": 9})
		}
		shown := ""
		for i := 0; i < 200 && shown != `"go 1 date"`; i++ {
			time.Sleep(25 * time.Millisecond)
			shown = c.evaluate(`document.querySelector("#oneTask")?.textContent ?? ""`)
		}
		time.Sleep(500 * time.Millisecond) // a second request would have left by now
		shardsOneTaskRenders.Lock()
		seen := shardsOneTaskRenders.seen
		shardsOneTaskRenders.Unlock()
		if want := []string{" 3 name", "go 1 date"}; shown != `"go 1 date"` || !reflect.DeepEqual(seen, want) {
			t.Errorf("shown %s, renders %q; want \"go 1 date\", %q (the page's, then one request)", shown, seen, want)
		}
		if errors := c.evaluate(`globalThis.e2eErrors ?? []`); errors != "[]" {
			t.Errorf("console errors: %s", errors)
		}
	})
}

// TestLazyShardInRealTime scrolls a lazy shard into view in Chrome running in
// real time, where IntersectionObserver reports: it loads then.
func TestLazyShardInRealTime(t *testing.T) {
	gen.RegisterScript(shardsKey, shardsExpressions)
	seen := realTimeResult(t, shardsServer(), "/lazy?real")
	want := map[string]any{"ready": true, "waitsBelowTheFold": true, "loadedWhenNear": "loaded", "consoleErrors": []any{}}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

// TestShardTransitionInRealTime renders a shard that opted in again in Chrome
// running in real time: the update runs inside a view transition of type
// shard, the kept player is named for it and not after, focus stays.
func TestShardTransitionInRealTime(t *testing.T) {
	gen.RegisterScript(shardsKey, shardsExpressions)
	seen := realTimeResult(t, shardsServer(), "/transition?real")
	want := map[string]any{
		"ready": true, "animated": true, "typeShard": true, "keptNamed": true,
		"keptNamedAfter": false, "noteFocused": true, "updated": true, "consoleErrors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}
