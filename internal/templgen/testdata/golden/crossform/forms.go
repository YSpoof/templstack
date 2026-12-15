// Package crossform renders a form's field through a generic component of
// another package.
package crossform

import "github.com/yspoof/templstack/ui"

type Signup struct{ Email string }

var signup = ui.NewForm("templgenTest.crossform", func(cx *ui.Cx, in Signup) error { return nil })
