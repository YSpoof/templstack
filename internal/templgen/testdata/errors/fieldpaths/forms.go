// Package fieldpaths reads field paths that cannot be captured.
package fieldpaths

import "github.com/yspoof/templstack/ui"

type Signup struct{ Email string }

var signup = ui.NewForm("templgenTest.fieldpaths", func(cx *ui.Cx, in Signup) error { return nil })
