//go:build e2e

package e2e_test

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json/v2"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed reactiveE2e.js
var reactiveDriver string

// reactiveKey is the script key of the hand-written expression table, unique
// to this test and hexadecimal like generated keys.
const reactiveKey = "e2e1ac7e"

// reactiveExpressions is the table; the comment on each line gives its index.
const reactiveExpressions = `[` +
	`[(count) => () => { count.set($.add(count.get(), 1n)); }, "s"],` + // 0: plus
	`[(count) => $.mul(count.get(), 2n), "s"],` + // 1: the computed doubled
	`[(d) => d.get(), "s"],` + // 2: its text
	`[(count) => $.rem(count.get(), 2n) !== 0n, "s"],` + // 3: class odd
	`[(flag) => (flag.get() ? "red" : ""), "s"],` + // 4: style color
	`[(x) => x.get(), "s"],` + // 5: a value as text
	`[(count) => count.get(), "s"],` + // 6: effect compute
	`[(changes) => (v) => { changes.set($.add(changes.get(), 1n)); }, "s"],` + // 7: effect apply
	`[(result, p) => async () => { result.set((await p.call(21n))); }, "sp"],` + // 8: call
	`[(p) => p.pending(), "p"],` + // 9: disabled while pending
	`[(p) => p.failed(), "p"],` + // 10: failure text
	// The rest use typed descriptors. A todo is {Title:t,Done:b,Points:i}.
	`[(todos) => todos.get().reduce((sum, t) => $.add(sum, t.Points), 0n), ["s[` + todoType + `]"]],` + // 11: points
	`[(todos) => () => { todos.set([...todos.get(), { Title: "x", Done: false, Points: 5n }]); }, ["s[` + todoType + `]"]],` + // 12: add
	`[(todos) => todos.get().length, ["s[` + todoType + `]"]],` + // 13: count
	`[(bg) => bg.get(), ["st"]],` + // 14: a style value
	`[(bg) => () => { bg.set("url(https://example.invalid/x)"); }, ["st"]],` + // 15: an unsafe one
	`[(d) => $.add(d.get(), 1n), ["si"]],` + // 16: c, derived from the doubled count
	`[(c, d) => $.add(c.get(), d.get()), ["si", "si"]],` + // 17: c + doubled
	`[(echo, name) => () => { echo.set(name.get()); }, ["st", "st"]],` + // 18: copies the typed name
	`[(b) => String(b.get()), ["sb"]],` + // 19: a bool as text
	`[(n) => () => { n.set($.add(n.get(), 1n)); }, ["si"]],` + // 20: counts custom events
	`[(n) => n.get(), ["si"]]` + // 21: an int as text
	`]`

const todoType = `{Title:t,Done:b,Points:i}`

// todos is the signal entry of a slice of two todos, worth 5 points.
const todos = `[7,"[` + todoType + `]",[{"Title":"a","Done":false,"Points":"2"},{"Title":"b","Done":true,"Points":"3"}]]`

// The procedure takes a moment, so the page can see it pending.
var _ = ui.NewProc1("e2eReactive.double", func(cx *ui.Cx, n int) int {
	time.Sleep(150 * time.Millisecond)
	return n * 2
})

// pageToken is the render's token the page announces; every marker
// attribute the framework writes starts with it.
const pageToken = "ABCDEFGHIJKLMNOPQRSTUVWX27"

// marker writes the attribute data-ts-KEY.INDEX="TOKEN KIND NAME PAYLOAD".
func marker(index, kind, name, payload string) string {
	return untokened(index, kind, name, pageToken+" "+kind, payload)
}

// untokened writes a marker attribute whose value starts with prefix
// instead of the token and kind: a forgery, or a marker without token.
func untokened(index, kind, name, prefix, payload string) string {
	return ` data-ts-` + reactiveKey + `.` + index + `="` + html.EscapeString(prefix+" "+name+" "+payload) + `"`
}

// model writes data-ts-model="TOKEN PAYLOAD".
func model(payload string) string {
	return ` data-ts-model="` + html.EscapeString(pageToken+" "+payload) + `"`
}

