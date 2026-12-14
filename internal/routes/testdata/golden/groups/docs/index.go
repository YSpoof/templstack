// Package docs has the URL /docs, as marketing/docs has through its group:
// the same error pages serve both, so the pair is accepted.
package docs

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Index() templ.Component { return templ.Text("docs.Index") }
