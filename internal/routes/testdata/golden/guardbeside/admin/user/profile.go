// Package user is the parameter directory /admin/{user}.
package user

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:param user string

//templstack:page
func Profile(user string) templ.Component { return templ.Text("user.Profile " + user) }
