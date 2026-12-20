package blocks_test

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
)

// boundSelectCases adds the cases of bound selects and textareas
// (cases_boundselect.templ) to c: a value an option holds, once or twice,
// one none holds, values with spaces a constant value keeps and a text
// does not, and the hostile texts.
func boundSelectCases(c map[string][]templ.Component) {
	for i, s := range append([]string{"a", "b", "sky blue", "z", "red", "", " ", " a ", "a  b", "a b", "?a=1&copy=2&b"}, texts...) {
		choices := lists[i%len(lists)]
		if i%2 == 0 {
			choices = append([]string{s}, choices...)
		}
		lines := []view.Line{{Key: i, Note: s}, {Key: -i - 1, Note: "b"}}
		c["BoundSelects"] = append(c["BoundSelects"], view.BoundSelects(s, choices, lines), view.BoundSelectBlocks(s, choices))
	}
}
