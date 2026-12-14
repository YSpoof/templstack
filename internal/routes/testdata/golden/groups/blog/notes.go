//templstack:group

// Package blog is a group whose directive stands apart from the doc
// comment, as in the Go that templ generates from a template.
package blog

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Notes() templ.Component { return templ.Text("blog.Notes") }
