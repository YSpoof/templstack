//go:build e2e

package e2e_test

import (
	_ "embed"
	"net/http"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed callsThreeE2e.js
var callsThreeDriver string

// callsThreeKey is the script key of this test's hand-written expression
// table, in the form the translator gives (internal/transpile tests).
const callsThreeKey = "e2ec3a11"

// callsThreeExpressions is the table; the comment on each line gives its
// index.
const callsThreeExpressions = `[` +
	`[(s) => s.get(), ["st"]],` + // 0: a string as text
	`[(s) => (e) => { s.set(e.targetData("li", "key")); }, ["st"]],` + // 1: e.TargetData
	`[(s) => (e) => { s.set(e.pointerType() + " " + String(e.button()) + " " + String(e.buttons())); }, ["st"]],` + // 2: pointer facts
	`[(s) => (e) => { s.set(e.pointerType() + " " + String(e.button()) + " " + String(e.buttons())); }, ["st"]],` + // 3: the same, on a key
	`[(menu, opener) => () => { menu.showPopoverAt(opener); }, ["r", "r"]],` + // 4: ShowPopoverAt
	`[(panel) => () => { panel.scrollToChild(6n, "center"); }, ["r"]],` + // 5: ScrollToChild(6, AlignCenter)
	`[(panel) => () => { panel.scrollToChild(2n, "center", "smooth"); }, ["r"]],` + // 6: ScrollToChild(2, AlignCenter, Smooth)
	`[(s) => s.get(), ["st"]],` + // 7: a string, for a second style toggle
	`[(s) => () => { s.set("120px"); }, ["st"]],` + // 8: moves the dot
	`[(s) => () => { s.set(""); }, ["st"]],` + // 9: empties a value
	`[(menu, opener) => () => { menu.showPopoverAt(opener); menu.focusFirst("li, button"); }, ["r", "r"]],` + // 10: ShowPopoverAt, FocusFirst("li, button")
	`[(s) => (e) => { s.set(String(e.open())); }, ["st"]],` + // 11: e.Open() on beforetoggle
	`[(s) => () => { s.set("50px"); }, ["st"]]` + // 12: sets a value that was empty at render
	`]`

// callsThreeText writes a reactive text of the table that shows text at
// first.
func callsThreeText(index, payload, text string) string {
	return `<!--ts$ ` + pageToken + ` ` + callsThreeKey + `.` + index + ` ` + payload + `-->` + text + `<!--/ts$ ` + pageToken + `-->`
}

var callsThreePage = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Calls three</title>` +
	`<script src="/e2e/recorder.js"></script><link rel="stylesheet" href="/e2e/callsthree.css">` +
	`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + pageToken + `" data-templstack-build="callsthree1"></script></head><body>` +
	`<ul id="rows" data-key="list"` + optionsMarkerOf(callsThreeKey, "1", "e", "click", `[[0,"t",""]]`) + `>` +
	`<li data-key="7"><button id="play7">play <b id="deep7">7</b></button></li><li id="bare"><button id="playBare">bare</button></li></ul>` +
	`<span id="picked">` + callsThreeText("0", `[[0,"t",""]]`, "") + `</span>` +
	`<div id="pad"` + optionsMarkerOf(callsThreeKey, "2", "e", "pointerdown", `[[1,"t",""]]`) + optionsMarkerOf(callsThreeKey, "3", "e", "keydown", `[[1,"t",""]]`) + ` tabindex="0">pad</div>` +
	`<span id="pointer">` + callsThreeText("0", `[[1,"t",""]]`, "") + `</span>` +
	`<button id="opener"` + refMarker("2") + optionsMarkerOf(callsThreeKey, "4", "e", "click", `[3,2]`) + `>menu</button>` +
	`<button id="lost"` + optionsMarkerOf(callsThreeKey, "4", "e", "click", `[3,4]`) + `>no anchor</button>` +
	`<menu id="menu" popover` + refMarker("3") + `><li>one</li></menu>` +
	`<button id="centre"` + optionsMarkerOf(callsThreeKey, "5", "e", "click", `[5]`) + `>centre</button>` +
	`<button id="smooth"` + optionsMarkerOf(callsThreeKey, "6", "e", "click", `[5]`) + `>smooth</button>` +
	`<div id="panel"` + refMarker("5") + `><p>0</p><p>1</p><p>2</p><p>3</p><p>4</p><p>5</p><p id="six">6</p><p>7</p><p>8</p><p>9</p></div>` +
	`<div id="dot" style="position:fixed;left:40px;top:8px;"` + optionsMarkerOf(callsThreeKey, "0", "y", "left", `[[6,"t","40px"]]`) +
	optionsMarkerOf(callsThreeKey, "7", "y", "top", `[[7,"t","8px"]]`) + `>dot</div>` +
	`<button id="move"` + optionsMarkerOf(callsThreeKey, "8", "e", "click", `[[6,"t","40px"]]`) + `>move</button>` +
	`<p id="stored" style="display:grid;width:10px;"` + optionsMarkerOf(callsThreeKey, "0", "y", "width", `[[9,"t","10px",["l","e2eWidth"]]]`) + `>stored</p>` +
	`<p id="margins" style="margin:4px;margin-left:8px;"` + optionsMarkerOf(callsThreeKey, "0", "y", "margin-left", `[[10,"t","8px"]]`) + `>margins</p>` +
	`<button id="unset"` + optionsMarkerOf(callsThreeKey, "9", "e", "click", `[[10,"t","8px"]]`) + `>unset</button>` +
	`<div><p id="bar" style="width:10px;">bar</p></div>` +
	`<div><p id="styledBar" style="width:10px;"` + optionsMarkerOf(callsThreeKey, "0", "y", "width", `[[8,"t","10px"]]`) + `>bar</p></div>` +
	`<p id="firstNew" style="color: rgb(255, 0, 0)">new</p><div id="freshShard"></div>` +
	`<button id="openFocus"` + optionsMarkerOf(callsThreeKey, "10", "e", "click", `[7,2]`) + `>menu with focus</button>` +
	`<menu id="focusMenu" popover` + refMarker("7") + optionsMarkerOf(callsThreeKey, "11", "e", "beforetoggle", `[[11,"t",""]]`) + `><li id="plain">plain</li><button id="item1" hidden>one</button><button id="item2">two</button><button id="item3">three</button></menu>` +
	`<span id="beforeState">` + callsThreeText("0", `[[11,"t",""]]`, "") + `</span>` +
	`<div id="lazy"` + optionsMarkerOf(callsThreeKey, "0", "y", "width", `[[12,"t",""]]`) + `>lazy</div>` +
	`<button id="fill"` + optionsMarkerOf(callsThreeKey, "12", "e", "click", `[[12,"t",""]]`) + `>fill</button>` +
	`<div id="tall"></div>` +
	`<script type="module" src="/e2e/callsthree.js"></script></body></html>`

// callsThreeStyles places the anchored menu below its anchor.
const callsThreeStyles = `#menu { position-anchor: auto; position-area: bottom span-right; margin: 0; padding: 0; }
body { margin: 0; }
#opener { margin: 120px 0 0 200px; }
#panel { height: 100px; overflow: auto; }
#panel p { height: 30px; margin: 0; }
#tall { height: 3000px; }
`

// strictStyles is selfPolicy: style-src 'self' without style-src-attr, so
// the browser applies no style attribute of the page's markup, nor one a
// script writes with setAttribute; the style object stays writable.
const strictStyles = selfPolicy

// violationLog keeps every violation of the policy with the script or
// document it came from, apart from the errors the drivers report: the
// page's own style attributes report one each at parse.
const violationLog = `localStorage.setItem("e2eWidth", '"30px"');
document.addEventListener("securitypolicyviolation", (e) => (globalThis.e2eViolations ??= []).push({ directive: e.effectiveDirective, source: e.sourceFile }));
`

// callsThreeServer serves the page, its driver, its stylesheet and the
// runtime, all under strictStyles.
func callsThreeServer() *http.ServeMux {
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", script(recorder+violationLog))
	mux.Handle("/e2e/callsthree.js", script(callsThreeDriver))
	mux.HandleFunc("/e2e/callsthree.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		w.Write([]byte(callsThreeStyles))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(callsThreePage))
	})
	strict := http.NewServeMux()
	strict.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", strictStyles)
		mux.ServeHTTP(w, r)
	})
	return strict
}