// textMarker writes a reactive text showing text.
// textMarker writes a reactive text showing text, with the page's token in
// both comments.
func textMarker(index, payload, text string) string {
	return `<!--ts$ ` + pageToken + ` ` + reactiveKey + `.` + index + ` ` + payload + `-->` + text + `<!--/ts$ ` + pageToken + `-->`
}

// plainText writes a reactive text without token, as a forgery would.
func plainText(index, payload, text string) string {
	return `<!--ts$ ` + reactiveKey + `.` + index + ` ` + payload + `-->` + text + `<!--/ts$-->`
}

var reactivePage = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Reactive</title>` +
	`<script src="/e2e/recorder.js"></script>` +
	`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="reactive1"></script></head><body>` +
	`<button id="plus"` + marker("0", "e", "click", `[[0,"i","2"]]`) + `>+</button>` +
	`<span id="double">` + textMarker("2", `[[1,"=","`+reactiveKey+`.1",[[0,"i","2"]]]]`, "4") + `</span>` +
	// c derived from the doubled count; the second text names the doubled
	// count by a short reference to the entry nested in c, which the first
	// text registered already.
	`<span id="cOnly">` + textMarker("2", `[[20,"=","`+reactiveKey+`.16",[[1,"=","`+reactiveKey+`.1",[[0,"i","2"]]]]]]`, "5") + `</span>` +
	`<span id="cPlusDouble">` + textMarker("17", `[[20,"=","`+reactiveKey+`.16",[[1,"=","`+reactiveKey+`.1",[[0,"i","2"]]]]],[1,"="]]`, "9") + `</span>` +
	`<p id="odd" class="box"` + marker("3", "c", "odd", `[[0,"i","2"]]`) + `>parity</p>` +
	`<p id="styled"` + marker("4", "y", "color", `[[2,"b",false]]`) + `>styled</p>` +
	`<input id="flag" type="checkbox"` + model(`[[2,"b",false]]`) + `>` +
	// A handler before the two-way binding on the same field: it sees the
	// typed text already in the signal.
	`<input id="named"` + marker("18", "e", "input", `[[31,"t",""],[30,"t",""]]`) + model(`[[30,"t",""]]`) + `>` +
	`<span id="echo">` + textMarker("14", `[[31,"t",""]]`, "") + `</span>` +
	// A select whose selected option disagrees with its signal: the signal
	// wins at start.
	`<select id="pick"` + model(`[[32,"t","x"]]`) + `><option value="x">X</option><option value="y" selected>Y</option></select>` +
	// A checkbox whose clicks a listener of the page cancels: signal and
	// box agree in the end.
	`<input id="guarded" type="checkbox"` + model(`[[33,"b",false]]`) + `>` +
	// A custom event bound through the event marker.
	`<div id="custom"` + marker("20", "e", "my:event", `[[34,"i","0"]]`) + `>` + textMarker("21", `[[34,"i","0"]]`, "0") + `</div>` +
	`<span id="guardedText">` + textMarker("19", `[[33,"b",false]]`, "false") + `</span>` +
	`<input id="num" type="number" step="any" value="1.5"` + model(`[[3,"f","1.5"]]`) + `>` +
	`<span id="numText">` + textMarker("5", `[[3,"f","1.5"]]`, "1.5") + `</span>` +
	`<input id="ra" type="radio" name="choice" value="a" checked` + model(`[[4,"t","a"],"a"]`) + `>` +
	`<input id="rb" type="radio" name="choice" value="b"` + model(`[[4,"t","a"],"b"]`) + `>` +
	`<span id="choice">` + textMarker("5", `[[4,"t","a"]]`, "a") + `</span>` +
	`<!--ts! ` + pageToken + ` ` + reactiveKey + `.6 ` + reactiveKey + `.7 [[[0,"i","2"]],[[5,"i","0"]]]-->` +
	`<span id="changes">` + textMarker("5", `[[5,"i","0"]]`, "0") + `</span>` +
	`<button id="call"` + marker("8", "e", "click", `[[6,"i","0"],"e2eReactive.double"]`) +
	marker("9", "b", "disabled", `["e2eReactive.double"]`) + `>call</button>` +
	`<span id="result">` + textMarker("5", `[[6,"i","0"]]`, "0") + `</span>` +
	`<span id="failed">` + textMarker("10", `["e2eReactive.double"]`, "") + `</span>` +
	`<span id="points">` + textMarker("2", `[[8,"=","`+reactiveKey+`.11",[`+todos+`]]]`, "5") + `</span>` +
	`<span id="todoCount">` + textMarker("13", `[`+todos+`]`, "2") + `</span>` +
	`<button id="addTodo"` + marker("12", "e", "click", `[`+todos+`]`) + `>add</button>` +
	// A style toggle given a value the rules refuse: the style stays as
	// rendered.
	`<p id="background" style="background-color: teal"` + marker("14", "y", "background-color", `[[9,"t","teal"]]`) + `>bg</p>` +
	`<button id="unsafeStyle"` + marker("15", "e", "click", `[[9,"t","teal"]]`) + `>unsafe</button>` +
	// A forged marker without the token, as an attacker could slip into the
	// page: it names the plus handler, and its click must do nothing.
	`<button id="forged"` + untokened("0", "e", "click", "e", `[[0,"i","2"]]`) + `>forged</button>` +
	// A forged comment marker without the token: it may not do anything.
	`<span id="forgedText">` + plainText("2", `[[1,"=","`+reactiveKey+`.1",[[0,"i","2"]]]]`, "forged") + `</span>` +
	`<script type="module" src="/e2e/driver.js"></script></body></html>`

// plainPage announces no token and its markers carry none: nothing binds.
var plainPage = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Plain</title>` +
	`<script src="/e2e/recorder.js"></script>` +
	`<script type="module" src="` + ui.AssetsPath + `runtime.js"></script></head><body>` +
	`<button id="plus"` + untokened("0", "e", "click", "e", `[[0,"i","2"]]`) + `>+</button>` +
	`<span id="double">` + plainText("2", `[[1,"=","`+reactiveKey+`.1",[[0,"i","2"]]]]`, "4") + `</span>` +
	`<script type="module" src="/e2e/plain.js"></script></body></html>`

