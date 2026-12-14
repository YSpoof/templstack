// Package section has a layout that the layout of docs below leaves out.
package section

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:layout
func Layout() templ.Component { return templ.Layout("section.Layout") }

//templstack:page
func Index() templ.Component { return templ.Text("section.Index") }
