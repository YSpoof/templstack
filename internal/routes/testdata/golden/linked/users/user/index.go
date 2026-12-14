// Package user is a directory parameter.
package user

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:param user string

// Profile does not take the directory's parameter; its link does.
//
//templstack:page
func Profile() templ.Component { return templ.Text("user.Profile") }
