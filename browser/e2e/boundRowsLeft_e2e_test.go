//go:build e2e

package e2e_test

import (
	"html"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/gen"
)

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
