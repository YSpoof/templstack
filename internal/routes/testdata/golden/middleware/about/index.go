// Package about has no middleware of its own. Its unknown paths would match
// /{team} too, so the handler tests for them before.
package about

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Index() templ.Component { return templ.Text("about.Index") }
