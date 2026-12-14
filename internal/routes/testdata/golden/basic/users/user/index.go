// Package user is a directory parameter.
package user

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:param name string

// Layout takes the parameter of its own directory.
//
//templstack:layout
func Layout(name string) templ.Component { return templ.Layout("user.Layout" + "(" + name + ")") }

// Profile is the page of the directory.
//
//templstack:page
func Profile() templ.Component { return templ.Text("user.Profile") }
