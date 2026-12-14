// Package formrows holds the row paths the generator refuses.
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

var order = ui.NewForm("templgenTest.badFormrows", func(cx *ui.Cx, in Order) error { return nil })
