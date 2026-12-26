//go:build e2e

package e2e_test

import (
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// boundRadiosKey is the script key of this test's expression table: 0 counts
// the version up and sets the signals of the cases, 1 is the version's text, 2
// whether a one-way radio button is checked, 3 the choice's handler, and from
// boundRadiosFirst on stands the block of each case.
const (
	boundRadiosKey   = "e2e5a7f1"
	boundRadiosFirst = 4
	boundRadiosToken = "BOUNDRADIOSTOKENBOUNDRADI2"
)

// boundRadiosStep is one version of a case: the texts beside the group and of
// the other row, the answer the row's data holds, what the page's code sets
// the case's signal to ("-" for nothing), and what the group shows then.
type boundRadiosStep struct{ text, other, answer, signal, want string }

// boundRadiosFlows are the versions of a case, the first the page's. In each
// the visitor clicks b after it.
var boundRadiosFlows = map[string][]boundRadiosStep{
	// The data shows the pick, the page removes the pick, and later the data
	// shows another answer.
	"landed": {{"x", "x", "a", "", "a"}, {"x", "x", "b", "-", "b"}, {"y", "x", "b", "", "b"}, {"y", "x", "a", "-", "a"}},
	// The page removes the pick as the data shows it.
	"data": {{"x", "x", "a", "", "a"}, {"x", "x", "b", "", "b"}, {"y", "x", "a", "-", "a"}, {"y", "x", "b", "-", "b"}},
	// The signal goes to a as the row changes, and as another one does.
	"changed": {{"x", "x", "", "a", "a"}, {"y", "x", "", "a", "a"}, {"z", "x", "", "b", "b"}},
	"kept":    {{"x", "x", "", "a", "a"}, {"x", "y", "", "a", "a"}, {"x", "z", "", "b", "b"}},
	// The signal goes to a first, and the rows change later.
	"later": {{"x", "x", "", "a", "a"}, {"x", "x", "", "a", "a"}, {"y", "y", "", "-", "a"}, {"z", "z", "", "b", "b"}},
	// The block renders with the pick, and then the page removes it: the signal
	// has none checked.
	"cleared": {{"x", "x", "", "a", "a"}, {"y", "x", "", "-", "b"}, {"z", "x", "", "", "none"}},
	// No signal writes the group: the answer marks a again.
	"unbound": {{"x", "x", "a", "", "a"}, {"y", "x", "", "", "b"}, {"z", "x", "a", "", "b"}},
}

// boundRadiosCase is a group of the radio buttons a and b in a block: bound
// "oneWay" (checked?=), "twoWay" (BindGroup), "partly" (a one way, b not), or
// "" for not. It stands in a "row" of a keyed for loop, beside another row;
// each radio button is a row of its own ("each"), of which the text changes
// that of a alone ("alone"); or it stands in the block's markup outside its
// rows: "around" the loop, or in the iterations of a "loop" of several elements
// each, which is no list of rows (internal/templgen/blockrows.go rowList).
type boundRadiosCase struct{ binding, place, flow string }

func (c boundRadiosCase) id() string { return c.binding + "-" + c.place + "-" + c.flow }

func boundRadiosCases() []boundRadiosCase {
	var cases []boundRadiosCase
	for _, place := range []string{"row", "each", "alone", "around", "loop"} {
		for _, flow := range []string{"landed", "data", "changed", "kept", "later", "cleared"} {
			cases = append(cases, boundRadiosCase{"oneWay", place, flow})
		}
		for _, flow := range []string{"changed", "kept", "later", "cleared"} {
			cases = append(cases, boundRadiosCase{"twoWay", place, flow})
		}
		cases = append(cases, boundRadiosCase{"partly", place, "landed"})
		cases = append(cases, boundRadiosCase{"", place, "unbound"})
	}
	return cases
}

// text is the case's text once its block rendered step.
func (c boundRadiosCase) text(step boundRadiosStep) string {
	if c.place == "each" || c.place == "loop" {
		return step.text + step.text + step.other
	}
	return step.text + step.other
}

// radio is the radio button of value in the page, whose signal is the i-th.
func (c boundRadiosCase) radio(i int, value string) string {
	first := boundRadiosFlows[c.flow][0]
	entry := fmt.Sprintf(`[%d,"t",%q]`, i+1, first.signal)
	attributes := ""
	if first.want == value {
		attributes = ` checked`
	}
	if c.binding == "oneWay" || (c.binding == "partly" && value == "a") {
		attributes += boundRadiosMarker(2, `b checked`, fmt.Sprintf(`[%s,%q,%q]`, entry, first.answer, value))
	}
	switch c.binding {
	case "twoWay":
		attributes += ` data-ts-model="` + html.EscapeString(fmt.Sprintf(`%s [%s,%q]`, boundRadiosToken, entry, value)) + `"`
	case "oneWay", "partly":
		attributes += boundRadiosMarker(3, `e change`, fmt.Sprintf(`[%s,%q]`, entry, value))
	}
	return `<input type="radio" name="` + c.id() + `" value="` + value + `"` + attributes + `>`
}

func boundRadiosMarker(ref int, target, captures string) string {
	return fmt.Sprintf(` data-ts-%s.%d="%s"`, boundRadiosKey, ref, html.EscapeString(boundRadiosToken+" "+target+" "+captures))
}

// content is the case in the page, whose block is the i-th, in the markers the
// server writes.
func (c boundRadiosCase) content(i int) string {
	first := boundRadiosFlows[c.flow][0]
	open, end := `<!--ts%r `+boundRadiosToken+` -->`, `<!--/ts%r `+boundRadiosToken+`-->`
	other := `<p data-templstack-key="other">` + first.other + `</p>`
	var body string
	switch c.place {
	case "row":
		body = open + `<p data-templstack-key="group">` + first.text + c.radio(i, "a") + c.radio(i, "b") + `</p>` + other + end
	case "each":
		body = open + `<label data-templstack-key="a">` + first.text + c.radio(i, "a") + `</label><label data-templstack-key="b">` + first.text + c.radio(i, "b") + `</label>` + other + end
	case "alone":
		body = open + `<label data-templstack-key="a">` + first.text + c.radio(i, "a") + `</label><label data-templstack-key="b">` + c.radio(i, "b") + `</label>` + other + end
	case "around":
		body = `<p>` + first.text + c.radio(i, "a") + c.radio(i, "b") + `</p>` + open + other + end
	case "loop":
		body = `<label>` + c.radio(i, "a") + `</label><span>` + first.text + `</span><label>` + c.radio(i, "b") + `</label><span>` + first.text + `</span><p>` + first.other + `</p>`
	}
	return fmt.Sprintf(`<div class="row" id="%s"><!--ts%% %s %s.%d [[0,"i","0"],[%d,"t",%q]]-->%s<!--/ts%% %[2]s--></div>`,
		c.id(), boundRadiosToken, boundRadiosKey, boundRadiosFirst+i, i+1, first.signal, body)
}

// function is the case's block in the browser, in the generator's form.
func (c boundRadiosCase) function() string {
	var steps [][]string
	for _, s := range boundRadiosFlows[c.flow] {
		steps = append(steps, []string{s.text, s.other, s.answer})
	}
	data, err := json.Marshal(steps)
	if err != nil {
		panic(err)
	}
	return `[(n, pick) => (b) => {
const steps = ` + string(data) + `;
const [text, other, answer] = steps[Math.min(Number(n.get()), steps.length - 1)];
const [binding, place] = ` + strconv.Quote(c.binding+" "+c.place) + `.split(" ");
const key = "` + boundRadiosKey + `";
const radio = (value) => {
let o = '<input type="radio" name="` + c.id() + `"';
if (binding === "twoWay") return o + b.bind("group", pick, value, "") + ">";
o += ' value="' + value + '"';
if (binding === "oneWay" || (binding === "partly" && value === "a")) o += b.attr("checked", false, key + ".2", [pick, answer, value]);
else o += b.attrValue("checked", false, answer === value);
if (binding !== "") o += b.on("e", "change", key + ".3", [pick, value]);
return o + ">";
};
let o = "";
if (place === "loop") {
for (const value of ["a", "b"]) o += "<label>" + radio(value) + "</label><span>" + text + "</span>";
return o + "<p>" + other + "</p>";
}
const row = (tag, name, markup) => { b.row(o.length, name); o += "<" + tag + ' data-templstack-key="' + name + '">' + markup() + "</" + tag + ">"; b.rowEnd(o.length); };
if (place === "around") o += "<p>" + text + radio("a") + radio("b") + "</p>";
o += b.list();
if (place === "row") row("p", "group", () => text + radio("a") + radio("b"));
if (place === "each") for (const value of ["a", "b"]) row("label", value, () => text + radio(value));
if (place === "alone") for (const value of ["a", "b"]) row("label", value, () => (value === "a" ? text : "") + radio(value));
row("p", "other", () => other);
return o + b.listEnd();
}, ["si", "st"]]`
}

// boundRadiosPage is the page of cases and the expression table of its script.
func boundRadiosPage(cases []boundRadiosCase) (page, table string) {
	signals := []string{`[0,"i","0"]`}
	var names, codes, content []string
	var set strings.Builder
	var blocks strings.Builder
	for i, c := range cases {
		var values []string
		for _, s := range boundRadiosFlows[c.flow] {
			values = append(values, s.signal)
		}
		data, err := json.Marshal(values)
		if err != nil {
			panic(err)
		}
		name := fmt.Sprintf("s%d", i)
		names = append(names, name)
		codes = append(codes, `"st"`)
		fmt.Fprintf(&set, "put(%s, %s);\n", name, data)
		signals = append(signals, fmt.Sprintf(`[%d,"t",%q]`, i+1, values[0]))
		content = append(content, c.content(i))
		blocks.WriteString("," + c.function())
	}
	table = `[[(v, ` + strings.Join(names, ", ") + `) => () => {
const next = Number(v.get()) + 1;
const put = (s, values) => { if ((values[next] ?? "-") !== "-") s.set(values[next]); };
v.set(BigInt(next));
` + set.String() + `}, ["si",` + strings.Join(codes, ",") + `]],
[(v) => String(v.get()), ["si"]],
[(pick, answer, value) => (pick.get() === "" ? answer : pick.get()) === value, ["st","t","t"]],
[(pick, value) => () => { pick.set(value); }, ["st","t"]]` + blocks.String() + `]`
	page = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Bound radio buttons</title><script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + boundRadiosToken + `" data-templstack-build="boundradios1"></script></head><body>` +
		`<button id="again"` + boundRadiosMarker(0, "e click", `[`+strings.Join(signals, ",")+`]`) + `>again</button>` +
		strings.Join(content, "") +
		`<p id="version"><!--ts$ ` + boundRadiosToken + ` ` + boundRadiosKey + `.1 [[0,"i","0"]]-->0<!--/ts$ ` + boundRadiosToken + `--></p>` +
		`<script type="module" src="/e2e/liveState.js"></script></body></html>`
	return page, table
}

// TestBoundRadiosOfABlockShowTheSignalInTheBrowser proves in Chrome that a
// group of radio buttons a signal writes, one way or two, shows the signal
// after its block rendered, not the radio button the visitor had clicked,
// wherever in the block it stands and whichever of its rows changed; a group
// no signal writes keeps the visitor's.
func TestBoundRadiosOfABlockShowTheSignalInTheBrowser(t *testing.T) {
	cases := boundRadiosCases()
	page, table := boundRadiosPage(cases)
	gen.RegisterScript(boundRadiosKey, table)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	mux.Handle("/e2e/liveState.js", jsScript(liveStateDriver))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(page))
	})
	srv := loggedServer(t, mux)
	defer srv.Close()
	c, stop := openPage(t, srv.URL+"/")
	defer stop()

	shows := make([][]string, len(cases))
	read := func(version int) {
		shown := c.liveRead(`e2eLive.now()`).Shown
		var texts map[string]string
		if err := json.Unmarshal([]byte(c.evaluate(`Object.fromEntries(Array.from(document.querySelectorAll(".row"), (row) => [row.id, row.textContent]))`)), &texts); err != nil {
			t.Fatal(err)
		}
		for i, bound := range cases {
			steps := boundRadiosFlows[bound.flow]
			if version >= len(steps) {
				continue
			}
			shows[i] = append(shows[i], shown[bound.id()])
			if got, want := texts[bound.id()], bound.text(steps[version]); got != want {
				t.Errorf("%s: version %d has the text %q, want %q", bound.id(), version, got, want)
			}
		}
	}
	read(0)
	for _, bound := range cases {
		c.do(bound.id(), radioStep("b"))
	}
	picked := c.liveRead(`e2eLive.now()`).Shown
	for version := 1; version < 4; version++ {
		c.evaluate(fmt.Sprintf(`e2eLive.renderAgain("%d")`, version))
		read(version)
	}
	for i, bound := range cases {
		var want []string
		for _, s := range boundRadiosFlows[bound.flow] {
			want = append(want, s.want)
		}
		if got := picked[bound.id()]; got != "b" {
			t.Errorf("%s: after the click shows %q, want b", bound.id(), got)
		}
		t.Logf("%-22s shows %q", bound.id(), shows[i])
		if !slices.Equal(shows[i], want) {
			t.Errorf("%s: shows %q, want %q", bound.id(), shows[i], want)
		}
	}
	if errors := c.evaluate(`e2eLive.errors()`); errors != "[]" {
		t.Errorf("console errors: %s", errors)
	}
}
