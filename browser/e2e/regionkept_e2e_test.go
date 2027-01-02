//go:build e2e

package e2e_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json/v2"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// regionKeptKey is the script key of the layout's handlers.
const regionKeptKey = "e2e6b1c3"

const regionKeptExpressions = `[` +
	`[(dialog) => () => { dialog.showModal(); }, ["r"]],` + // 0: open the dialog as a modal
	`[(menu) => () => { menu.showPopover(); }, ["r"]]` + // 1: show the popover
	`]`

// regionKeptTokens are the tokens of the three pages' renders; the layout on
// screen keeps the first page's.
var regionKeptTokens = map[string]string{
	"one": "REGIONKEPTTOKENONEONEONE22",
	"two": "REGIONKEPTTOKENTWOTWOTWO22",
	"out": "REGIONKEPTTOKENOUTOUTOUTO2",
}

// regionKeptWAV is a silent clip: 8-bit mono, 8 kHz, 20 seconds of the
// middle value, served by the test server so no sound and no network
// outside it is involved. The video element that plays it is muted too.
var regionKeptWAV = func() []byte {
	const rate, seconds = 8000, 20
	data := bytes.Repeat([]byte{128}, rate*seconds)
	var out bytes.Buffer
	out.WriteString("RIFF")
	binary.Write(&out, binary.LittleEndian, uint32(36+len(data)))
	out.WriteString("WAVEfmt ")
	binary.Write(&out, binary.LittleEndian, struct {
		Size                 uint32
		Format, Channels     uint16
		Rate, BytesPerSecond uint32
		BlockSize, Bits      uint16
	}{16, 1, 1, rate, rate, 1, 8})
	out.WriteString("data")
	binary.Write(&out, binary.LittleEndian, uint32(len(data)))
	out.Write(data)
	return out.Bytes()
}()

// regionKeptPage writes page name: a layout with a modal dialog and a
// popover that its own buttons open (handlers, element references), a
// muted playing clip, and a scrolling list, around a page region with links
// to the other pages. The pages "one" and "two" announce the frame "rkframe";
// "out" announces another one, as a page of other layouts does, so
// navigating to it replaces the body. A wrapper of document.startViewTransition
// records the transitions the runtime starts.
func regionKeptPage(name string, transition bool) string {
	token := regionKeptTokens[name]
	frame, opt := "rkframe", ""
	if name == "out" {
		frame = "rkother"
	}
	if transition {
		opt = " data-templstack-transition"
	}
	marker := func(index, ref string) string {
		return ` data-ts-` + regionKeptKey + `.` + index + `="` + token + ` e click [` + ref + `]"`
	}
	ref := func(id string) string { return ` data-ts-ref="` + token + ` ` + id + `"` }
	list := ""
	for i := range 40 {
		list += `<li>row ` + strconv.Itoa(i) + `</li>`
	}
	return `<!DOCTYPE html><html lang="en"` + opt + `><head><meta charset="utf-8"><link rel="icon" href="data:,">` +
		`<script>` + recorder + `
globalThis.e2eTransitions = [];
const started = Document.prototype.startViewTransition;
Document.prototype.startViewTransition = function (...args) {
  const transition = started.apply(this, args);
  globalThis.e2eTransitions.push(transition);
  return transition;
};</script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + token + `" data-templstack-build="rk1" data-templstack-head="rkhead" data-templstack-frame="` + frame + `"></script>` +
		`<!--ts^ ` + token + `--><title>` + name + `</title><!--/ts^ ` + token + `--></head>` +
		`<body><aside id="side">` +
		`<button id="openDialog"` + marker("0", "0") + `>dialog</button>` +
		`<dialog id="dialog"` + ref("0") + `><p>modal</p></dialog>` +
		`<button id="openPopover"` + marker("1", "1") + `>popover</button>` +
		`<div id="popover" popover` + ref("1") + `>popover</div>` +
		`<video id="clip" src="/clip.wav" muted loop playsinline preload="auto" width="40" height="30"></video>` +
		`<ul id="list" style="height:100px;overflow:auto">` + list + `</ul></aside>` +
		`<!--ts& ` + token + ` page--><main><h1>` + name + `</h1>` +
		`<a id="next" href="/` + map[string]string{"one": "two", "two": "one", "out": "one"}[name] + `">next</a> ` +
		`<a id="back" href="/one" data-templstack-noscroll>back</a> ` +
		`<a id="out" href="/out">out</a>` +
		`<div style="height:2000px"></div></main><!--/ts& ` + token + `-->` +
		`</body></html>`
}

