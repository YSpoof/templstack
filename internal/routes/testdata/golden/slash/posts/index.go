// Package posts has an index page and a page with a parameter.
package posts

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Index() templ.Component { return templ.Text("posts.Index") }
