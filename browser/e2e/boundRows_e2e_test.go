//go:build e2e

package e2e_test

import (
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed boundRowsE2e.js
var boundRowsDriver string

// boundRowsKey is the script key of this test's expression table: 0 counts
// the version up, 1 is its text, 2 the text of a string, and from
// boundRowsFirst on stands the block of each select. boundRowsLeft is the key
// of the table of TestBoundRowsLeftOptionGivesWayInTheBrowser.
const (
	boundRowsKey   = "e2e0b0e6"
	boundRowsLeft  = "e2e0b0e7"
	boundRowsFirst = 3
)

// boundRowsToken is the page's token.
const boundRowsToken = "BOUNDROWSBOUNDROWSBOUNDRW2"

// boundRowsCase is a signal and the options of the selects it writes, version
// by version, the last of each from there on: values are what the signal is
// set to, renders the options, separated by "|", as optionList reads them, and
// attributes the select's own. chosen is what the visitor chooses,
// VERSION:VALUE. oneWay and twoWay are what a select bound that way shows with
// each version, "-" for none, "" where the case is not for it; twoWayAround is
// what a two-way one shows inside the block, where that differs.
type boundRowsCase struct {
	id, attributes, values, renders, chosen string
	oneWay, twoWay, twoWayAround            string
}

var boundRowsCases = []boundRowsCase{
	// The signal takes a value no option holds: the server's option shows, the
	// first one, whatever showed before, the binding's or the visitor's choice.
	{id: "gone", values: "a b zz", renders: "a b", oneWay: "a b a", twoWay: "a b a"},
	{id: "goneAgain", values: "a b zz yy", renders: "a b", oneWay: "a b a a", twoWay: "a b a a"},
	{id: "goneChosen", values: "b a zz", renders: "a b", chosen: "1:b", oneWay: "b a a", twoWay: "b a a"},
	{id: "noneChosen", values: "a zz yy", renders: "a b", chosen: "1:b", oneWay: "a a a", twoWay: "a a a"},
	{id: "chosenGoneBack", values: "a zz b", renders: "a b", chosen: "0:b", oneWay: "a a b", twoWay: "a a b"},

	// The server's option is the marked one, else the first enabled one; a list
	// box without a mark shows none, as when the page loads.
	{id: "marked", values: "a c zz a", renders: "a b! c", oneWay: "a c b a", twoWay: "a c b a"},
	{id: "markedChosen", values: "a zz", renders: "a b! c", chosen: "0:c", oneWay: "a b", twoWay: "a b"},
	// In a two-way select an author's mark on the option of the value the select
	// was last rendered with counts as the framework's: here with the page, or by
	// the block around it, which rendered it again for zz. A block inside it
	// renders no framework's mark (markedHeld).
	{id: "markedWritten", values: "b a zz", renders: "a b! c", oneWay: "b a b", twoWay: "b a a", twoWayAround: "b a b"},
	{id: "markedHeld", values: "a b zz", renders: "a b! c", oneWay: "a b b", twoWay: "a b b"},
	{id: "disabledFirst", values: "b c zz", renders: "a# b c", oneWay: "b c b", twoWay: "b c b"},
	{id: "listbox", attributes: ` size="3"`, values: "a b zz a", renders: "a b c", oneWay: "a b - a", twoWay: "a b - a"},
	{id: "listboxChosen", attributes: ` size="3"`, values: "a zz", renders: "a b c", chosen: "0:b", oneWay: "a -", twoWay: "a -"},
	{id: "listboxMarked", attributes: ` size="3"`, values: "a c zz", renders: "a b! c", oneWay: "a c b", twoWay: "a c b"},

	// The same update changes the options.
	{id: "goneAdded", values: "a b zz", renders: "a b|a b|q a b", oneWay: "a b q", twoWay: "a b q"},
	{id: "goneRemoved", values: "a b zz", renders: "a b|a b|a c", oneWay: "a b a", twoWay: "a b a"},
	{id: "goneMarked", values: "a c zz", renders: "a b c|a b c|a b! c", oneWay: "a c b", twoWay: "a c b"},

	// The author's mark moves while the signal keeps its value: the option that
	// showed for its mark is no choice of the visitor's, though written before.
	{id: "markMoves", values: "a b zz", renders: "a b! c|a b! c|a b! c|a b c!", oneWay: "a b b c"},
	{id: "markMovesOther", values: "a c zz", renders: "a b! c|a b! c|a b! c|a! b c", oneWay: "a c b a", twoWay: "a c b a"},

	// The value's option arrives, with the value or after it, or the signal
	// takes back a value an option holds.
	{id: "arrives", values: "a b zz", renders: "a b|a b|a b|a b zz", oneWay: "a b a zz", twoWay: "a b a zz"},
	{id: "arrivesWritten", values: "b a zz", renders: "a b|a b|a b|a b zz", oneWay: "b a a zz", twoWay: "b a a zz"},
	{id: "arrivesAtOnce", values: "a b zz", renders: "a b|a b|a b zz", oneWay: "a b zz", twoWay: "a b zz"},
	{id: "goneBack", values: "a b zz b", renders: "a b", oneWay: "a b a b", twoWay: "a b a b"},

	// The signal keeps its value: the server's option follows the options, also
	// where none held the value from the start; a choice stays, and so does the
	// signal's option.
	{id: "goneThenAdded", values: "a b zz", renders: "a b|a b|a b|q a b", oneWay: "a b a q", twoWay: "a b a q"},
	{id: "goneThenChosen", values: "a b zz", renders: "a b|a b|a b|q a b", chosen: "2:b", oneWay: "a b a b", twoWay: "a b a b"},
	{id: "stays", values: "b", renders: "a b|q a b|b a", oneWay: "b b b", twoWay: "b b b"},
	{id: "startNone", values: "zz", renders: "a b|a b|q a b", oneWay: "a a q", twoWay: "a a q"},
	{id: "startMarked", values: "zz", renders: "a b|a b!", oneWay: "a b", twoWay: "a b"},
	{id: "startChosen", values: "zz", renders: "a b|q a b", chosen: "0:b", oneWay: "a b b", twoWay: "a b b"},
	{id: "startSame", values: "zz", renders: "a b", oneWay: "a a a", twoWay: "a a a"},
}

// at returns the member of list for version, the last one from there on.
func (boundRowsCase) at(list []string, version int) string {
	return list[min(version, len(list)-1)]
}

// boundRowsSelect is one select of the page, the i-th: of case c, bound two-way
// or by a value attribute, with its options the rows of a loop or the block's
// own markup, and with the block around the select or inside it.
type boundRowsSelect struct {
	boundRowsCase
	i                    int
	twoWay, rows, around bool
}

func boundRowsSelects() []boundRowsSelect {
	var out []boundRowsSelect
	for _, c := range boundRowsCases {
		for form := range 8 {
			s := boundRowsSelect{boundRowsCase: c, i: len(out), twoWay: form&4 != 0, around: form&2 == 0, rows: form&1 != 0}
			if s.want() != "" {
				out = append(out, s)
			}
		}
	}
	return out
}

func (s boundRowsSelect) want() string {
	switch {
	case s.twoWay && s.around && s.twoWayAround != "":
		return s.twoWayAround
	case s.twoWay:
		return s.boundRowsCase.twoWay
	}
	return s.oneWay
}

// held is what the select's signal holds with each version, before the
// visitor's choice: what the handler set, or since then the visitor chose in a
// select bound two-way.
func (s boundRowsSelect) held() []string {
	var out []string
	values := strings.Fields(s.values)
	held := ""
	for version := range strings.Fields(s.want()) {
		if version < len(values) {
			held = values[version]
		}
		out = append(out, held)
		if at, value, ok := strings.Cut(s.chosen, ":"); ok && s.twoWay && at == strconv.Itoa(version) {
			held = value
		}
	}
	return out
}

func (s boundRowsSelect) name() string {
	name := s.id
	for _, part := range []struct {
		on      bool
		yes, no string
	}{{s.twoWay, "TwoWay", "OneWay"}, {s.around, "Around", "Inside"}, {s.rows, "Rows", "Plain"}} {
		if part.on {
			name += part.yes
		} else {
			name += part.no
		}
	}
	return name
}

// entry is the entry of the select's signal, as the page declares it.
func (s boundRowsSelect) entry() string {
	return fmt.Sprintf(`[%d,"t",%q]`, s.i+1, s.at(strings.Fields(s.values), 0))
}

// open writes the select's start tag as the server does.
func (s boundRowsSelect) open() string {
	if s.twoWay {
		return `<select id="` + s.name() + `"` + s.attributes + ` data-ts-model="` + html.EscapeString(boundRowsToken+` [`+s.entry()+`]`) + `">`
	}
	return `<select id="` + s.name() + `"` + s.attributes + ` value="` + s.at(strings.Fields(s.values), 0) + `" data-ts-` + boundRowsKey + `.2="` + html.EscapeString(boundRowsToken+` b value [`+s.entry()+`]`) + `">`
}

// content writes the select and its block as the server does. In a two-way
// select the block around marks the signal's option.
func (s boundRowsSelect) content() string {
	options := optionCase{}.optionList(strings.Split(s.renders, "|")[0])
	if value := s.at(strings.Fields(s.values), 0); s.twoWay && s.around {
		options = strings.Replace(options, `value="`+value+`"`, `value="`+value+`" selected`, 1)
	}
	if s.rows {
		options = `<!--ts%r ` + boundRowsToken + ` -->` + options + `<!--/ts%r ` + boundRowsToken + `-->`
	}
	start := fmt.Sprintf(`<!--ts%% %s %s.%d [[0,"i","0"],%s]-->`, boundRowsToken, boundRowsKey, boundRowsFirst+s.i, s.entry())
	end := `<!--/ts% ` + boundRowsToken + `-->`
	if s.around {
		return start + s.open() + options + `</select>` + end
	}
	return s.open() + start + options + end + `</select>`
}

// function is the select's block in the browser, in the generator's form.
func (s boundRowsSelect) function() string {
	var open, shut string
	if s.around {
		bound := `b.attr("value", false, "` + boundRowsKey + `.2", [s])`
		if s.twoWay {
			bound = `b.bind("content", s, null, "")`
		}
		open, shut = `o += '<select id="`+s.name()+`"`+s.attributes+`' + `+bound+` + ">"; b.openSelect();`, `b.closeSelect(); o += "</select>";`
	}
	list, row, rowEnd, listEnd := "", "", "", ""
	if s.rows {
		list, row, rowEnd, listEnd = `o += b.list();`, `b.row(o.length, name);`, `b.rowEnd(o.length);`, `o += b.listEnd();`
	}
	value := "` value=\"${name}\"`"
	if s.twoWay {
		value = `b.option(name)`
	}
	return `[(n, s) => (b) => {
s.get();
const renders = ` + strconv.Quote(s.renders) + `.split("|");
let o = "";
` + open + list + `
for (const word of renders[Math.min(Number(n.get()), renders.length - 1)].split(" ")) {
const name = word.replace(/[!#]/, "");
const marks = (word.includes("#") ? " disabled" : "") + (word.includes("!") ? " selected" : "");
` + row + `
o += "<option" + ` + value + " + ` data-templstack-key=\"${name}\"${marks}>${name}</option>`;" + `
` + rowEnd + `
}
` + listEnd + shut + `
return o;
}, ["si", "st"]]`
}

// boundRowsUpdate is the handler that counts the version up and sets each
// signal that changes with it; captures are its signals, the version first.
func boundRowsUpdate(selects []boundRowsSelect) (function, captures string) {
	types, entries := []string{`"si"`}, []string{`[0,"i","0"]`}
	var values [][]string
	for _, s := range selects {
		types, entries, values = append(types, `"st"`), append(entries, s.entry()), append(values, strings.Fields(s.values))
	}
	data, err := json.Marshal(values)
	if err != nil {
		panic(err)
	}
	return `[(v, ...signals) => () => {
const next = Number(v.get()) + 1;
v.set(BigInt(next));
` + string(data) + `.forEach((values, i) => { if (next < values.length) signals[i].set(values[next]); });
}, [` + strings.Join(types, ",") + `]]`, `[` + strings.Join(entries, ",") + `]`
}

// boundRowsContent writes the selects, and returns the captures of the handler
// that counts the version up, how many versions there are and the choices.
func boundRowsContent(selects []boundRowsSelect) (string, string, int, map[string]map[string]string) {
	versions := 0
	choices := map[string]map[string]string{}
	var content strings.Builder
	for _, s := range selects {
		content.WriteString(`<div>` + s.content() + `<output id="signal-` + s.name() + `"><!--ts$ ` + boundRowsToken + ` ` + boundRowsKey + `.2 [` + s.entry() + `]-->` + s.at(strings.Fields(s.values), 0) + `<!--/ts$ ` + boundRowsToken + `--></output></div>`)
		versions = max(versions, len(strings.Fields(s.want())))
		if version, value, ok := strings.Cut(s.chosen, ":"); ok {
			if choices[version] == nil {
				choices[version] = map[string]string{}
			}
			choices[version][s.name()] = value
		}
	}
	_, captures := boundRowsUpdate(selects)
	return content.String(), captures, versions, choices
}

// boundRowsPage is the page of content for the driver, whose button runs
// function 0 of the table key with captures; choices are the values chosen
// once a version shows, by the version and the id of the select.
func boundRowsPage(key, content, captures string, versions int, choices map[string]map[string]string) string {
	data, err := json.Marshal(map[string]any{"versions": versions, "choices": choices})
	if err != nil {
		panic(err)
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Bound rows</title><script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + boundRowsToken + `" data-templstack-build="boundrows1"></script></head><body>` +
		`<button id="again" data-ts-` + key + `.0="` + html.EscapeString(boundRowsToken+` e click `+captures) + `">again</button>` +
		content +
		`<p id="version"><!--ts$ ` + boundRowsToken + ` ` + key + `.1 [[0,"i","0"]]-->0<!--/ts$ ` + boundRowsToken + `--></p>` +
		`<script type="application/json" id="choices">` + string(data) + `</script>` +
		`<script type="module" src="/e2e/boundRows.js"></script></body></html>`
}

// boundRowsSeen serves page and returns what a list the driver saw, shown or
// signals, holds for the id of a select in its first n versions.
func boundRowsSeen(t *testing.T, page string) func(list, id string, n int) []string {
	t.Helper()
	mux := http.NewServeMux()
	serve := func(kind, body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", kind+"; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", serve("text/javascript", recorder))
	mux.Handle("/e2e/boundRows.js", serve("text/javascript", boundRowsDriver))
	mux.HandleFunc("/{$}", serve("text/html", page))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	seen := reactiveDump(t, srv.URL+"/")
	if seen["failure"] != nil {
		t.Fatal(seen["failure"])
	}
	for key, want := range map[string]any{"ready": true, "consoleErrors": []any{}} {
		if fmt.Sprint(seen[key]) != fmt.Sprint(want) {
			t.Errorf("%s: saw %v, want %v", key, seen[key], want)
		}
	}
	return func(list, id string, n int) []string {
		versions, _ := seen[list].([]any)
		var got []string
		for _, version := range versions[:min(n, len(versions))] {
			values, _ := version.(map[string]any)
			got = append(got, fmt.Sprint(values[id]))
		}
		return got
	}
}

// TestBoundRowsShowTheSignalInTheBrowser proves in Chrome what a select a
// signal writes shows when the block that renders its options reads that
// signal: the same whether the options are the rows of a loop, rendered one
// by one (blockRows.js), or the block's own markup, and once the signal takes a
// value no option holds, the option the server's markup shows; the signal keeps
// that value.
func TestBoundRowsShowTheSignalInTheBrowser(t *testing.T) {
	selects := boundRowsSelects()
	update, _ := boundRowsUpdate(selects)
	table := []string{update, `[(v) => String(v.get()), ["si"]]`, `[(s) => s.get(), ["st"]]`}
	for _, s := range selects {
		table = append(table, s.function())
	}
	gen.RegisterScript(boundRowsKey, `[`+strings.Join(table, ",")+`]`)
	content, captures, versions, choices := boundRowsContent(selects)
	seen := boundRowsSeen(t, boundRowsPage(boundRowsKey, content, captures, versions, choices))
	for _, s := range selects {
		want := strings.Fields(s.want())
		if got := seen("shown", s.name(), len(want)); !slices.Equal(got, want) {
			t.Errorf("%s: signal %q, options %q, chosen %q: showed %v, want %v", s.name(), s.values, s.renders, s.chosen, got, want)
		}
		if got := seen("signals", s.name(), len(want)); !slices.Equal(got, s.held()) {
			t.Errorf("%s: signal %q, chosen %q: the signal held %v, want %v", s.name(), s.values, s.chosen, got, s.held())
		}
	}
}

// boundRowsLeftCases are selects bound one way to a signal that holds b, a and
// again b, so the binding has written both options, with what each shows
// version by version: with version 3 the block around the select renders
// again without the option b, and with version 4 a block inside the select,
// alone, brings it back.
var boundRowsLeftCases = []struct{ id, chosen, want string }{
	// The option the browser fell back to is no choice of the visitor's: the
	// signal's option shows as it arrives.
	{id: "left", want: "b a b a b"},
	{id: "leftChosen", chosen: "2:c", want: "b a b c c"},
	{id: "leftThenChosen", chosen: "3:a", want: "b a b a a"},
}

// TestBoundRowsLeftOptionGivesWayInTheBrowser proves in Chrome that the option
// a select bound one way was left on, when the block around it rendered it
// without the signal's option, gives way to that option once it is back,
// though the binding wrote it before, and that the visitor's choice stays.
func TestBoundRowsLeftOptionGivesWayInTheBrowser(t *testing.T) {
	const signals = `[0,"i","0"],[1,"t","b"],[2,"t","with"]`
	const options = `<option value="a" data-templstack-key="a">a</option><option value="b" data-templstack-key="b">b</option><option value="c" data-templstack-key="c">c</option>`
	const inner = `<!--ts% ` + boundRowsToken + ` ` + boundRowsLeft + `.3 [[0,"i","0"]]--><!--/ts% ` + boundRowsToken + `-->`
	table := []string{
		`[(v, s, o) => () => {
const next = Number(v.get()) + 1;
v.set(BigInt(next));
s.set(next === 1 ? "a" : "b");
o.set(next < 3 ? "with" : "without");
}, ["si","st","st"]]`,
		`[(v) => String(v.get()), ["si"]]`,
		`[(s) => s.get(), ["st"]]`,
		`[(v) => (b) => v.get() < 4n ? "" : '<option value="b" data-templstack-key="b">b</option>', ["si"]]`,
	}
	var content strings.Builder
	choices := map[string]map[string]string{}
	for i, c := range boundRowsLeftCases {
		if version, value, ok := strings.Cut(c.chosen, ":"); ok {
			choices[version] = map[string]string{c.id: value}
		}
		ref := boundRowsLeft + "." + strconv.Itoa(len(table)+i)
		content.WriteString(`<div><!--ts% ` + boundRowsToken + ` ` + ref + ` [` + signals + `]--><select id="` + c.id + `" value="b" data-ts-` + boundRowsLeft + `.2="` + html.EscapeString(boundRowsToken+` b value [[1,"t","b"]]`) + `">` + options + inner +
			`</select><!--/ts% ` + boundRowsToken + `--></div>`)
	}
	for _, c := range boundRowsLeftCases {
		table = append(table, `[(v, s, o) => (b) => {
const options = `+strconv.Quote(options)+`;
return '<select id="`+c.id+`"' + b.attr("value", false, "`+boundRowsLeft+`.2", [s]) + ">" + (o.get() === "with" ? options : options.replace('<option value="b" data-templstack-key="b">b</option>', "")) + `+strconv.Quote(inner)+` + "</select>";
}, ["si","st","st"]]`)
	}
	gen.RegisterScript(boundRowsLeft, `[`+strings.Join(table, ",")+`]`)
	seen := boundRowsSeen(t, boundRowsPage(boundRowsLeft, content.String(), `[`+signals+`]`, 5, choices))
	for _, c := range boundRowsLeftCases {
		if got, want := seen("shown", c.id, 5), strings.Fields(c.want); !slices.Equal(got, want) {
			t.Errorf("%s: chosen %q: showed %v, want %v", c.id, c.chosen, got, want)
		}
	}
}

// boundMarkCase is a select bound two-way whose options the server marked for
// the signal's first value, b: options is their markup without that mark, and
// want what the select shows, version by version, as the signal holds b, c,
// zz, which no option holds, and again b. The page has the same options in a
// select without a binding too: what it shows is what a page of the server
// shows for zz.
type boundMarkCase struct{ id, attributes, options, want string }

var boundMarkCases = []boundMarkCase{
	{id: "empty", options: `<option value="">none</option><option value="a">a</option><option value="b">b</option><option value="c">c</option>`, want: "b,c,,b"},
	{id: "first", options: `<option value="a">a</option><option value="b">b</option><option value="c">c</option>`, want: "b,c,a,b"},
	{id: "own", options: `<option value="b">b</option><option value="c">c</option>`, want: "b,c,b,b"},
	{id: "listbox", attributes: ` size="3"`, options: `<option value="a">a</option><option value="b">b</option><option value="c">c</option>`, want: "b,c,-,b"},
	{id: "text", options: `<option> a
 a </option><option>b</option><option>c</option>`, want: "b,c,a a,b"},
	// An option a component marks itself, which the generator cannot see.
	{id: "author", options: `<option value="a">a</option><option value="b">b</option><option value="c">c</option><option value="d" selected>d</option>`, want: "b,c,d,b"},

	// What is enabled, and what hidden is not.
	{id: "disabled", options: `<option value="a" disabled>a</option><option value="b">b</option><option value="c">c</option>`, want: "b,c,b,b"},
	{id: "disabledGroup", options: `<optgroup label="g" disabled><option value="a">a</option></optgroup><optgroup label="h"><option value="q">q</option></optgroup><option value="b">b</option><option value="c">c</option>`, want: "b,c,q,b"},
	{id: "hidden", options: `<option value="a" hidden>a</option><option value="b">b</option><option value="c">c</option>`, want: "b,c,a,b"},
	{id: "hiddenStyle", options: `<option value="a" style="display:none">a</option><option value="b">b</option><option value="c">c</option>`, want: "b,c,a,b"},
}

// marked returns the case's options with the framework's mark on b.
func (c boundMarkCase) marked() string {
	return strings.NewReplacer(`value="b"`, `value="b" selected`, `<option>b`, `<option selected>b`).Replace(c.options)
}

// boundMarkForms are the places of the block: none; around the select, one
// that reads another signal, which changes with c, so that the block marks
// c's option, and not with zz; and the same with the options the rows of a
// loop.
var boundMarkForms = []string{"Static", "Around", "Rows"}

// TestBoundRowsIgnoreTheMarkOfAnOldValueInTheBrowser proves in Chrome that the
// mark the framework wrote on the option of a value the signal had is not
// taken for the author's, once the signal takes a value no option holds: the
// select shows what the server's page shows for that.
func TestBoundRowsIgnoreTheMarkOfAnOldValueInTheBrowser(t *testing.T) {
	const key = "e2e0b0e8"
	const signals = `[0,"i","0"],[1,"t","b"],[2,"t","b"]`
	table := []string{
		`[(v, s, o) => () => {
const next = Number(v.get()) + 1;
v.set(BigInt(next));
s.set(["b", "c", "zz", "b"][next]);
if (next === 1) o.set("c");
}, ["si","st","st"]]`,
		`[(v) => String(v.get()), ["si"]]`,
		`[(s) => s.get(), ["st"]]`,
	}
	model := ` data-ts-model="` + html.EscapeString(boundRowsToken+` [[1,"t","b"]]`) + `"`
	var content strings.Builder
	for _, c := range boundMarkCases {
		content.WriteString(`<select id="` + c.id + `Fresh"` + c.attributes + `>` + c.options + `</select>`)
		for _, form := range boundMarkForms {
			id := c.id + form
			open := `<select id="` + id + `"` + c.attributes
			if form == "Static" {
				content.WriteString(open + model + `>` + c.marked() + `</select>`)
				continue
			}
			rows, list, listEnd := "false", "", ""
			if form == "Rows" {
				rows, list, listEnd = "true", `<!--ts%r `+boundRowsToken+` -->`, `<!--/ts%r `+boundRowsToken+`-->`
			}
			fmt.Fprintf(&content, `<div><!--ts%% %s %s.%d [[1,"t","b"],[2,"t","b"]]-->%s%s>%s%s%s</select><!--/ts%% %[1]s--></div>`, boundRowsToken, key, len(table), open, model, list, c.marked(), listEnd)
			table = append(table, boundMarkFunction(open, c.options, rows))
		}
	}
	gen.RegisterScript(key, `[`+strings.Join(table, ",")+`]`)
	seen := boundRowsSeen(t, boundRowsPage(key, content.String(), `[`+signals+`]`, 4, nil))
	for _, c := range boundMarkCases {
		want := strings.Split(c.want, ",")
		if got := seen("shown", c.id+"Fresh", 1); !slices.Equal(got, want[2:3]) {
			t.Errorf("%s: a page of the server shows %q, want %q", c.id, got, want[2])
		}
		for _, form := range boundMarkForms {
			if got := seen("shown", c.id+form, 4); !slices.Equal(got, want) {
				t.Errorf("%s%s: showed %q, want %q", c.id, form, got, want)
			}
		}
	}
}

// boundMarkFunction is the block around a select of boundMarkCase in the
// browser: it reads its second signal and marks the option of the first, whose
// value it does not follow. With rows each child of the select is a row.
func boundMarkFunction(open, options, rows string) string {
	return `[(s, other) => (b) => {
other.get();
let o = ` + strconv.Quote(open) + ` + b.bind("content", s, null, "") + ">";
b.openSelect();
const options = ` + strconv.Quote(options) + `.replace(/<option( value="(.*?)")?( .*?)?>([^<]*)/g, (all, attribute, value, more = "", text) => "<option" + (attribute === undefined ? b.optionText(text) : b.option(value)) + more + ">" + text);
b.closeSelect();
if (!` + rows + `) return o + options + "</select>";
o += b.list();
for (const [i, row] of options.match(/<optgroup.*?<\/optgroup>|<option[^]*?<\/option>/g).entries()) {
b.row(o.length, String(i));
o += row;
b.rowEnd(o.length);
}
return o + b.listEnd() + "</select>";
}, ["st","st"]]`
}

// boundSensitiveCases are selects of a sensitive field, bound two-way, by the
// value of their signal as the page loads and by their options, the signal's
// marked: chosen is what the visitor chooses before the submission, and shown
// what the select shows after a 422 in place, as a fresh page of the empty
// signal does. The signal is empty then.
var boundSensitiveCases = []struct{ id, value, options, chosen, shown string }{
	{id: "Marked", value: "b", options: `<option value="a">a</option><option value="b" selected>b</option><option value="c">c</option>`, shown: "a"},
	{id: "MarkedChosen", value: "b", options: `<option value="a">a</option><option value="b" selected>b</option><option value="c">c</option>`, chosen: "c", shown: "a"},
	{id: "Placeholder", value: "b", options: `<option value="a">a</option><option value="">none</option><option value="b" selected>b</option>`, shown: ""},
	{id: "Empty", options: `<option value="a">a</option><option value="b">b</option>`, shown: "a"},
	{id: "EmptyDisabled", options: `<option value="a" disabled>a</option><option value="b">b</option>`, shown: "b"},
	{id: "EmptyChosen", options: `<option value="a">a</option><option value="b">b</option>`, chosen: "b", shown: "a"},
}

// TestBoundRowsSensitiveSelectShowsItsDefaultInTheBrowser proves in Chrome
// that a bound select of a sensitive field, which the runtime empties after a
// 422 in place, shows neither the option it was rendered with nor none.
func TestBoundRowsSensitiveSelectShowsItsDefaultInTheBrowser(t *testing.T) {
	const key = "e2e0b0e9"
	gen.RegisterScript(key, `[[(s) => s.get(), ["st"]]]`)
	var names []string
	var fields strings.Builder
	want := map[string]string{}
	for i, c := range boundSensitiveCases {
		names = append(names, c.id)
		entry := fmt.Sprintf(`[%d,"t",%q]`, i+1, c.value)
		fields.WriteString(`<select id="` + c.id + `" name="` + c.id + `" data-ts-model="` + html.EscapeString(boundRowsToken+` [`+entry+`]`) + `">` + c.options + `</select><output><!--ts$ ` + boundRowsToken + ` ` + key + `.0 [` + entry + `]-->` + c.value + `<!--/ts$ ` + boundRowsToken + `--></output>`)
		want[c.id] = c.shown + "/"
	}
	marker, err := json.Marshal([]any{"e2eBound.save", 0, "", []string{}, names})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.HandleFunc("POST /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"errors":{"Other":"is wrong"}}`))
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Bound sensitive selects</title><script src="/e2e/recorder.js"></script>` +
			`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + boundRowsToken + `" data-templstack-build="boundrows2"></script></head><body>` +
			`<form novalidate="" method="post" action="/?_form=e2eBound.save" data-ts-form="` + boundRowsToken + ` ` + html.EscapeString(string(marker)) + `"><input id="typed" name="Pin" value="">` + fields.String() + `</form></body></html>`))
	})
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	srv := loggedServer(t, mux)
	defer srv.Close()
	c, stop := openPage(t, srv.URL+"/")
	defer stop()
	for _, s := range boundSensitiveCases {
		if s.chosen != "" {
			c.evaluate(`(() => {
				const select = document.querySelector("#` + s.id + `");
				select.selectedIndex = [...select.options].findIndex((option) => option.value === "` + s.chosen + `");
				for (const type of ["input", "change"]) select.dispatchEvent(new Event(type, { bubbles: true }));
			})()`)
		}
	}
	got := c.evaluate(`(async () => {
		const wait = (ms) => {
			const { promise, resolve } = Promise.withResolvers();
			setTimeout(resolve, ms);
			return promise;
		};
		const marked = document.querySelector("#Marked");
		document.querySelector("form").requestSubmit();
		for (let i = 0; i < 1000 && marked.nextSibling.textContent === "b"; i++) await wait(10);
		await wait(50);
		return JSON.stringify(Object.fromEntries([...document.querySelectorAll("form select")].map((select) => [select.id, (select.selectedOptions[0]?.value ?? "-") + "/" + select.nextSibling.textContent])));
	})()`)
	var text string
	shown := map[string]string{}
	if err := json.Unmarshal([]byte(got), &text); err != nil {
		t.Fatal(got, err)
	}
	if err := json.Unmarshal([]byte(text), &shown); err != nil {
		t.Fatal(text, err)
	}
	for id, value := range want {
		if shown[id] != value {
			t.Errorf("%s: after the submission shows/holds %q, want %q", id, shown[id], value)
		}
	}
}

