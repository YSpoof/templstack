//go:build e2e

package e2e_test

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// A shard's answer that lands while a pointer is held inside the shard waits
// for its release (browser/press.js), on pages without a script that holds
// anything (shardhold_e2e_test.go has one).

const (
	pressKey   = "e2e5a7f7"
	pressToken = "PRESSTOKENPRESSTOKENPRESS2"
)

// pressExpressions: 0 is the handler of the pressed button, 1 the text of a
// bool.
const pressExpressions = `[[() => () => { e2ePress.note("handled"); }, ""],[(b) => String(b.get()), "s"]]`

// pressRecorder notes in log, in order, the framework's events about the
// shard and the clicks on #press, each with its time in at, and counts the
// changes inside #panel.
const pressRecorder = `
globalThis.e2ePress = { log: [], at: [], mutations: 0, note: (what) => { e2ePress.log.push(what); e2ePress.at.push(performance.now()); } };
new MutationObserver((records) => (e2ePress.mutations += records.length)).observe(document.querySelector("#panel"), { subtree: true, childList: true, characterData: true, attributes: true });
document.addEventListener("click", (e) => e.target.closest("#press") && e2ePress.note("click"), true);
document.addEventListener("click", (e) => e.target.closest("[data-refuse]") && e.preventDefault());
document.addEventListener("templstack:beforeshard", () => e2ePress.note("before"));
document.addEventListener("templstack:shard", () => e2ePress.note("shard"));
`

// pressContent is the content of the shard of page for the value n of its
// argument, which the number field feeds: every answer is taller above the
// control than the page's. The field and the button of the pages "above" and
// "below" stand outside it (pressAround).
func pressContent(token, page string, n int) string {
	model := func(payload, options string) string {
		return ` data-ts-model="` + html.EscapeString(token+" "+payload) + options + `"`
	}
	number := fmt.Sprintf(`[[0,"i","%d"]]`, n)
	content := fmt.Sprintf(`<div style="height:%dpx">%d</div>`, 20+60*min(n, 5), n)
	field := fmt.Sprintf(`<p><input id="field" type="number" value="%d"%s></p>`, n, model(number, " debounce:800"))
	button := `<button id="press" type="button" data-ts-` + pressKey + `.0="` + token + ` e click []">press</button>`
	switch {
	case page == "above", page == "below":
		return content
	case page == "range":
		return content + fmt.Sprintf(`<input id="press" type="range" min="0" max="100" value="%d" style="width:300px"%s>`, n, model(number, ""))
	case page == "refused":
		return content + field + `<input id="press" type="checkbox" data-refuse` + model(`[[1,"b",false]]`, "") + `>`
	case page == "select":
		return content + field + `<select id="press"><option>one</option><option>two</option><option>three</option></select>`
	case page == "list":
		return content + field + `<div id="press" style="width:300px;height:100px;overflow-y:scroll"><div style="height:1000px">results</div></div>`
	case page == "tap":
		return content + button
	case page == "gone" && n > 0:
		return content + field
	}
	return content + field + button
}

// pressAround is what stands before and after the shard of page: for "above"
// and "below", where the shard stands above or below the pressed button, the
// field that feeds it and another shard, which holds the button.
func pressAround(page string) (before, after string) {
	field, button, _ := strings.Cut(pressContent(pressToken, "moved", 0), `</p>`)
	_, field, _ = strings.Cut(field, `</div>`)
	field += `</p>`
	other := `<div><!--ts# ` + pressToken + ` e2ePress.other 2 []-->` + button + `<!--/ts# ` + pressToken + `--></div>`
	switch page {
	case "above":
		return field, other
	case "below":
		return field + other, ""
	}
	return "", ""
}

// pressStopper is a script of the page "stopped": its capture listener on the
// document stops the clicks on #press. It stands in the head, so it listens
// before the runtime does.
const pressStopper = `<script>
document.addEventListener("pointerup", () => e2ePress.note("up"), true);
document.addEventListener("click", (e) => { if (e.target.closest("#press")) { e2ePress.note("click"); e.stopImmediatePropagation(); } }, true);
</script>`

