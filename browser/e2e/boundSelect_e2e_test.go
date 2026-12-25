//go:build e2e

package e2e_test

import (
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed boundSelectE2e.js
var boundSelectDriver string

// boundSelectKey is the script key of this test's expression table: 0 counts
// the renders up, 1 to 3 are blocks of options that read the count, 4 is a
// text.
const boundSelectKey = "e2e0b5e1"

const boundSelectExpressions = `[` +
	`[(n) => () => { n.set($.add(n.get(), 1n)); }, ["si"]],` +
	`[(n) => (b) => n.get() > 0n ? '<option value="qwen">qwen</option>' : '', ["si"]],` + // 1: an option from the first count on
	`[(n) => (b) => { n.get(); return '<option value="a">a</option><option value="b">b</option>'; }, ["si"]],` + // 2: the same two options
	`[(n) => (b) => (n.get() > 0n ? '<option value="qwen" data-templstack-key="qwen">qwen</option>' : '') + '<option value="a" data-templstack-key="a">a</option><option value="b" data-templstack-key="b">b</option>', ["si"]],` + // 3: both, keyed
	`[(s) => s.get(), ["st"]]` + // 4: a text
	`]`

// boundToken is the page's token.
const boundToken = "BOUNDTOKENBOUNDTOKENBOUND2"

// boundValues are what the signals hold, by id: 0 is the count, and no option
// has the value of 3.
var boundValues = []string{1: "a", 2: "b", 3: "zz"}

// boundSignal is the entry of signal id.
func boundSignal(id int) string {
	return fmt.Sprintf(`[%d,"t",%q]`, id, boundValues[id])
}

// boundStored is the entry of a storage signal, whose key the page sets to a
// value no option has before the runtime starts.
const boundStored = `[4,"t","",["l","boundSelect.stored"]]`

// boundBlock writes block index of the table around options.
func boundBlock(index int, options string) string {
	return `<!--ts% ` + boundToken + ` ` + boundSelectKey + `.` + strconv.Itoa(index) + ` [[0,"i","0"]]-->` + options + `<!--/ts% ` + boundToken + `-->`
}

// boundOption writes the option name with more attributes.
func boundOption(name, attributes string) string {
	return `<option value="` + name + `"` + attributes + `>` + name + `</option>`
}

// boundModel is the marker of a two-way binding to signal id, with token.
func boundModel(token string, id int) string {
	return ` data-ts-model="` + html.EscapeString(token+` [`+boundSignal(id)+`]`) + `"`
}

// keyedOptions are the options of block 3 before the first count.
var keyedOptions = boundOption("a", ` data-templstack-key="a"`) + boundOption("b", ` data-templstack-key="b"`)

// boundCases are the selects of the page and what each shows after an option
// was added above the others. The server marks no option of a block; the
// binding wrote the select only where it showed another option.
var boundCases = []struct{ id, attributes, content, want string }{
	{"first", boundModel(boundToken, 1), boundBlock(1, "") + boundBlock(2, boundOption("a", "")+boundOption("b", "")), "a"},
	{"second", boundModel(boundToken, 2), boundBlock(1, "") + boundBlock(2, boundOption("a", "")+boundOption("b", "")), "b"},
	{"firstOneBlock", boundModel(boundToken, 1), boundBlock(3, keyedOptions), "a"},
	{"secondOneBlock", boundModel(boundToken, 2), boundBlock(3, keyedOptions), "b"},
	{"marked", boundModel(boundToken, 1), boundBlock(1, "") + boundOption("a", " selected") + boundOption("b", ""), "a"},
	{"valueAttribute", ` value="a" data-ts-` + boundSelectKey + `.4="` + html.EscapeString(boundToken+` b value [`+boundSignal(1)+`]`) + `"`, boundBlock(3, keyedOptions), "a"},
	// The signal's value has no option: the select, untouched, shows what a page
	// loaded now does.
	{"noOption", boundModel(boundToken, 3), boundBlock(3, keyedOptions), "qwen"},
	// So it does with a one-way binding, also to a storage signal, whose value
	// the server does not know: the first option, or the author's, which the
	// block no longer marks.
	{"oneWayNoOption", ` value="zz" data-ts-` + boundSelectKey + `.4="` + html.EscapeString(boundToken+` b value [`+boundSignal(3)+`]`) + `"`, boundBlock(3, keyedOptions), "qwen"},
	{"oneWayMarked", ` value="zz" data-ts-` + boundSelectKey + `.4="` + html.EscapeString(boundToken+` b value [`+boundSignal(3)+`]`) + `"`, boundBlock(3, markedOptions("b")), "qwen"},
	{"oneWayStored", ` value="" data-ts-` + boundSelectKey + `.4="` + html.EscapeString(boundToken+` b value [`+boundStored+`]`) + `"`, boundBlock(3, keyedOptions), "qwen"},
	{"oneWayStoredMarked", ` value="" data-ts-` + boundSelectKey + `.4="` + html.EscapeString(boundToken+` b value [`+boundStored+`]`) + `"`, boundBlock(3, markedOptions("b")), "qwen"},
	{"shardInside", boundModel(boundToken, 1), boundShard("inner", innerOptions(0)), "a"},
	// The page marks the signal's option in a shard inside the select, the
	// answer none, or another one.
	{"markGone", boundModel(boundToken, 2), boundShard("inner", markedOptions("b")), "b"},
	{"otherMarked", boundModel(boundToken, 2), boundShard("other", markedOptions("b")), "b"},
	// The signal's option arrives with the answer, unmarked or marked.
	{"arrives", boundModel(boundToken, 2), boundShard("inner", boundOption("a", ` data-templstack-key="a"`)), "b"},
	{"arrivesMarked", boundModel(boundToken, 1), boundShard("other", boundOption("b", ` data-templstack-key="b"`)), "a"},
	// No binding: the untouched select shows its first option.
	{"unbound", "", boundBlock(3, keyedOptions), "qwen"},
}

// boundShard writes the shard e2eBound.name, which renders again with the
// count.
func boundShard(name, content string) string {
	return `<!--ts# ` + boundToken + ` e2eBound.` + name + ` 1 [[0,"i","0"]]-->` + content + `<!--/ts# ` + boundToken + `-->`
}

// innerOptions are the options of a shard inside a bound select, which marks
// none.
func innerOptions(count int) string {
	if count > 0 {
		return boundOption("qwen", ` data-templstack-key="qwen"`) + keyedOptions
	}
	return keyedOptions
}

// markedOptions are the keyed options, the one named by marked selected.
func markedOptions(marked string) string {
	return strings.Replace(keyedOptions, `="`+marked+`">`, `="`+marked+`" selected>`, 1)
}

// outerSelects are bound selects in a shard, whose option the server marks:
// one of the signal that holds a, and one of b.
func outerSelects(token string, count int) string {
	var b strings.Builder
	for id, value := range []string{1: "a", 2: "b"} {
		if id == 0 {
			continue
		}
		b.WriteString(`<select id="shard` + strings.ToUpper(value) + `"` + boundModel(token, id) + `>`)
		for _, name := range []string{"qwen", "a", "b"} {
			switch {
			case name == "qwen" && count == 0:
			case name == value:
				b.WriteString(boundOption(name, ` data-templstack-key="`+name+`" selected`))
			default:
				b.WriteString(boundOption(name, ` data-templstack-key="`+name+`"`))
			}
		}
		b.WriteString(`</select>`)
	}
	return b.String() + `<p id="count">` + strconv.Itoa(count) + `</p>`
}

func boundSelectPage() string {
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Bound selects</title><script src="/e2e/recorder.js"></script>` +
		`<script>localStorage.setItem("boundSelect.stored", '"zz"')</script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + boundToken + `" data-templstack-build="bound1"></script></head><body>` +
		`<button id="again" data-ts-` + boundSelectKey + `.0="` + html.EscapeString(boundToken+` e click [[0,"i","0"]]`) + `">again</button>`)
	for _, c := range boundCases {
		b.WriteString(`<div><select id="` + c.id + `"` + c.attributes + `>` + c.content + `</select></div>`)
	}
	b.WriteString(`<div>` + boundShard("outer", outerSelects(boundToken, 0)) + `</div>`)
	for id := 1; id <= 3; id++ {
		b.WriteString(`<output class="signal"><!--ts$ ` + boundToken + ` ` + boundSelectKey + `.4 [` + boundSignal(id) + `]-->` + boundValues[id] + `<!--/ts$ ` + boundToken + `--></output>`)
	}
	b.WriteString(`<script type="module" src="/e2e/boundSelect.js"></script></body></html>`)
	return b.String()
}

