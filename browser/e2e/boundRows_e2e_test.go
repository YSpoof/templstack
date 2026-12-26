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