// openPress opens page, whose shard's answers come at once, with the
// runtime's file name changed by edit when it is not empty.
func openPress(t *testing.T, page, name string, edit *strings.Replacer) (c *cdp, stop func()) {
	gen.RegisterScript(pressKey, pressExpressions)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	if name != "" {
		source, err := os.ReadFile("../" + name)
		if err != nil {
			t.Fatal(err)
		}
		edited := edit.Replace(string(source))
		if edited == string(source) {
			t.Fatalf("%s: nothing to edit", name)
		}
		mux.Handle(ui.AssetsPath+name, jsScript(edited))
	}
	mux.HandleFunc("POST "+ui.AssetsPath+"shard/e2ePress.panel", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Args [1][3]any `json:"args"`
		}
		if err := json.UnmarshalRead(r.Body, &body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		n, _ := strconv.Atoi(fmt.Sprint(body.Args[0][2]))
		token := fmt.Sprintf("ANSWER%020d", n)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Token", token)
		w.Write([]byte(pressContent(token, page, n)))
	})
	before, after := pressAround(page)
	script := ""
	if page == "stopped" {
		script = pressStopper
	}
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Press</title><script>`+recorder+`</script>`+script+
			`<script type="module" src="`+ui.AssetsPath+`runtime.js" data-templstack-token="`+pressToken+`" data-templstack-build="press1"></script></head><body>`+before+
			`<div id="panel"><!--ts# `+pressToken+` e2ePress.panel 1 [[0,"i","0"]]-->`+pressContent(pressToken, page, 0)+`<!--/ts# `+pressToken+`--></div>`+after+
			`<input id="feed" type="number" value="0" hidden data-ts-model="`+html.EscapeString(pressToken+` [[0,"i","0"]]`)+`">`+
			`<p id="signal"><!--ts$ `+pressToken+` `+pressKey+`.1 [[1,"b",false]]-->false<!--/ts$ `+pressToken+`--></p>`+
			`<script>`+pressRecorder+`</script></body></html>`)
	})
	srv := loggedServer(t, mux)
	t.Cleanup(srv.Close)
	return openPage(t, srv.URL+"/")
}

// pressSeen is what the page noted.
type pressSeen struct {
	Log       []string  `json:"log"`
	At        []float64 `json:"at"`
	Mutations int       `json:"mutations"`
}

func (c *cdp) pressSeen() pressSeen {
	c.t.Helper()
	var seen pressSeen
	if err := json.Unmarshal([]byte(c.evaluate(`({ log: e2ePress.log, at: e2ePress.at, mutations: e2ePress.mutations })`)), &seen); err != nil {
		c.t.Fatal(err)
	}
	return seen
}

// until waits for check to be true in the page.
func (c *cdp) until(what, check string) {
	c.t.Helper()
	limit := testscale.Limit(10 * time.Second)
	for start := time.Now(); c.evaluate(check) != "true"; time.Sleep(10 * time.Millisecond) {
		if time.Since(start) > limit {
			c.t.Fatalf("%s: not within %v; seen %+v, errors %s", what, limit, c.pressSeen(), c.evaluate(`[...e2eErrors, ...e2eUncaught]`))
		}
	}
}

// pressPoint is the middle of #press, where a pointer goes.
type pressPoint struct{ X, Y float64 }

func (c *cdp) pressPoint() pressPoint {
	c.t.Helper()
	var at pressPoint
	if err := json.Unmarshal([]byte(c.evaluate(`(() => { const r = document.querySelector("#press").getBoundingClientRect(); return { X: r.x + r.width / 2, Y: r.y + r.height / 2 }; })()`)), &at); err != nil {
		c.t.Fatal(err)
	}
	return at
}

func (c *cdp) mouse(kind string, at pressPoint) {
	c.t.Helper()
	buttons := 1
	if kind == "mouseReleased" {
		buttons = 0
	}
	c.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": at.X, "y": at.Y, "button": "left", "buttons": buttons, "clickCount": 1})
}

