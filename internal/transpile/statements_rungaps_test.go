package transpile_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/transpile/testdata/run"
)

// program is one program of testdata/run with its argument rows.
type program struct {
	name string
	fn   any
	rows [][]any
}

// morePrograms lists programs of testdata/run, run as TestStatementsRun
// runs its own: application functions that wrap calls of package format,
// a range over an operand whose evaluation the result counts, and
// initializers that declare one variable beside a blank.
var morePrograms = []program{
	{"FormatWrapped", run.FormatWrapped, ints(0, 1, 7, 1234567, -42)},
	{"RangeOperandOnce", run.RangeOperandOnce, ints(0, 1, 5)},
	{"BlankInit", run.BlankInit, ints(0, 2, -3)},
}

// TestStatementsRunMore runs each program of morePrograms in Go and,
// translated as one {{ }} and statement by statement, in Node: both forms
// must give Go's result for every row.
func TestStatementsRunMore(t *testing.T) {
	runPrograms(t, morePrograms)
	// The operand is evaluated once: Go's own result, which Node matched.
	if got := run.RangeOperandOnce(5); got != 5*1000+0 {
		t.Errorf("RangeOperandOnce(5) = %d in Go", got)
	}
}

// runPrograms runs each program of list in Go and, translated, in Node:
// statement by statement and, a program without handlers, as one {{ }}.
// Both forms must give Go's result, value or panic, for every row. The
// third form of Handlers, bodyPost, must differ for some row
// (TestStatementsRun). It returns how many rows ran in that form.
func runPrograms(t *testing.T, list []program) (bodyPosts int) {
	t.Helper()
	pkg := load(t, runPackage)
	var cases []jsCase
	want := map[string]string{}
	for _, p := range list {
		fd := funcDecl(t, pkg, p.name)
		forms := map[string]string{"split": emitProgram(t, pkg, fd, true, false)}
		switch p.name {
		case "Handlers":
			forms["bodyPost"] = emitProgram(t, pkg, fd, true, true)
		case "RangeHandlers":
		default:
			forms["whole"] = emitProgram(t, pkg, fd, false, false)
		}
		for i, row := range p.rows {
			got := goOutcome(p.fn, row)
			args := make([]string, len(row))
			for j, a := range row {
				args[j] = jsLiteral(t, a)
			}
			for form, source := range forms {
				key := fmt.Sprintf("%s/%d/%s", p.name, i, form)
				cases = append(cases, jsCase{Key: key, Source: source, Args: "[" + strings.Join(args, ", ") + "]"})
				want[key] = got
			}
		}
	}
	results := runJS(t, cases)
	differ := 0
	for _, c := range cases {
		got, ok := results[c.Key]
		switch {
		case !ok:
			t.Errorf("%s: no result from Node", c.Key)
		case strings.HasSuffix(c.Key, "/bodyPost"):
			bodyPosts++
			if got != want[c.Key] {
				differ++
			}
		case got != want[c.Key]:
			t.Errorf("%s: Node %s, Go %s\n%s", c.Key, got, want[c.Key], c.Source)
		}
	}
	if bodyPosts > 0 && differ == 0 {
		t.Error("a post statement at the end of the body gave Go's result for every row of Handlers")
	}
	return bodyPosts
}
