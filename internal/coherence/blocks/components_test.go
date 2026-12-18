package blocks_test

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
)

// componentCases adds the cases of children, component values, refs,
// derived values, spreads and generic components (cases_children.templ and
// the files beside it) to c.
func componentCases(c map[string][]templ.Component) {
	for _, s := range texts {
		c["Children"] = append(c["Children"], view.Children(s))
		c["ChildrenInRows"] = append(c["ChildrenInRows"], view.ChildrenInRows([]string{s, "b" + s}))
		c["ChildrenForwarded"] = append(c["ChildrenForwarded"], view.ChildrenForwarded(s))
		c["ChildrenState"] = append(c["ChildrenState"], view.ChildrenState(s))
		c["ComponentValues"] = append(c["ComponentValues"], view.ComponentValues(s))
		c["Refs"] = append(c["Refs"], view.Refs(s))
		c["RefRows"] = append(c["RefRows"], view.RefRows([]string{s, "b" + s, "c"}))
		c["RefInComponent"] = append(c["RefInComponent"], view.RefInComponent(s))
		c["DerivedValues"] = append(c["DerivedValues"], view.DerivedValues(s))
	}
	for i, s := range texts {
		for j, f := range floats {
			if (i+j)%3 == 0 {
				c["Spreads"] = append(c["Spreads"], view.Spreads(s, ints[(i+j)%len(ints)], f, (i+j)%2 == 0))
			}
		}
	}
	for _, s := range texts {
		c["Generics"] = append(c["Generics"], view.Generics(s))
	}
	for _, l := range []view.Level{-1, 0, 1} {
		c["Stringers"] = append(c["Stringers"], view.Stringers(l))
	}
	for _, n := range []int{0, 1, 2, 3} {
		c["ChildrenTwice"] = append(c["ChildrenTwice"], view.ChildrenTwice(n))
	}
}