// plainDriver clicks the plain page's button and writes what it saw.
const plainDriver = `const wait = (ms) => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ms); return promise; };
const seen = { ready: await e2eReady(), before: document.querySelector("#double").textContent };
document.querySelector("#plus").click();
await wait(0);
seen.after = document.querySelector("#double").textContent;
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
`

func reactiveServer() http.Handler {
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, anyBuild(ui.Assets()))
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/driver.js", script(reactiveDriver))
	mux.Handle("/e2e/plain.js", script(plainDriver))
	mux.Handle("/e2e/listeners.js", script(listenerCounter))
	mux.Handle("/e2e/window.js", script(windowDriver))
	mux.Handle(ui.AssetsPath+"pages.js", script(`export default ["/win/a","/win/b"];`))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		pages := map[string]string{"/": reactivePage, "/plain": plainPage, "/win/a": windowPageA, "/win/b": windowPageB}
		page, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if page == windowPageA || page == windowPageB {
			w.Header().Set("X-Templstack-Page", windowBuild)
		}
		w.Write([]byte(page))
	})
	return mux
}

// reactiveDump opens url in Chrome and returns what its driver wrote. The
// server keeps no state, so a repeated load starts from the same page.
func reactiveDump(t *testing.T, url string) map[string]any {
	t.Helper()
	found := driverResult(t, func() []byte { return reactiveChrome(t, url) })
	t.Logf("the driver saw %s", html.UnescapeString(string(found)))
	var seen map[string]any
	if err := json.Unmarshal([]byte(html.UnescapeString(string(found))), &seen); err != nil {
		t.Fatal(err)
	}
	return seen
}

// reactiveChrome opens url in Chrome and returns the document once it settled.
func reactiveChrome(t *testing.T, url string) []byte {
	t.Helper()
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
		"--user-data-dir="+profile,
		virtualTimeBudget, "--dump-dom", url)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	dom, err := command.Output()
	if err != nil {
		t.Fatalf("chrome: %v\n%s", err, stderr.String())
	}
	return dom
}

