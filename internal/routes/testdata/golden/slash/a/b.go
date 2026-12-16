// Package a has a page below the endpoint /a.
package a

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func B() templ.Component { return templ.Text("a.B") }