// TestBoundSelectKeepsItsSignalInTheBrowser proves in Chrome that a select a
// signal writes shows the signal's option after a block or a shard inside
// it, or a shard around it, added an option above, also where the binding
// never had to write the select: its option was shown from the start.
func TestBoundSelectKeepsItsSignalInTheBrowser(t *testing.T) {
	gen.RegisterScript(boundSelectKey, boundSelectExpressions)
	mux := http.NewServeMux()
	serve := func(kind, body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", kind+"; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", serve("text/javascript", recorder))
	mux.Handle("/e2e/boundSelect.js", serve("text/javascript", boundSelectDriver))
	mux.HandleFunc("POST "+ui.AssetsPath+"shard/{name}", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Args [1][3]any `json:"args"`
		}
		if err := json.UnmarshalRead(r.Body, &body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		count, _ := strconv.Atoi(fmt.Sprint(body.Args[0][2]))
		token := fmt.Sprintf("ANSWER%020d", count)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Token", token)
		switch r.PathValue("name") {
		case "e2eBound.inner":
			w.Write([]byte(innerOptions(count)))
		case "e2eBound.other":
			w.Write([]byte(boundOption("qwen", ` data-templstack-key="qwen"`) + markedOptions("a")))
		default:
			w.Write([]byte(outerSelects(token, count)))
		}
	})
	mux.HandleFunc("/{$}", serve("text/html", boundSelectPage()))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	seen := reactiveDump(t, srv.URL+"/")
	want := map[string]any{"shardA": "a", "shardB": "b"}
	options := map[string]any{"shardA": "qwen a b", "shardB": "qwen a b"}
	for _, c := range boundCases {
		want[c.id], options[c.id] = c.want, "qwen a b"
	}
	// As the page starts, a one-way binding leaves what the page as served
	// shows.
	atStart := map[string]any{"oneWayNoOption": "a", "oneWayMarked": "b", "oneWayStored": "a", "oneWayStoredMarked": "b"}
	for key, value := range map[string]any{"ready": true, "served": atStart, "started": atStart, "stored": []any{"zz", "zz"}, "options": options, "shown": want, "signals": []any{"a", "b", "zz"}, "consoleErrors": []any{}} {
		if !reflect.DeepEqual(seen[key], value) {
			t.Errorf("%s: saw %v, want %v", key, seen[key], value)
		}
	}
	if seen["failure"] != nil {
		t.Error(seen["failure"])
	}
}