// regionKeptOpen serves the three pages and opens /one in headless Chrome.
func regionKeptOpen(t *testing.T, transition bool) *cdp {
	t.Helper()
	server := loggedServer(t, regionKeptServer(transition))
	t.Cleanup(server.Close)
	t.Cleanup(server.CloseClientConnections)
	c, stop := openPageFor(t, server.URL+"/one", time.Minute)
	t.Cleanup(stop)
	perfOpen(t, c, server.URL+"/one")
	return c
}

// regionKeptServer serves the three pages, the clip and the runtime.
func regionKeptServer(transition bool) http.Handler {
	gen.RegisterScript(regionKeptKey, regionKeptExpressions)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath+"pages.js", jsScript(`export default ["/one","/two","/out"];`))
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc("/clip.wav", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "audio/wav")
		http.ServeContent(w, r, "clip.wav", time.Time{}, bytes.NewReader(regionKeptWAV))
	})
	mux.HandleFunc("/{page}", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := regionKeptTokens[r.PathValue("page")]; !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "rk1")
		w.Write([]byte(regionKeptPage(r.PathValue("page"), transition)))
	})
	return mux
}

// regionKeptHelpers opens every driver script: until polls a condition,
// go follows the link at selector and resolves with the navigation's swap.
const regionKeptHelpers = `
const until = async (done) => { for (let i = 0; i < 500 && !done(); i++) await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 10); return promise; })(); return done(); };
const go = (selector) => {
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener("templstack:navigate", (event) => resolve(event.detail.swap), { once: true });
  document.querySelector(selector).click();
  return promise;
};
const $ = (id) => document.getElementById(id);
`

// regionKeptRun evaluates body, an async function body, and compares what
// it returns, joined by " | ", with want.
func regionKeptRun(t *testing.T, c *cdp, body, want string) {
	t.Helper()
	got := c.evaluate(`(async () => {` + regionKeptHelpers + body + `})()`)
	if got != strconv.Quote(want) {
		t.Errorf("got %s, want %q", got, want)
	}
}

// TestRegionKeptDialog: a modal dialog opened by a layout's handler is still
// open and modal, and is the same node, after a region swap.
func TestRegionKeptDialog(t *testing.T) {
	c := regionKeptOpen(t, false)
	regionKeptRun(t, c, `
  const dialog = $("dialog");
  dialog.e2eMark = "kept";
  $("openDialog").click();
  await until(() => dialog.open);
  const modal = dialog.matches(":modal");
  const swap = await go("#next");
  return [modal, swap, location.pathname, $("dialog") === dialog, dialog.e2eMark, dialog.open, dialog.matches(":modal"), globalThis.e2eErrors.join(" ")].join(" | ");`,
		"true | page | /two | true | kept | true | true | ")
}

// TestRegionKeptPopover: a popover shown by a layout's handler still matches
// :popover-open, and is the same node, after a region swap.
func TestRegionKeptPopover(t *testing.T) {
	c := regionKeptOpen(t, false)
	regionKeptRun(t, c, `
  const menu = $("popover");
  menu.e2eMark = "kept";
  $("openPopover").click();
  await until(() => menu.matches(":popover-open"));
  const shown = menu.matches(":popover-open");
  const swap = await go("#next");
  return [shown, swap, location.pathname, $("popover") === menu, menu.e2eMark, menu.matches(":popover-open"), globalThis.e2eErrors.join(" ")].join(" | ");`,
		"true | page | /two | true | kept | true | ")
}

// TestRegionKeptMedia: a muted clip playing in the layout goes on playing,
// from where it was, in the same node, across a region swap.
func TestRegionKeptMedia(t *testing.T) {
	c := regionKeptOpen(t, false)
	regionKeptRun(t, c, `
  const clip = $("clip");
  clip.e2eMark = "kept";
  clip.volume = 0;
  await clip.play();
  await until(() => clip.currentTime > 0.2);
  const before = clip.currentTime;
  const swap = await go("#next");
  const moved = await until(() => clip.currentTime > before + 0.2);
  return [swap, $("clip") === clip, clip.e2eMark, !clip.paused, clip.currentTime > before, moved, clip.played.length > 0, clip.muted, clip.volume, globalThis.e2eErrors.join(" ")].join(" | ");`,
		"page | true | kept | true | true | true | true | true | 0 | ")
}

