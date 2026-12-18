package transpile_test

import (
	"testing"

	"github.com/yspoof/templstack/internal/transpile/testdata/run"
)

// stringPrograms are the programs of testdata/run/strings.go.
var stringPrograms = []program{
	{"Runes", run.Runes, ints(0, 0x41, 0x7ff, 0x800, 0xffff, 0x10000, 0x10ffff, 0x110000, 0xd800, -5)},
	{"FromRune", run.FromRune, ints(0, 0x41, 0xd7ff, 0xdfff, 0xe000, 0x10ffff, 0x110000, -1, 1<<32+0x41, 1<<31)},
	{"RuneType", run.RuneType, ints(0, 1, 3, 1000, -9)},
}

// TestStringsRun runs the programs over strings' runes in Go and,
// translated, in Node: byte offsets, runes as int32 and string of an
// integer, at the edges of each UTF-8 width and of Unicode.
func TestStringsRun(t *testing.T) { runPrograms(t, stringPrograms) }
