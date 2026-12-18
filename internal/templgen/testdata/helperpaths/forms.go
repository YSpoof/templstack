// Package helperpaths calls generic field helpers with paths the form's
// input has, and with paths the generator cannot follow.
package helperpaths

import (
	"strings"

	"github.com/yspoof/templstack/ui"
)

// SignUp is the input of signUp, with a row field.
type SignUp struct {
	Email string
	Items []struct{ Title string }
}

// Opts names the field a helper shows and its label.
type Opts struct{ Name, Label string }

var signUp = ui.NewForm("helperpaths.signUp", func(cx *ui.Cx, in SignUp) error { return nil })

// computed returns a path the generator cannot follow.
func computed() string { return strings.ToUpper("e")[:0] + "Email" }