// TestRegionKeptScroll: a scrolled list in the layout keeps its scrollTop
// across a region swap. The window scrolls as docs/navigation.md says: a new
// navigation to the top, a link with data-templstack-noscroll not at all.
func TestRegionKeptScroll(t *testing.T) {
	c := regionKeptOpen(t, false)
	regionKeptRun(t, c, `
  const list = $("list");
  list.scrollTop = 150;
  scrollTo(0, 300);
  await until(() => scrollY === 300);
  const first = await go("#next");
  const afterFirst = [list.scrollTop, scrollY];
  scrollTo(0, 250);
  await until(() => scrollY === 250);
  const second = await go("#back");
  return [first, afterFirst.join(","), second, location.pathname, $("list") === list, list.scrollTop, scrollY, globalThis.e2eErrors.join(" ")].join(" | ");`,
		"page | 150,0 | page | /one | true | 150 | 250 | ")
}

// TestRegionKeptTransition: with the application's transition on, a region
// swap runs inside document.startViewTransition, animated and typed
// "forward"; the layout's node is kept and a real click on its button, after
// the transition finished, runs the layout's handler.
func TestRegionKeptTransition(t *testing.T) {
	c := regionKeptOpen(t, true)
	regionKeptRun(t, c, `
  const side = $("side");
  side.e2eMark = "kept";
  const swap = await go("#next");
  const transition = globalThis.e2eTransitions[0];
  await transition.ready;
  const animated = document.getAnimations().some((a) => String(a.effect?.pseudoElement ?? "").startsWith("::view-transition"));
  const typed = document.documentElement.matches(":active-view-transition-type(forward)");
  await transition.finished;
  return [swap, globalThis.e2eTransitions.length, animated, typed, $("side") === side, side.e2eMark, document.querySelector("h1").textContent, globalThis.e2eErrors.join(" ")].join(" | ");`,
		"page | 1 | true | true | true | kept | two | ")
	var at [2]float64
	if err := json.Unmarshal([]byte(c.evaluate(`(() => { const r = document.getElementById("openDialog").getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; })()`)), &at); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"mouseMoved", "mousePressed", "mouseReleased"} {
		c.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": at[0], "y": at[1], "button": "left", "buttons": 1, "clickCount": 1})
	}
	regionKeptRun(t, c, `return String(await until(() => $("dialog").open)) + " | " + $("dialog").matches(":modal");`, "true | true")
}

// TestRegionKeptContrast: a navigation to a page of other layouts replaces
// the body: the dialog and the clip are new nodes, the dialog closed and
// the clip not playing, which shows the other cases can fail.
func TestRegionKeptContrast(t *testing.T) {
	c := regionKeptOpen(t, false)
	regionKeptRun(t, c, `
  const dialog = $("dialog");
  const clip = $("clip");
  dialog.e2eMark = "old";
  clip.e2eMark = "old";
  clip.volume = 0;
  $("openDialog").click();
  await until(() => dialog.open);
  await clip.play();
  const swap = await go("#out");
  return [swap, location.pathname, dialog.isConnected, $("dialog") !== dialog, String($("dialog").e2eMark), $("dialog").open, $("clip") !== clip, String($("clip").e2eMark), $("clip").paused, globalThis.e2eErrors.join(" ")].join(" | ");`,
		"body | /out | false | true | undefined | false | true | undefined | true | ")
}

// regionScrollerTokens are the tokens of the pages of a layout whose main
// element scrolls the page region.
var regionScrollerTokens = map[string]string{
	"s1": "REGIONSCROLLERTOKENSONEONE",
	"s2": "REGIONSCROLLERTOKENSTWOTWO",
}

// regionScrollerPage writes page name: a layout whose <main>, 200px high
// with overflow-y: auto, wraps the page region, the page's own scroll
// container. The region links to the other page plainly, with
// data-templstack-noscroll, and to a fragment far down it. With hide the
// runtime takes the History driver.
func regionScrollerPage(name string, hide bool) string {
	token, next := regionScrollerTokens[name], map[string]string{"s1": "s2", "s2": "s1"}[name]
	before := ""
	if hide {
		before = hideNavigationAPI
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><link rel="icon" href="data:,">` +
		`<script>` + before + recorder + `</script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + token + `" data-templstack-build="rk1" data-templstack-head="rkhead" data-templstack-frame="rkscroller"></script>` +
		`<!--ts^ ` + token + `--><title>` + name + `</title><!--/ts^ ` + token + `--></head>` +
		`<body style="margin:0"><main id="main" style="height:200px;overflow-y:auto">` +
		`<!--ts& ` + token + ` page--><h1>` + name + `</h1>` +
		`<a id="next" href="/` + next + `">next</a> <a id="keep" href="/` + next + `" data-templstack-noscroll>keep</a> <a id="frag" href="/` + next + `#deep">deep</a>` +
		`<div style="height:2000px"></div><p id="deep">deep</p><div style="height:2000px"></div>` +
		`<!--/ts& ` + token + `--></main></body></html>`
}

// regionScrollerOpen serves the two pages and opens /s1 in headless Chrome.
func regionScrollerOpen(t *testing.T, hide bool) (*cdp, string) {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath+"pages.js", jsScript(`export default ["/s1","/s2"];`))
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc("/{page}", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := regionScrollerTokens[r.PathValue("page")]; !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Page", "rk1")
		w.Write([]byte(regionScrollerPage(r.PathValue("page"), hide)))
	})
	server := loggedServer(t, mux)
	t.Cleanup(server.Close)
	t.Cleanup(server.CloseClientConnections)
	c, stop := openPageFor(t, server.URL+"/s1", time.Minute)
	t.Cleanup(stop)
	perfOpen(t, c, server.URL+"/s1")
	return c, server.URL
}

