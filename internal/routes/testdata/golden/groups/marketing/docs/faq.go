// Package docs, inside the group marketing, has the URL /docs.
package docs

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Faq() templ.Component { return templ.Text("docs.Faq") }
