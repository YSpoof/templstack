package linked

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Post takes a type of the root package.
//
//templstack:page
func Post(slug Slug) templ.Component { return templ.Text("Post " + string(slug)) }
