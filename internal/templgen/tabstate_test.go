package templgen

import (
	"strings"
	"testing"
)

// Broadcast and Leader are page signals as Memory is: a page's view declares
// them with b.stored, "b" with its initial value and "e" with false, at page
// level, in a component it calls and where the call is written; declared
// inside a block, or where the page evaluates them not exactly once, they
// stop the page: testdata/tabstate/tabstate.golden, whose line of reads
// starts from the leader signal's false.
func TestTabSignalViews(t *testing.T) {
	g := NewRun()
	generateIn(t, g, "testdata/tabstate")
	inlineGolden(t, g, "tabstate")
	const page = "github.com/yspoof/templstack/internal/templgen/testdata/tabstate.Leads"
	if reads := g.views[page].reads; !strings.Contains(reads, `const v_leads = ((v) => ({ get: () => v }))((false));`) {
		t.Errorf("the reads of Leads start from\n%s\nwant false", reads)
	}
}

// A constant key of Broadcast or name of Leader outside the storage key rule
// is an error at the key; one computed at render is the render's
// (testdata/tabkeys).
func TestTabSignalKeyRule(t *testing.T) {
	rule := func(at, key, of, part string) string {
		return "page.templ:" + at + `: the key "` + key + `" of ` + of +
			" is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack: " + part + "\n"
	}
	want := rule("12:25", "", "Broadcast", "it is empty") +
		rule("13:25", "a b", "Broadcast", `it holds " "`) +
		rule("14:25", "Templstack:x", "Broadcast", `it starts with "Templstack"`) +
		rule("15:22", "", "Leader", "it is empty") +
		rule("16:22", "x y", "Leader", `it holds " "`) +
		rule("17:22", strings.Repeat("a", 65), "Leader", "it is 65 bytes long")
	if got := errorLines(t, "testdata/tabkeys"); got != want {
		t.Errorf("errors:\n%s\nwant:\n%s", got, want)
	}
}
