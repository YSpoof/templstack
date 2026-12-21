// Package formhintsalias imports ui under an alias for ui.DescribedBy alone.
package formhintsalias

import "github.com/yspoof/templstack/ui"

type Account struct{ Name string }

var account = ui.NewForm("templgenTest.hintsAlias", func(cx *ui.Cx, in Account) error { return nil })
