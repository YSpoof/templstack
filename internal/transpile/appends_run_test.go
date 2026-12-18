package transpile_test

import (
	"testing"

	"github.com/yspoof/templstack/internal/transpile/testdata/run"
)

// appendPrograms are the programs of testdata/run/appends.go.
var appendPrograms = []program{
	{"Paginate", run.Paginate, [][]any{{1, 0}, {1, 1}, {3, 5}, {1, 10}, {4, 10}, {5, 10}, {8, 10}, {10, 10}, {-3, 7}, {100, 7}, {6, 6}}},
	{"Grow", run.Grow, ints(0, 1, 3)},
	{"ClosureCopies", run.ClosureCopies, ints(0, 7)},
	{"CopyThenGrow", run.CopyThenGrow, ints(0, 7)},
	{"Made", run.Made, ints(0, 2, 3, -1)},
	{"MadeCap", run.MadeCap, ints(2, 5, 1, -1)},
	{"Swap", run.Swap, ints(0, 3, -8)},
	{"MinMax", run.MinMax, ints(0, 1, 2, -1)},
	{"MinText", run.MinText, ints(0)},
	{"TemplateAppend", run.TemplateAppend, ints(0, 1, 4)},
}

// TestAppendsRun runs the programs that build slices with append and make
// in Go and, translated, in Node: the paginator of an application, copies
// taken before an append, make's panics, nil slices, min and max, and
// assignments of several values.
func TestAppendsRun(t *testing.T) { runPrograms(t, appendPrograms) }
