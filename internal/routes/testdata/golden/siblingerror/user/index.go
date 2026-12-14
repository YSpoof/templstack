// Package user is a directory parameter with an error page.
package user

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:param name string

//templstack:page
func Profile(name string) templ.Component { return templ.Text("user.Profile " + name) }

//templstack:error
func Oops(status int) templ.Component { return templ.Text("user.Oops " + strconv.Itoa(status)) }