func TestReactiveInTheBrowser(t *testing.T) {
	gen.RegisterScript(reactiveKey, reactiveExpressions)
	srv := httptest.NewServer(reactiveServer())
	defer srv.Close()

	// A page without a token binds nothing and says so once.
	plain := reactiveDump(t, srv.URL+"/plain")
	if want := map[string]any{
		"ready": true, "before": "4", "after": "4",
		"errors": []any{
			"error: templstack: the runtime did not find its own script element; nothing was bound",
			"error: templstack: the page announces no build; links load as documents",
		},
	}; !reflect.DeepEqual(plain, want) {
		t.Errorf("page without token: saw %v, want %v", plain, want)
	}

	seen := reactiveDump(t, srv.URL+"/")
	want := map[string]any{
		"ready": true,

		"doubleInitial": "4", "oddInitial": false, "changesInitial": "0",
		"doubleAfterOne": "6", "oddAfterOne": true, "classAfterOne": "box odd", "changesAfterOne": "1",
		"doubleAfterTwo": "8", "oddAfterTwo": false, "changesAfterTwo": "2",
		"cInitial": "5", "cPlusDoubleInitial": "9", "cAfterTwo": "9", "cPlusDoubleAfterTwo": "17",
		"echoAfterTyping": "ann",
		"pickValue":       "x", "pickSelected": []any{true, false},
		"guardedAfterClick": []any{false, "false"}, "guardedAfterUserClick": []any{false, "false"},
		"guardedAfterLetThrough": []any{true, "true"},
		"customEvents":           "2",

		"colorInitial": "", "colorChecked": "red", "colorUnchecked": "",
		"changesAfterFlag": "2",

		"numAfterTyping": "2.25", "numAfterInvalid": "2.25",

		"choiceAfterB": "b", "raChecked": false, "rbChecked": true,

		"disabledInitially": false, "disabledWhileCalling": true,
		"result": "42", "disabledAfter": false, "failed": "",

		"pointsInitial": "5", "todosInitial": "2",
		"pointsAfterAdd": "10", "todosAfterAdd": "3",
		"pointsAfterTwo": "15", "todosAfterTwo": "4",

		"backgroundAfterRefusal": "teal",

		// The forged marker, without the token, did nothing and logged
		// nothing.
		"forgedDidNothing":    true,
		"forgedTextUntouched": true,

		// The one expected error: the refused style value, reported without
		// the value.
		"consoleErrors": []any{"error: templstack: " + reactiveKey + ".14 refused a style value"},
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
}

// windowKey is the script key of the window pages' expression table.
const windowKey = "e2e3d0c5"

const windowExpressions = `[` +
	`[(last) => (e) => { last.set(e.key()); }, ["st"]],` + // 0: keeps the key
	`[(last) => last.get(), ["st"]],` + // 1: its text
	`[(n) => () => { n.set($.add(n.get(), 1n)); }, ["si"]],` + // 2: counts
	`[(n) => n.get(), ["si"]]` + // 3: its text
	`]`

// windowBuild is the build the window pages announce and their responses
// name, so that navigation between them happens in place.
const windowBuild = "winbuild1"

// windowMarker writes data-ts-KEY.INDEX="TOKEN KIND NAME PAYLOAD" for the
// window pages' table.
func windowMarker(index, kind, name, payload string) string {
	return ` data-ts-` + windowKey + `.` + index + `="` + html.EscapeString(pageToken+" "+kind+" "+name+" "+payload) + `"`
}

// windowText writes a reactive text of the window pages' table.
func windowText(index, payload, text string) string {
	return `<!--ts$ ` + pageToken + ` ` + windowKey + `.` + index + ` ` + payload + `-->` + text + `<!--/ts$ ` + pageToken + `-->`
}

// windowPage writes a page with the head every window page shares: the
// same build and head digest, so a link between them is followed in place.
func windowPage(title, body string) string {
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>` + title + `</title>` +
		`<script src="/e2e/recorder.js"></script><script src="/e2e/listeners.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="` + windowBuild +
		`" data-templstack-head="winhead1"></script></head><body>` + body + `</body></html>`
}

var (
	// Page A: a keydown handler on the window and a visibilitychange
	// handler on the document, each on an element of its own.
	windowPageA = windowPage("Window A", `<div id="keysA"`+windowMarker("0", "w", "keydown", `[[0,"t",""]]`)+`>`+windowText("1", `[[0,"t",""]]`, "")+`</div>`+
		`<p id="hiddenA"`+windowMarker("2", "d", "visibilitychange", `[[1,"i","0"]]`)+`>`+windowText("3", `[[1,"i","0"]]`, "0")+`</p>`+
		`<a id="toB" href="/win/b">B</a><script type="module" src="/e2e/window.js"></script>`)
	// Page B: a keydown handler of its own.
	windowPageB = windowPage("Window B", `<div id="keysB"`+windowMarker("0", "w", "keydown", `[[0,"t",""]]`)+`>`+windowText("1", `[[0,"t",""]]`, "")+`</div>`)
)

// listenerCounter, a classic script in the head, counts the keydown
// listeners on the window as the runtime adds and removes them, before the
// runtime takes the functions from EventTarget.prototype.
const listenerCounter = `globalThis.e2eWindowKeydown = 0;
const live = new Set();
const add = EventTarget.prototype.addEventListener;
const remove = EventTarget.prototype.removeEventListener;
EventTarget.prototype.addEventListener = function (type, listener, options) {
  // Not the runtime's own, which it keeps in the capture phase for the life
  // of the document (press.js): the page's handlers are counted.
  if (this === window && type === "keydown" && options?.capture !== true) live.add(listener);
  globalThis.e2eWindowKeydown = live.size;
  return add.call(this, type, listener, options);
};
EventTarget.prototype.removeEventListener = function (type, listener, options) {
  if (this === window && type === "keydown") live.delete(listener);
  globalThis.e2eWindowKeydown = live.size;
  return remove.call(this, type, listener, options);
};
`

// windowDriver presses a key on the window of page A, fires
// visibilitychange on its document, follows the link to page B in place and
// presses a key again, writing what it saw.
const windowDriver = `const wait = (ms) => { const { promise, resolve } = Promise.withResolvers(); setTimeout(resolve, ms); return promise; };
const text = (selector) => document.querySelector(selector)?.textContent ?? null;
const seen = {};
try {
  seen.ready = await e2eReady();
  globalThis.e2eSameDocument = true;
  seen.listenersOnA = globalThis.e2eWindowKeydown;
  dispatchEvent(new KeyboardEvent("keydown", { key: "a" }));
  await wait(0);
  seen.keysA = text("#keysA");
  document.dispatchEvent(new Event("visibilitychange"));
  await wait(0);
  seen.hiddenA = text("#hiddenA");
  document.querySelector("#toB").click();
  for (let i = 0; i < 300 && text("#keysB") === null; i++) await wait(10);
  await wait(20);
  seen.inPlace = globalThis.e2eSameDocument === true && text("#keysA") === null;
  seen.listenersOnB = globalThis.e2eWindowKeydown;
  dispatchEvent(new KeyboardEvent("keydown", { key: "b" }));
  await wait(0);
  seen.keysB = text("#keysB");
} catch (error) {
  seen.failure = String(error);
}
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
`

// Scenarios "Key on the window" and "Navigation in place": a window handler
// runs for a key pressed on the window, and after navigation in place to
// another page only that page's listener is left.
func TestWindowEventsInTheBrowser(t *testing.T) {
	gen.RegisterScript(windowKey, windowExpressions)
	srv := httptest.NewServer(reactiveServer())
	defer srv.Close()

	seen := reactiveDump(t, srv.URL+"/win/a")
	want := map[string]any{
		"ready": true, "listenersOnA": 1.0, "keysA": "a", "hiddenA": "1",
		"inPlace": true, "listenersOnB": 1.0, "keysB": "b",
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}
