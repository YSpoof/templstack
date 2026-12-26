//go:build e2e

package e2e_test

import (
	"fmt"
	"html"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/gen"
)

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
