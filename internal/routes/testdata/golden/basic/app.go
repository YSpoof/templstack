// Package basic is a route tree with every kind of route.
package basic

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// Layout wraps every page.
//
//templstack:layout
func Layout() templ.Component { return templ.Layout("basic.Layout") }

// home is the page for /; a page in the root package may be unexported.
//
//templstack:page
func home() templ.Component { return templ.Text("basic.home") }

// Missing is the error page.
//
//templstack:error
func Missing(status int) templ.Component { return templ.Text("basic.Missing " + strconv.Itoa(status)) }