// typeAndPress presses #press and gives the shard's argument value through
// #feed, a field without a delay, so the answer lands with the button down:
// what #field, which has one, got would wait for the press
// (pressWrite_e2e_test.go).
func (c *cdp) typeAndPress(value string) pressPoint {
	c.t.Helper()
	at := c.pressPoint()
	c.mouse("mousePressed", at)
	c.evaluate(`(() => { const feed = document.querySelector("#feed"); feed.value = "` + value + `"; feed.dispatchEvent(new Event("input", { bubbles: true })); })()`)
	c.until("the answer while the button is down", `e2ePress.log.includes("before")`)
	return at
}

// heldStill fails when anything of the shard changed while it was held.
func (c *cdp) heldStill() {
	c.t.Helper()
	time.Sleep(300 * time.Millisecond)
	if seen := c.pressSeen(); seen.Mutations != 0 || !slices.Equal(seen.Log, []string{"before"}) {
		c.t.Errorf("while the button is down: %+v, want no change", seen)
	}
}

func (c *cdp) noPressErrors() {
	c.t.Helper()
	if errors := c.evaluate(`[...e2eErrors, ...e2eUncaught]`); errors != "[]" {
		c.t.Errorf("console: %s", errors)
	}
}

// TestShardAnswerWaitsForAPressInTheBrowser: a number typed into a field of
// a shard it feeds, then a press of a button below it. The answer would move
// the button (moved) or take it away (gone); it waits, the click reaches the
// button's handler once, and then it is applied. So does one of a shard above
// the button's own. A release outside the button is no click, and applies the
// answer too.
func TestShardAnswerWaitsForAPressInTheBrowser(t *testing.T) {
	for _, row := range []struct {
		name, page string
		outside    bool
		log        []string
	}{
		{"moved", "moved", false, []string{"before", "click", "handled", "shard"}},
		{"gone", "gone", false, []string{"before", "click", "handled", "shard"}},
		{"in a shard above", "above", false, []string{"before", "click", "handled", "shard"}},
		{"released outside", "moved", true, []string{"before", "shard"}},
	} {
		t.Run(row.name, func(t *testing.T) {
			c, stop := openPress(t, row.page, "", nil)
			defer stop()
			at := c.typeAndPress("3")
			c.heldStill()
			if row.outside {
				at = pressPoint{at.X + 300, at.Y + 200}
				c.mouse("mouseMoved", at)
			}
			c.mouse("mouseReleased", at)
			c.until("the answer applied", `e2ePress.log.includes("shard")`)
			if seen := c.pressSeen(); !slices.Equal(seen.Log, row.log) {
				t.Errorf("saw %v, want %v", seen.Log, row.log)
			}
			if got := c.evaluate(`document.querySelector("#panel div").textContent`); got != `"3"` {
				t.Errorf("the shard shows %s, want the answer for 3", got)
			}
			c.noPressErrors()
		})
	}
}

// TestShardAnswerBelowAPressInTheBrowser: an answer of a shard that comes
// after the pressed button in the document cannot move it, and is applied with
// the button down.
func TestShardAnswerBelowAPressInTheBrowser(t *testing.T) {
	c, stop := openPress(t, "below", "", nil)
	defer stop()
	at := c.typeAndPress("3")
	c.until("the answer applied with the button down", `e2ePress.log.includes("shard")`)
	if seen := c.pressSeen(); !slices.Equal(seen.Log, []string{"before", "shard"}) || seen.At[1]-seen.At[0] >= 3000 {
		t.Errorf("saw %v at %v, want the answer applied as it came", seen.Log, seen.At)
	}
	c.mouse("mouseReleased", at)
	c.until("the click", `e2ePress.log.includes("handled")`)
	c.noPressErrors()
}

// TestShardAnswerOfAPressNeverReleasedInTheBrowser: a press whose end never
// comes holds the answer for holdLimit, no longer. The page gets a runtime
// with a short limit.
func TestShardAnswerOfAPressNeverReleasedInTheBrowser(t *testing.T) {
	c, stop := openPress(t, "moved", "shardHold.js", strings.NewReplacer("holdLimit = 5000", "holdLimit = 700"))
	defer stop()
	at := c.typeAndPress("3")
	c.until("the answer applied at the limit", `e2ePress.log.includes("shard")`)
	seen := c.pressSeen()
	// Under 3000 ms: the runtime's own limit of 5000 would pass otherwise.
	if !slices.Equal(seen.Log, []string{"before", "shard"}) || seen.At[1]-seen.At[0] < 690 || seen.At[1]-seen.At[0] >= 3000 {
		t.Errorf("saw %v at %v, want the answer applied 700 ms after it came", seen.Log, seen.At)
	}
	c.mouse("mouseReleased", at)
	c.noPressErrors()
}

