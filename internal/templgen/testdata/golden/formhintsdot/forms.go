// Package formhintsdot dot-imports ui for DescribedBy alone.
package formhintsdot

import "github.com/yspoof/templstack/ui"

type Account struct{ Name string }

var account = ui.NewForm("templgenTest.hintsDot", func(cx *ui.Cx, in Account) error { return nil })
