// Package docs holds a page more specific than the optional one.
package docs

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Intro() templ.Component { return templ.Text("docs.Intro") }
