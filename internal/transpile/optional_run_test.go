package transpile_test

import (
	"testing"

	"github.com/yspoof/templstack/internal/transpile/testdata/run"
)

// optionalRows are nil, an empty, a plain and a non-ASCII optional string.
var optionalRows = [][]any{{(*string)(nil)}, {new("")}, {new("en")}, {new("pt-BR é😀")}}

// TestOptionalRun runs the programs of testdata/run/optional.go in Go and,
// translated, in Node: the same result, or the same panic for nil.
func TestOptionalRun(t *testing.T) {
	runPrograms(t, []program{
		{"OptionalText", run.OptionalText, optionalRows},
		{"OptionalPresent", run.OptionalPresent, optionalRows},
		{"OptionalDeref", run.OptionalDeref, optionalRows},
		{"OptionalPass", run.OptionalPass, optionalRows},
		{"OptionalLocal", run.OptionalLocal, optionalRows},
		{"OptionalBack", run.OptionalBack, optionalRows},
	})
}
