package blocks_test

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
)

// markerCases adds the cases of field bindings, the leave guard and the
// triggers on.Leave, on.Flash and on.Failure (cases_markers.templ) to c.
func markerCases(c map[string][]templ.Component) {
	for i, s := range texts {
		p := view.Profile{Name: s, Age: ints[i%len(ints)], Score: floats[i%len(floats)], Admin: i%2 == 0, Bio: s + "\n" + s, Color: []string{"red", "blue", s}[i%3]}
		c["FieldBinds"] = append(c["FieldBinds"], view.FieldBinds(p))
		lines := []view.Line{{Key: i, Note: s, Qty: ints[i%len(ints)], Done: i%2 == 1}, {Key: -i - 1, Note: "b" + s}}
		c["FieldBindRows"] = append(c["FieldBindRows"], view.FieldBindRows(lines, []view.Tag{{Key: "k" + s, Label: s}, {Key: "z", Label: "<b>"}}))
		c["Guards"] = append(c["Guards"], view.Guards(s))
		c["Triggers"] = append(c["Triggers"], view.Triggers(s))
	}
	c["FieldBindRows"] = append(c["FieldBindRows"], view.FieldBindRows(nil, nil))
}
