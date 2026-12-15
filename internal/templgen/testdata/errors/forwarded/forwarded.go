package forwarded

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

type Signup struct{ Email string }

var signup = ui.NewForm("templgenTest.forwardedSignup", func(cx *ui.Cx, in Signup) error { return nil })

// wrap is a function that takes attributes but is no component.
func wrap(a templ.Attributer) templ.Attributer { return a }
