// Package users has no middleware of its own: the chain of admin serves it.
package users

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Index() templ.Component { return templ.Text("users.Index") }
