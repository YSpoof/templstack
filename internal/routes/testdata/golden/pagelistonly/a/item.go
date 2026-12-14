// Package a has a page with a parameter.
package a

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Item(id string) templ.Component { return templ.Text("item " + id) }
