// Package formhints describes fields with ui.DescribedBy.
package formhints

import "github.com/yspoof/templstack/ui"

type Account struct {
	Name     string
	Password string
	Note     string
	Items    []struct{ Qty int }
}

var account = ui.NewForm("templgenTest.hints", func(cx *ui.Cx, in Account) error { return nil })
