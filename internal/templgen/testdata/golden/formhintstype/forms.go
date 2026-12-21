// Package formhintstype uses ui for DescribedBy and in a signature.
package formhintstype

import "github.com/yspoof/templstack/ui"

type Account struct{ Name string }

var account = ui.NewForm("templgenTest.hintsType", func(cx *ui.Cx, in Account) error { return nil })
