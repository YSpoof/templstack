//go:build e2e

package e2e_test

import (
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// blockLiveKey is the script key of the page of blockLiveRows; a page of other
// rows has one of its own. Its expression table: 0 counts the version up, 1 is
// its text, and from blockLiveFirst on stands the block of each row.
const (
	blockLiveKey   = "e2e5a7e2"
	blockLiveFirst = 2
)

// blockLiveToken is the page's token.
const blockLiveToken = "BLOCKLIVETOKENBLOCKLIVETO2"

// blockLiveRow is a liveRow whose radio buttons, or with options those of a
// select, are the rows of a for loop of a block. Its renders name them, "!"
// for a marked one. The radio buttons are bound two ways to a signal that
// holds signal at first, unless that is "". A click on the radio button of
// value counts, or with it "select" each input of the select, counts the
// version up.
type blockLiveRow struct {
	liveRow
	options bool
	signal  string
	counts  string // "" for none
}

var blockLiveRows = []blockLiveRow{
	{liveRow: liveRow{id: "rowNewMark", renders: []string{"a b c", "a b c!", "a! b c"},
		steps: []liveStep{radioStep("b")}, left: "b",
		shows: []string{"b", "b"}, fresh: []string{"c", "a"}, kept: "yes", likeText: true}}, // fresh page: c, a
	{liveRow: liveRow{id: "rowAddedMarked", renders: []string{"a b", "d! a b"},
		steps: []liveStep{radioStep("b")}, left: "b",
		shows: []string{"b"}, fresh: []string{"d"}, kept: "yes", likeText: true}}, // fresh page: d
	{liveRow: liveRow{id: "rowMoved", renders: []string{"a! b c", "c! b a"},
		steps: []liveStep{radioStep("b")}, left: "b",
		shows: []string{"b"}, fresh: []string{"c"}, kept: "yes", likeText: true}}, // fresh page: c
	{liveRow: liveRow{id: "rowRemoved", renders: []string{"a! b c", "a! c", "a c!"},
		steps: []liveStep{radioStep("b")}, left: "b",
		shows: []string{"a", "c"}, fresh: []string{"a", "c"}, kept: "no"}}, // fresh page: a, c
	{liveRow: liveRow{id: "rowUntouched", renders: []string{"a! b c", "a b c!", "a! b c"}, left: "a",
		shows: []string{"c", "a"}, fresh: []string{"c", "a"}, likeText: true}}, // fresh page: c, a
	{signal: "b", liveRow: liveRow{id: "rowBound", renders: []string{"a b! c", "a! b c", "a b c d!"},
		steps: []liveStep{radioStep("c")}, left: "c",
		shows: []string{"c", "c"}, fresh: []string{"a", "d"}, kept: "yes", likeText: true}}, // fresh page: a, d
	{signal: "b", liveRow: liveRow{id: "rowBoundUntouched", renders: []string{"a b! c", "a! b c", "a b c d!"}, left: "b",
		shows: []string{"b", "b"}, fresh: []string{"a", "d"}}}, // fresh page: a, d
	{options: true, liveRow: liveRow{id: "optionNewMark", renders: []string{"a dory b", "a dory b!", "a! dory b"},
		steps: []liveStep{arrowDown}, left: "dory",
		shows: []string{"dory", "dory"}, fresh: []string{"b", "a"}, kept: "yes", likeText: true}}, // fresh page: b, a
	{options: true, liveRow: liveRow{id: "optionAddedMarked", renders: []string{"a dory", "q! a dory"},
		steps: []liveStep{arrowDown}, left: "dory",
		shows: []string{"dory"}, fresh: []string{"q"}, kept: "yes", likeText: true}}, // fresh page: q
	{options: true, liveRow: liveRow{id: "optionRemoved", renders: []string{"a! b dory", "a! b", "a b!"},
		steps: []liveStep{arrowDown, arrowDown}, left: "dory",
		shows: []string{"a", "b"}, fresh: []string{"a", "b"}, kept: "no"}}, // fresh page: a, b
}

// words are the names of the rows of render version.
func (row blockLiveRow) words(version int) []string {
	return strings.Fields(row.renders[min(version, len(row.renders)-1)])
}

// item is the markup of the i-th row's radio button or option of word.
func (row blockLiveRow) item(key string, i int, word string) string {
	name, marked := strings.CutSuffix(word, "!")
	if row.options {
		return normalOptions(optionCase{}.optionList(word))
	}
	checked := ""
	if marked {
		checked = name
	}
	item := strings.ReplaceAll(liveRadios(name, checked), "$id", row.id)
	if row.counts == name {
		item = strings.Replace(item, `<input`, `<input`+countsOn(key, "click"), 1)
	}
	if row.signal == "" {
		return item
	}
	model := fmt.Sprintf(`%s [[%d,"t",%q],%q]`, blockLiveToken, i+1, row.signal, name)
	return strings.Replace(item, `<input`, `<input data-ts-model="`+html.EscapeString(model)+`"`, 1)
}

// countsOn is the marker of the handler of event that counts the version up.
func countsOn(key, event string) string {
	return ` data-ts-` + key + `.0="` + html.EscapeString(blockLiveToken+` e `+event+` [[0,"i","0"]]`) + `"`
}

// function is the block of row, the i-th, in the browser, in the generator's
// form.
func (row blockLiveRow) function(key string, i int) string {
	var renders [][][2]string
	for version := range row.renders {
		var items [][2]string
		for _, word := range row.words(version) {
			items = append(items, [2]string{strings.TrimSuffix(word, "!"), row.item(key, i, word)})
		}
		renders = append(renders, items)
	}
	data, err := json.Marshal(renders)
	if err != nil {
		panic(err)
	}
	return `[(n) => (b) => {
const renders = ` + string(data) + `;
let o = b.list();
for (const [key, markup] of renders[Math.min(Number(n.get()), renders.length - 1)]) { b.row(o.length, key); o += markup; b.rowEnd(o.length); }
return o + b.listEnd();
}, ["si"]]`
}

// blockLiveContent writes rows as the server renders version, in the
// markers of its block.
func blockLiveContent(key string, rows []blockLiveRow, version int) string {
	var b strings.Builder
	for i, row := range rows {
		b.WriteString(`<div class="row" id="` + row.id + `">`)
		switch {
		case row.counts == "select":
			b.WriteString(`<select` + countsOn(key, "input") + `>`)
		case row.options:
			b.WriteString(`<select>`)
		}
		fmt.Fprintf(&b, `<!--ts%% %s %s.%d [[0,"i","%d"]]--><!--ts%%r %[1]s -->`, blockLiveToken, key, blockLiveFirst+i, version)
		for _, word := range row.words(version) {
			b.WriteString(row.item(key, i, word))
		}
		b.WriteString(`<!--/ts%r ` + blockLiveToken + `--><!--/ts% ` + blockLiveToken + `-->`)
		if row.options {
			b.WriteString(`</select>`)
		}
		b.WriteString(`</div>`)
	}
	return b.String()
}

// blockLivePage is the page of rows, version 0. The version's text stands after the
// blocks: it changes when they have rendered.
func blockLivePage(key string, rows []blockLiveRow) string {
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Live rows</title><script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + blockLiveToken + `" data-templstack-build="liverows1"></script></head><body>` +
		`<button id="again"` + countsOn(key, "click") + `>again</button>` +
		blockLiveContent(key, rows, 0) +
		`<p id="version"><!--ts$ ` + blockLiveToken + ` ` + key + `.1 [[0,"i","0"]]-->0<!--/ts$ ` + blockLiveToken + `--></p>` +
		`<script type="module" src="/e2e/liveState.js"></script></body></html>`
}

// openBlockLive opens the page of rows, whose script key is key.
func openBlockLive(t *testing.T, key string, rows []blockLiveRow) (c *cdp, stop func()) {
	table := []string{`[(v) => () => { v.set($.add(v.get(), 1n)); }, ["si"]]`, `[(v) => String(v.get()), ["si"]]`}
	for i, row := range rows {
		table = append(table, row.function(key, i))
	}
	gen.RegisterScript(key, `[`+strings.Join(table, ",")+`]`)
	mux := http.NewServeMux()
	serve := func(kind string, body func(*http.Request) string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", kind+"; charset=utf-8")
			w.Write([]byte(body(r)))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", serve("text/javascript", func(*http.Request) string { return recorder }))
	mux.Handle("/e2e/liveState.js", serve("text/javascript", func(*http.Request) string { return liveStateDriver }))
	mux.Handle("/e2e/answer", serve("text/html", func(r *http.Request) string {
		version, _ := strconv.Atoi(r.URL.Query().Get("v"))
		return blockLiveContent(key, rows, version)
	}))
	mux.Handle("/{$}", serve("text/html", func(*http.Request) string { return blockLivePage(key, rows) }))
	srv := loggedServer(t, mux)
	t.Cleanup(srv.Close)
	return openPage(t, srv.URL+"/")
}

// TestLiveStateOfABlocksRowsInTheBrowser is
// TestLiveStateAgainstANewDefaultInTheBrowser for radio buttons and options
// that are the rows of a block, which the browser renders again one by one
// (blockRows.js show).
func TestLiveStateOfABlocksRowsInTheBrowser(t *testing.T) {
	c, stop := openBlockLive(t, blockLiveKey, blockLiveRows)
	defer stop()
	var rows []liveRow
	for _, row := range blockLiveRows {
		rows = append(rows, row.liveRow)
	}
	c.checkLiveRows(rows)
}

// choiceRenders are the rows of TestLiveStateOfAChoiceThatRendersInTheBrowser:
// first is what the visitor does before the answers, steps after them, whose
// last one renders the block for the last time. key is the page's script key.
var choiceRenders = []struct {
	key   string
	first []liveStep
	blockLiveRow
}{
	{"e2e5a7e3", nil, blockLiveRow{counts: "c", liveRow: liveRow{id: "pick", renders: []string{"a! b c", "a b c!", "a! b c", "a b c!", "a! b c"},
		steps: []liveStep{radioStep("b"), radioStep("c")}, shows: []string{"c"}}}},
	// A click on the radio button that shows already fires no change.
	{"e2e5a7e4", nil, blockLiveRow{counts: "c", liveRow: liveRow{id: "pickShown", renders: []string{"a! b c", "a b c!", "a! b c", "a b c!", "a! b c"},
		steps: []liveStep{radioStep("c")}, shows: []string{"c"}}}},
	// Each choice of the select renders: A and B were chosen before the answer
	// drops the choice and marks A, then B.
	{"e2e5a7e5", []liveStep{arrowDown, arrowUp, arrowDown, arrowDown}, blockLiveRow{options: true, counts: "select", liveRow: liveRow{id: "choose",
		renders: []string{"a b dory", "a b dory", "a b dory", "a b dory", "a b dory", "a! b", "a b!", "a b! c"},
		steps:   []liveStep{arrowUp}, shows: []string{"a"}}}},
}

// TestLiveStateOfAChoiceThatRendersInTheBrowser: a choice whose own handler
// renders the block, before the choice's change event, stays whatever that
// render marks, also where the option or the radio button chosen is one the
// answers had shown though the browser calls it dirty.
func TestLiveStateOfAChoiceThatRendersInTheBrowser(t *testing.T) {
	for _, row := range choiceRenders {
		t.Run(row.id, func(t *testing.T) {
			c, stop := openBlockLive(t, row.key, []blockLiveRow{row.blockLiveRow})
			defer stop()
			for _, step := range row.first {
				c.do(row.id, step)
			}
			last := len(row.renders) - 1
			for version := len(row.first) + 1; version < last; version++ {
				c.evaluate(fmt.Sprintf(`e2eLive.renderAgain("%d")`, version))
			}
			for _, step := range row.steps {
				c.do(row.id, step)
			}
			if got, want := c.evaluate(`document.querySelector("#version").textContent`), fmt.Sprintf("%q", strconv.Itoa(last)); got != want {
				t.Errorf("the version is %s, want %s", got, want)
			}
			if got := c.liveRead(`e2eLive.now()`).Shown[row.id]; got != row.shows[0] {
				t.Errorf("shows %q, want %q", got, row.shows[0])
			}
			if errors := c.evaluate(`e2eLive.errors()`); errors != "[]" {
				t.Errorf("console errors: %s", errors)
			}
		})
	}
}

// arrowRenders have the answers show C though the browser calls it dirty, then
// mark A.
var arrowRenders = []string{"a! b c", "a b c!", "a! b c", "a b c!", "a! b c"}

// TestLiveStateOfAnArrowKeyPickInTheBrowser: a radio button the answers had
// shown is the visitor's once they left it and came back with the arrow keys,
// which fire click, input and change as a mouse does. Without the keys it gives
// way to the next mark.
func TestLiveStateOfAnArrowKeyPickInTheBrowser(t *testing.T) {
	c, stop := openBlockLive(t, "e2e5a7e6", []blockLiveRow{
		{liveRow: liveRow{id: "keys", renders: arrowRenders}},
		{liveRow: liveRow{id: "noKeys", renders: arrowRenders}},
	})
	defer stop()
	show := func(version int, want string) {
		t.Helper()
		if version > 0 {
			c.evaluate(fmt.Sprintf(`e2eLive.renderAgain("%d")`, version))
		}
		shown := c.liveRead(`e2eLive.now()`).Shown
		if got := shown["keys"] + " " + shown["noKeys"]; got != want {
			t.Errorf("render %d shows %q, want %q", version, got, want)
		}
	}
	show(1, "c c")
	show(2, "a a")
	show(3, "c c")
	c.evaluate(`globalThis.fired = [], ["click", "input", "change"].forEach((type) => document.querySelector("#keys").addEventListener(type, (event) => fired.push(event.target.value + " " + type), { capture: true })), 0`)
	c.do("keys", liveStep{do: "key", selector: `input[value="c"]`, value: "ArrowUp"})
	show(0, "b c")
	c.do("keys", liveStep{do: "key", selector: `input[value="b"]`, value: "ArrowDown"})
	show(0, "c c")
	if got, want := c.evaluate(`fired.join()`), `"b click,b input,b change,c click,c input,c change"`; got != want {
		t.Errorf("the arrow keys fired %s, want %s", got, want)
	}
	show(4, "c a")
	if errors := c.evaluate(`e2eLive.errors()`); errors != "[]" {
		t.Errorf("console errors: %s", errors)
	}
}

// TestRadioProbeInTheBrowser records what the morph relies on to tell the
// visitor's radio button from one that only follows its mark (morphChoice.js):
// the checked attribute, taken off and put back on a checked radio, unchecks
// and checks a clean one and leaves a dirty one, and the group ends as it was;
// and a checked radio without the attribute is always dirty.
func TestRadioProbeInTheBrowser(t *testing.T) {
	c, stop := openBlockLive(t, blockLiveKey, blockLiveRows)
	defer stop()
	got := c.evaluate(`(() => {
  const seen = {};
  const group = (name, marked, act) => {
    const root = document.createElement("div");
    root.innerHTML = ["a", "b"].map((v) => '<input type="radio" name="' + name + '" value="' + v + '"' + (v === marked ? ' checked=""' : "") + ">").join("");
    document.body.append(root);
    const [a, b] = root.children;
    act(a, b);
    const state = () => [a, b].map((radio) => (radio.checked ? "1" : "0") + (radio.hasAttribute("checked") ? "m" : "")).join(" ");
    const before = state();
    if (a.hasAttribute("checked")) a.removeAttribute("checked");
    const off = state();
    a.setAttribute("checked", "");
    seen[name] = [before, off, state()].join(", ");
    root.remove();
  };
  group("clean", "a", () => {});
  group("picked", "a", (a, b) => { b.click(); a.click(); });
  group("pickedInPlace", "a", (a) => a.click());
  group("markGone", "a", (a) => a.removeAttribute("checked"));
  group("uncheckedByOther", "a", (a, b) => b.setAttribute("checked", ""));
  return seen;
})()`)
	want := `{"clean":"1m 0, 0 0, 1m 0","markGone":"0 0, 0 0, 1m 0","picked":"1m 0, 1 0, 1m 0","pickedInPlace":"1m 0, 1 0, 1m 0","uncheckedByOther":"0m 1m, 0 1m, 0m 1m"}`
	var g, w map[string]string
	if json.Unmarshal([]byte(got), &g) != nil || json.Unmarshal([]byte(want), &w) != nil {
		t.Fatalf("got %s", got)
	}
	for name := range w {
		if g[name] != w[name] {
			t.Errorf("%s: %s, want %s", name, g[name], w[name])
		}
	}
}
