package format

import (
	"os"
	"testing"
	"unicode"

	"github.com/yspoof/templstack/format/internal/casetable"
)

// TestCaseTableCurrent fails when browser/caseTable.js is not the table of
// the running Go's unicode package, as after a toolchain update.
func TestCaseTableCurrent(t *testing.T) {
	data, err := os.ReadFile("../" + casetable.Path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != casetable.Source() {
		t.Fatalf("%s is not the case table of Go's unicode %s; regenerate it: scripts/capped.sh go generate ./format", casetable.Path, unicode.Version)
	}
}

// caseChanges lists every code point, surrogates excluded, that
// unicode.ToUpper or unicode.ToLower changes, as [code point, upper, lower];
// any other code point maps to itself both ways.
func caseChanges() [][3]rune {
	var changes [][3]rune
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if r >= 0xD800 && r <= 0xDFFF {
			continue
		}
		if up, low := unicode.ToUpper(r), unicode.ToLower(r); up != r || low != r {
			changes = append(changes, [3]rune{r, up, low})
		}
	}
	return changes
}
