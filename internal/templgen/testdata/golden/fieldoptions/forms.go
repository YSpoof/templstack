// Package fieldoptions passes a form and a signal to a field component
// inside an options struct, whose field paths are captured one by one.
package fieldoptions

import "github.com/yspoof/templstack/ui"

type Signup struct{ Email string }

var signup = ui.NewForm("templgenTest.fieldoptions", func(cx *ui.Cx, in Signup) error { return nil })
