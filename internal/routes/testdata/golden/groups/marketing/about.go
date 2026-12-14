// Package marketing is a group: its pages are at the root's URL, inside its
// layout.
//
//templstack:group
package marketing

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:layout
func Layout() templ.Component { return templ.Layout("marketing.Layout") }

//templstack:page
func About() templ.Component { return templ.Text("marketing.About") }
