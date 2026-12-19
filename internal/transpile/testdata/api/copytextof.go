package api

import (
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// CopyTextOfCases copy the text of an element with ui.CopyTextOf: a
// captured ref, an element found by its id, the answer in a condition, and
// an Effect function.
var CopyTextOfCases = map[string]any{
	"copyOfRef": func() { ui.CopyTextOf(field); flag.Set(true) },
	"copyOfID":  func() { ui.CopyTextOf(rx.ElementByID("invite")) },
	"copyOfIf": func() {
		if ui.CopyTextOf(field) {
			flag.Set(true)
		}
	},
	"copyOfEffect": func(v string) { ui.CopyTextOf(opener) },
}
