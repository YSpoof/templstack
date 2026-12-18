package transpile_test

import (
	"testing"

	"github.com/yspoof/templstack/internal/transpile/testdata/run"
)

// variadicPrograms are the programs of testdata/run/variadics.go.
var variadicPrograms = []program{
	{"Variadic", run.Variadic, ints(0, 1, -5, 1<<62)},
	{"VariadicText", run.VariadicText, ints(0, 9, -1)},
	{"VariadicIndex", run.VariadicIndex, ints(0, 2, 3, -1)},
	{"VariadicNone", run.VariadicNone, ints(0, -1)},
	{"VariadicMethod", run.VariadicMethod, ints(0, 12)},
}

// TestVariadicsRun runs the programs that call variadic functions and
// methods in Go and, translated, in Node: no, one and many arguments, a
// slice with ..., nil, passing the values on, and indexes out of range.
func TestVariadicsRun(t *testing.T) { runPrograms(t, variadicPrograms) }
