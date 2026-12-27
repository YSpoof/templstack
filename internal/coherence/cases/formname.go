package cases

import "github.com/yspoof/templstack/ui"

type rowItem struct{ Price float64 }

type rowOrder struct{ Items []rowItem }

// rowsForm is a form with rows, whose Name the server checks.
var rowsForm = ui.NewForm("coherenceRows", func(*ui.Cx, rowOrder) error { return nil })

// FormNames writes the name of a row's field: ui.Form.Name in Go, the
// runtime's rowField it translates to in JavaScript (forms "Same name on
// both sides"). Their panics for an index outside 0 to 999 are compared in
// internal/transpile (TestFormNameRun): only the server's names the form.
var FormNames = map[string]any{
	"formNameRows": func() string {
		return rowsForm.Name("Items", 0, "Price") + "|" + rowsForm.Name("Items", 12, "Price") + "|" + rowsForm.Name("Items", 999, "Price")
	},
}