// TestRangeDraggedInItsShardInTheBrowser: a range input inside the shard it
// feeds keeps updating it while it is dragged.
func TestRangeDraggedInItsShardInTheBrowser(t *testing.T) {
	c, stop := openPress(t, "range", "", nil)
	defer stop()
	at := c.pressPoint()
	c.mouse("mousePressed", at)
	for step := range 3 {
		if step > 0 {
			c.mouse("mouseMoved", pressPoint{at.X + float64(40*step), at.Y})
		}
		c.until("an update with the button down", fmt.Sprintf(`e2ePress.log.filter((what) => what === "shard").length > %d && document.querySelector("#panel div").textContent === document.querySelector("#press").value`, step))
	}
	c.mouse("mouseReleased", at)
	c.noPressErrors()
}

// TestPressRefusedOverAnAnswerInTheBrowser: a click on a bound checkbox whose
// default is prevented gives the signal its value back a task later
// (model.js afterClick); the held answer, which binds the checkbox again,
// comes after that.
func TestPressRefusedOverAnAnswerInTheBrowser(t *testing.T) {
	c, stop := openPress(t, "refused", "", nil)
	defer stop()
	at := c.typeAndPress("3")
	c.heldStill()
	c.mouse("mouseReleased", at)
	c.until("the answer applied", `e2ePress.log.includes("shard")`)
	time.Sleep(100 * time.Millisecond)
	if got := c.evaluate(`[document.querySelector("#signal").textContent, document.querySelector("#press").checked]`); got != `["false",false]` {
		t.Errorf("the signal and the checkbox are %s, want both as before the click", got)
	}
	if seen := c.pressSeen(); !slices.Equal(seen.Log, []string{"before", "click", "shard"}) {
		t.Errorf("saw %v", seen.Log)
	}
	c.noPressErrors()
}

// pressFrames counts in e2eFrames the refresh frames of the live connection,
// as the runtime reads them.
const pressFrames = `
globalThis.e2eFrames = 0;
const { read } = ReadableStreamDefaultReader.prototype;
ReadableStreamDefaultReader.prototype.read = async function () {
  const chunk = await read.call(this);
  if (chunk.value) e2eFrames += new TextDecoder().decode(chunk.value).split('"refresh"').length - 1;
  return chunk;
};
`

var (
	pressLiveVersion atomic.Int64
	pressLive        = ui.NewShard0("e2ePress.live", func() templ.Component {
		return rawHTML(func(ctx context.Context) string {
			token, _, _ := strings.Cut(render.Marker(ctx, "x"), " ")
			return pressContent(token, "tap", int(pressLiveVersion.Load()))
		})
	}, ui.Live())
)

