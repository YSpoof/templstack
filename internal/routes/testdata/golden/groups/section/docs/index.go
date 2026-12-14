// Package docs renders under the root layout only, then its own.
package docs

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:layout root
func Layout() templ.Component { return templ.Layout("docs.Layout") }

//templstack:page
func Index() templ.Component { return templ.Text("docs.Index") }
