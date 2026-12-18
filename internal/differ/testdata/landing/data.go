// Package landing is a route tree whose pages /moved and /gone redirect,
// through a resource's cx.Redirect, to other pages of the tree: /moved to
// the static home page, /gone to /stamp, which shows the time of its
// render and so differs between any two renders.
package landing

import (
	"strconv"
	"time"

	"github.com/yspoof/templstack/ui"
)

// Clock is the time of the read, in nanoseconds.
var Clock = ui.NewResource0("landing.clock", func(cx *ui.Cx) (string, error) {
	return strconv.FormatInt(time.Now().UnixNano(), 10), nil
})

// Home redirects to /.
var Home = ui.NewResource0("landing.home", func(cx *ui.Cx) (string, error) {
	cx.Redirect("/")
	return "", nil
})

// ToStamp redirects to /stamp.
var ToStamp = ui.NewResource0("landing.toStamp", func(cx *ui.Cx) (string, error) {
	cx.Redirect("/stamp")
	return "", nil
})
