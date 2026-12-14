// Package formrows renders the rows of a form: their names with Name, the
// error of a row's field, and a shared field component in the row loop.
package formrows

import "github.com/yspoof/templstack/ui"

type Item struct {
	Key         int
	Description string
	Price       float64
}

type Order struct {
	Customer string
	Items    []Item
}

var order = ui.NewForm("templgenTest.formrows", func(cx *ui.Cx, in Order) error { return nil })
