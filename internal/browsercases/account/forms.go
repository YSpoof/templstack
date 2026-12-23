// Package account is two pages under a layout of their own that holds forms
// without an action of their own, as a sign-out button in a header is.
package account

import (
	"sync/atomic"

	"github.com/yspoof/templstack/ui"
)

// posted is the address signOut was last submitted at, "" once taken.
var posted atomic.Value

// TakePosted returns the path and query signOut was last submitted at since
// the last call, "" for none.
func TakePosted() string {
	address, _ := posted.Swap("").(string)
	return address
}

// signOut notes the address it was submitted at and returns to the page.
var signOut = ui.NewForm("account.signOut", func(cx *ui.Cx, in struct{ From string }) error {
	posted.Store(cx.Request().URL.RequestURI())
	return nil
})

// letter is a form of the layout nothing submits, shown as an instance.
var letter = ui.NewForm("account.letter", func(cx *ui.Cx, in struct{ Email string }) error { return nil })