// TestTouchTapOverALiveFrameInTheBrowser: a tap on a button of a live shard
// whose answer lands under the finger. A finger's click comes in a task after
// its pointerup; the answer waits for it, and the frames that came meanwhile
// make one request more. The server writes a frame at most every 100 ms: the
// finger goes up once the page has read the last one, which would otherwise
// make a request of its own.
func TestTouchTapOverALiveFrameInTheBrowser(t *testing.T) {
	gen.RegisterScript(pressKey, pressExpressions)
	pressLiveVersion.Store(0)
	answer := newGate()
	var requests atomic.Int64
	assets := ui.Assets()
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, assets)
	mux.HandleFunc("POST "+ui.AssetsPath+"shard/e2ePress.live", func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		answer.wait()
		assets.ServeHTTP(w, r)
	})
	page := inOrder(
		rawHTML(func(context.Context) string {
			return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Tap</title><script>` + recorder + pressFrames + `</script>`
		}),
		ui.Scripts(),
		rawHTML(func(context.Context) string { return `</head><body><div id="panel">` }),
		pressLive.Component(),
		rawHTML(func(context.Context) string {
			return `</div><script>` + pressRecorder + `</script></body></html>`
		}),
	)
	mux.Handle("GET /{$}", ui.Page(func(*http.Request) templ.Component { return page }))
	srv := loggedServer(t, mux)
	defer srv.Close()
	defer srv.CloseClientConnections()
	c, stop := openPage(t, srv.URL+"/")
	defer stop()
	c.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true})
	c.until("the live connection", `document.documentElement.getAttribute("data-templstack-live") === "open"`)
	var frames int
	invalidate := func() {
		pressLiveVersion.Add(1)
		ui.Invalidate(pressLive)
		frames++
		c.until("the frame", fmt.Sprintf("e2eFrames === %d", frames))
	}
	invalidate()
	for start := time.Now(); requests.Load() == 0; time.Sleep(5 * time.Millisecond) {
		if time.Since(start) > testscale.Limit(10*time.Second) {
			t.Fatal("no request for the frame")
		}
	}
	invalidate()
	at := c.pressPoint()
	// A finger held for long is no tap: the answer is released under it.
	down := time.Now()
	c.call("Input.dispatchTouchEvent", map[string]any{"type": "touchStart", "touchPoints": []any{map[string]any{"x": at.X, "y": at.Y}}})
	answer.release(nil, nil)
	c.until("the answer under the finger", `e2ePress.log.includes("before")`)
	invalidate()
	c.call("Input.dispatchTouchEvent", map[string]any{"type": "touchEnd", "touchPoints": []any{}})
	held := time.Since(down)
	c.until("the newest answer", `document.querySelector("#panel div").textContent === "3"`)
	time.Sleep(300 * time.Millisecond)
	if seen, want := c.pressSeen(), []string{"before", "click", "handled", "shard", "before", "shard"}; !slices.Equal(seen.Log, want) || requests.Load() != 2 {
		t.Errorf("saw %v at %v and %d requests, want %v and 2; the finger was down for %s", seen.Log, seen.At, requests.Load(), want, held)
	}
	c.noPressErrors()
}

// TestTouchTapWhoseClickThePageStopsInTheBrowser: a tap on a button of a shard
// whose answer lands under the finger, on a page whose own capture listener on
// the document, there before the runtime's, stops the click. The runtime hears
// the click all the same (browser/press.js): the answer is applied right after
// it, not once the wait of 350 ms for a click is over.
func TestTouchTapWhoseClickThePageStopsInTheBrowser(t *testing.T) {
	// The click wait is made long, so that a slow machine does not decide: a
	// click the runtime missed ends the press seconds later, one it heard at once.
	c, stop := openPress(t, "stopped", "press.js", strings.NewReplacer("clickWait = 350", "clickWait = 5000"))
	defer stop()
	c.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true})
	at := c.pressPoint()
	// A finger held for long is no tap: it goes up as soon as the answer came.
	down := time.Now()
	c.call("Input.dispatchTouchEvent", map[string]any{"type": "touchStart", "touchPoints": []any{map[string]any{"x": at.X, "y": at.Y}}})
	c.evaluate(`(() => { const feed = document.querySelector("#feed"); feed.value = "3"; feed.dispatchEvent(new Event("input", { bubbles: true })); })()`)
	c.until("the answer under the finger", `e2ePress.log.includes("before")`)
	c.call("Input.dispatchTouchEvent", map[string]any{"type": "touchEnd", "touchPoints": []any{}})
	held := time.Since(down)
	c.until("the answer applied", `e2ePress.log.includes("shard")`)
	seen := c.pressSeen()
	if want := []string{"before", "up", "click", "shard"}; !slices.Equal(seen.Log, want) {
		t.Fatalf("saw %v at %v, want %v; the finger was down for %s", seen.Log, seen.At, want, held)
	}
	waited := seen.At[3] - seen.At[1]
	t.Logf("applied %.0f ms after the release", waited)
	if waited >= 3000 {
		t.Errorf("applied %.0f ms after the release, want it right after the click", waited)
	}
	c.noPressErrors()
}