// boundAnswerSelects writes the selects of the shard e2eBoundAnswer.lists as
// the server does, which has the signal of the two-way ones at b, whatever the
// browser holds: one of the page, and one whose value the browser stores.
func boundAnswerSelects(token string, count int) string {
	const key = "e2e0b0ea"
	model := func(entry string) string {
		return ` data-ts-model="` + html.EscapeString(token+` [`+entry+`]`) + `"`
	}
	const marked = `<option value="a">a</option><option value="b" selected>b</option><option value="c">c</option></select>`
	return `<select id="page"` + model(`[1,"t","b"]`) + `>` + marked +
		`<select id="stored"` + model(`[2,"t","b",["l","boundRows.stored"]]`) + `>` + marked +
		`<select id="chosen" value="zz" data-ts-` + key + `.2="` + html.EscapeString(token+` b value [[3,"t","zz"]]`) + `">` + marked +
		`<p id="count">` + strconv.Itoa(count) + `</p>`
}

// TestBoundRowsAnswerMarksAnOldValueInTheBrowser proves in Chrome that the
// mark a shard's answer puts on the option of a value the signal no longer has,
// or never had in the browser, is not shown for a value no option holds, and
// that the visitor's choice stays through such an answer.
func TestBoundRowsAnswerMarksAnOldValueInTheBrowser(t *testing.T) {
	const key = "e2e0b0ea"
	gen.RegisterScript(key, `[[(n) => () => { n.set($.add(n.get(), 1n)); }, ["si"]],[(s) => () => { s.set("zz"); }, ["st"]],[(s) => s.get(), ["st"]]]`)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	mux.HandleFunc("POST "+ui.AssetsPath+"shard/e2eBoundAnswer.lists", func(w http.ResponseWriter, r *http.Request) {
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
		w.Write([]byte(boundAnswerSelects(token, count)))
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(`<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Bound selects in an answer</title><script src="/e2e/recorder.js"></script>` +
			`<script>localStorage.setItem("boundRows.stored", '"zz"')</script>` +
			`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + boundRowsToken + `" data-templstack-build="boundrows3"></script></head><body>` +
			`<button id="again" data-ts-` + key + `.0="` + html.EscapeString(boundRowsToken+` e click [[0,"i","0"]]`) + `">again</button>` +
			`<button id="leave" data-ts-` + key + `.1="` + html.EscapeString(boundRowsToken+` e click [[1,"t","b"]]`) + `">leave</button>` +
			`<div><!--ts# ` + boundRowsToken + ` e2eBoundAnswer.lists 1 [[0,"i","0"]]-->` + boundAnswerSelects(boundRowsToken, 0) + `<!--/ts# ` + boundRowsToken + `--></div></body></html>`))
	})
	srv := loggedServer(t, mux)
	defer srv.Close()
	c, stop := openPage(t, srv.URL+"/")
	defer stop()
	const shown = `["page", "stored", "chosen"].map((id) => document.getElementById(id).selectedOptions[0]?.value ?? "-").join(" ")`
	for _, step := range []struct{ do, want string }{
		{do: ``, want: "b b b"},
		{do: `const select = document.getElementById("chosen");
			select.selectedIndex = 2;
			for (const type of ["input", "change"]) select.dispatchEvent(new Event(type, { bubbles: true }));
			document.getElementById("leave").click();
			await wait(20);`, want: "a b c"},
		{do: `await again("1");`, want: "a a c"},
		{do: `await again("2");`, want: "a a c"},
	} {
		got := c.evaluate(`(async () => {
			const wait = (ms) => {
				const { promise, resolve } = Promise.withResolvers();
				setTimeout(resolve, ms);
				return promise;
			};
			const again = async (count) => {
				document.getElementById("again").click();
				for (let i = 0; i < 1000 && document.getElementById("count").textContent !== count; i++) await wait(10);
				await wait(20);
			};
			` + step.do + `
			return ` + shown + `;
		})()`)
		if got != strconv.Quote(step.want) {
			t.Errorf("after %q: page, stored and chosen show %s, want %q", step.do, got, step.want)
		}
	}
}