// regionScrollerReady waits until the runtime is ready on path again, after
// a document load.
func regionScrollerReady(t *testing.T, c *cdp, path string) {
	t.Helper()
	time.Sleep(50 * time.Millisecond) // the old page may still say ready
	limit := testscale.Limit(20 * time.Second)
	for start := time.Now(); c.evaluate(`document.documentElement?.dataset.templstack === "ready" && location.pathname === `+strconv.Quote(path)) != "true"; {
		if time.Since(start) > limit {
			t.Fatalf("%s: the runtime was not ready after %v", path, limit)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// TestRegionScroller: the layout's main element around the page region
// scrolls as the window does, under both drivers: a region swap forward
// puts it at the top, back and forward bring it back to where each entry
// left it, a link with data-templstack-noscroll keeps it, a fragment link
// scrolls its target into view. After a document load the positions kept
// in memory are gone: back shows the entry with main at the top (Chrome
// restores no element's scroll position there).
func TestRegionScroller(t *testing.T) {
	for _, driver := range []string{"api", "history"} {
		t.Run(driver, func(t *testing.T) {
			c, _ := regionScrollerOpen(t, driver == "history")
			regionKeptRun(t, c, `
  const main = $("main");
  const travel = (step) => {
    const { promise, resolve } = Promise.withResolvers();
    document.addEventListener("templstack:navigate", (event) => resolve(event.detail.swap), { once: true });
    step();
    return promise;
  };
  main.scrollTop = 300;
  await until(() => main.scrollTop === 300);
  const forward = [await go("#next"), location.pathname, main.scrollTop];
  main.scrollTop = 120;
  await until(() => main.scrollTop === 120);
  const back = [await travel(() => history.back()), location.pathname];
  await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 200); return promise; })();
  back.push(main.scrollTop);
  const again = [await travel(() => history.forward()), location.pathname];
  await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 200); return promise; })();
  again.push(main.scrollTop);
  main.scrollTop = 80;
  await until(() => main.scrollTop === 80);
  const keep = [await go("#keep"), location.pathname, main.scrollTop];
  const frag = [await go("#frag"), location.pathname + location.hash];
  await (() => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, 200); return promise; })();
  const deep = $("deep").getBoundingClientRect(), box = main.getBoundingClientRect();
  frag.push(main.scrollTop > 1000, deep.top >= box.top - 1 && deep.bottom <= box.bottom + 1, $("main") === main);
  return [forward.join(","), back.join(","), again.join(","), keep.join(","), frag.join(","), globalThis.e2eErrors.join(" ")].join(" | ");`,
				"page,/s2,0 | page,/s1,300 | page,/s2,120 | page,/s1,80 | page,/s2#deep,true,true,true | ")
			// A document load forgets the positions: back to /s1, scrolled
			// to 300 when it was left, shows main at the top.
			regionKeptRun(t, c, `
  $("main").scrollTop = 0;
  await go("#next");
  $("main").scrollTop = 300;
  await until(() => $("main").scrollTop === 300);
  await go("#next");
  return location.pathname;`, "/s2")
			c.evaluate(`location.reload()`)
			regionScrollerReady(t, c, "/s2")
			c.evaluate(`history.back()`)
			regionScrollerReady(t, c, "/s1")
			time.Sleep(300 * time.Millisecond)
			if got := c.evaluate(`String(document.getElementById("main").scrollTop)`); got != `"0"` {
				t.Errorf("after a reload, back shows main at %s, want the top", got)
			}
		})
	}
}
