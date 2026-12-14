// Package strict has a page that fails with 403 and an error page that
// fails with 500 itself: the root's error page renders, with 403.
package strict

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

//templstack:page
func Denied() templ.Component { return ui.Fail(403) }

//templstack:error
func Oops(status int) templ.Component { return ui.Fail(500) }
