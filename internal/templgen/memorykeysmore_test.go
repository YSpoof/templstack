package templgen

import (
	"strings"
	"testing"
)

// The generator checks the key of Memory by the storage key rule where the
// key is a constant, however it is written (a named constant, a constant
// expression), and leaves every other key to the render: the empty key, a
// named constant, a constant expression, a key of 65 bytes and "Templstack"
// in another case are errors; a key of 64 bytes, "lead:"+id and a variable
// are not (testdata/memorykeysmore).
func TestMemoryKeyRuleConstants(t *testing.T) {
	got := errorLines(t, "testdata/memorykeysmore")
	const rule = " of Memory is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack"
	want := strings.Join([]string{
		`page.templ:14:22: the key ""` + rule,
		`page.templ:15:22: the key "a b"` + rule,
		`page.templ:16:22: the key "x y"` + rule,
		`page.templ:17:22: the key "` + strings.Repeat("a", 65) + `"` + rule,
		`page.templ:18:22: the key "Templstack:x"` + rule,
	}, "\n") + "\n"
	if got != want {
		t.Errorf("errors:\n%s\nwant:\n%s", got, want)
	}
}
