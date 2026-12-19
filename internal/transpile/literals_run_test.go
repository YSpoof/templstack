package transpile_test

import (
	"testing"

	"github.com/yspoof/templstack/internal/transpile/testdata/run"
)

// literalPrograms are the programs of testdata/run/literals.go.
var literalPrograms = []program{
	{"Literals", run.Literals, ints(0, 1, -4)},
	{"LiteralArgs", run.LiteralArgs, ints(0, 2, -7, 1<<40)},
	{"LiteralDecl", run.LiteralDecl, ints(0, 3, 200)},
	{"LiteralOrder", run.LiteralOrder, ints(0, 1, 2, 5, -1)},
	{"LiteralCalls", run.LiteralCalls, ints(0, 2, 3, -1)},
}

// TestLiteralsRun runs the struct literal programs in Go and, translated,
// in Node: named and positional elements, zero values, nested literals,
// and the order of their elements' panics.
func TestLiteralsRun(t *testing.T) { runPrograms(t, literalPrograms) }
