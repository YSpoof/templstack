// Package posts is a static segment where team has a parameter.
package posts

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Members() templ.Component { return templ.Text("posts.Members") }
