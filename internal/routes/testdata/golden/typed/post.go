package typed

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Post takes a type of the root package, for the file's segment.
//
//templstack:page
func Post(slug Slug) templ.Component { return templ.Text("app.Post " + string(slug)) }
