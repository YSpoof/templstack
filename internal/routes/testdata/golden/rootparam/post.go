package rootparam

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Post is a page for any one-segment path; a value of _templstack must not reach
// it, as that path belongs to the browser files.
//
//templstack:page
func Post(slug string) templ.Component { return templ.Text("rootparam.Post " + slug) }
