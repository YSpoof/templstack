// Package users is below the bare layout.
package users

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:layout
func Layout() templ.Component { return templ.Layout("users.Layout") }

//templstack:page
func Index() templ.Component { return templ.Text("users.Index") }
