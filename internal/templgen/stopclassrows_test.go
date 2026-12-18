package templgen

import (
	"regexp"
	"testing"
)

// Rule "the more specific row wins": a stop text made of a row's format
// is classed as that row, so no earlier row's format, a prefix or a
// wildcard of it, takes the stop of a later, more specific one.
func TestStopClassRows(t *testing.T) {
	verb := regexp.MustCompile(`%[sdvT]`)
	for _, row := range stopClasses {
		text := verb.ReplaceAllString(row.format, "v")
		if got := classOf(text); got != row.class {
			t.Errorf("%q: classed %s, want %s", text, got, row.class)
		}
	}
}
