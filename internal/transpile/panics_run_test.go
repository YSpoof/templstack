package transpile_test

import (
	"testing"

	"github.com/yspoof/templstack/internal/transpile/testdata/run"
)

// panicPrograms are the programs of testdata/run/panics.go.
var panicPrograms = []program{
	{"Panics", run.Panics, ints(1, 0, -3)},
	{"PanicFirst", run.PanicFirst, ints(2, 1, 0)},
	{"Segments", run.Segments, ints(0, 1, 2, 3, 4, 5, 6)},
	{"AnyOf", run.AnyOf, ints(0, 2)},
	{"Trimmed", run.Trimmed, ints(0, 1, 3)},
}

// TestPanicsRun runs the programs that panic with a string, and those of
// strings.ContainsAny and strings.TrimPrefix, in Go and, translated, in
// Node: the same value or the same panic message.
func TestPanicsRun(t *testing.T) { runPrograms(t, panicPrograms) }
