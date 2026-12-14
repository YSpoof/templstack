// Package docs has no error page: the root's serves it.
package docs

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Index() templ.Component { return templ.Text("docs.Index") }