// TestCallsThreeInTheBrowser runs the browser calls of add-browser-calls-three
// in Chrome: e.TargetData on a list reads the data-key of the row a click
// inside it came from, "" for a row without one; the pointer facts of a
// pen's press and of a key, which has none; ShowPopoverAt opens a menu
// whose CSS places it below its anchor, and opens it unanchored for a ref
// whose element is not in the page (ref 4 names none); FocusFirst after
// opening a menu whose first item is hidden focuses the second; e.Open() in an
// on.BeforeToggle handler reads the state the popover goes to, and
// beforetoggle fires before showPopover returns where toggle fires after; ScrollToChild with
// AlignCenter centres a line in its panel and leaves the page's scroll as it
// was. Smooth scrolls smoothly, still short of the line right after the
// click, and at once where Chrome's flag --force-prefers-reduced-motion
// makes the visitor prefer reduced motion. The page runs under
// strictStyles: two style toggles place a dot whose style attribute the
// browser ignored, static position included, and follow a signal; a
// paragraph whose width reads a stored value keeps its static display; an
// emptied margin-left falls back to the static margin, as the server would
// render it. A shard
// answer, morphed in by the runtime's morph with the page's token, gives a
// kept paragraph with a Style marker a new width through its style object,
// and writes the new style attribute of a plain paragraph as an attribute,
// which the policy blocks: its width stays and the runtime's write reports
// the one violation from a runtime module. A new plain element with a
// static style attribute stays unstyled wherever it comes from: the first
// document, a shard answer the runtime parses in a template (its violation
// reported from the runtime's module), a page navigation parses with
// DOMParser and adopts. Violations are told apart by their source: the
// page's six style attributes report theirs from the document at parse. A
// seventh element, whose Style value is empty at render, has no style
// attribute and reports none, nor does the write of its value by a handler.
func TestCallsThreeInTheBrowser(t *testing.T) {
	gen.RegisterScript(callsThreeKey, callsThreeExpressions)
	for _, reduced := range []bool{false, true} {
		var flags []string
		if reduced {
			flags = append(flags, "--force-prefers-reduced-motion")
		}
		expect(t, realTimeResult(t, callsThreeServer(), "/", flags...), map[string]any{
			"ready":             true,
			"targetData":        []any{"7", ""},
			"pointer":           []any{"pen 0 1", " 0 0"},
			"anchored":          map[string]any{"open": true, "below": true},
			"unanchored":        map[string]any{"open": true, "below": false},
			"focusFirst":        map[string]any{"open": true, "active": "item2"},
			"beforeToggle":      map[string]any{"states": []any{"true", "false"}, "order": []any{"before open", "returned", "toggle open"}},
			"centred":           map[string]any{"panelScrolled": true, "centred": true, "pageScrollKept": true},
			"smooth":            map[string]any{"reduced": reduced, "atOnce": reduced, "arrived": true},
			"undefinedBehavior": []any{true, true},
			"style": map[string]any{
				"bound":     []any{"fixed", "40px", "8px"},
				"moved":     "120px",
				"plainKept": true, "morphed": "20px", "stored": []any{"grid", "30px"}, "margins": []any{"8px 4px", "4px 4px"},
				"lazy":      map[string]any{"attribute": false, "width": "50px"},
				"fromParse": 6.0, "fromRuntime": 2.0, "runtimeDirective": "style-src-attr",
			},
			"fresh": map[string]any{"red": []any{false, false, false}, "shardViolations": []any{"style-src-attr true"}},
		})
	}
}
