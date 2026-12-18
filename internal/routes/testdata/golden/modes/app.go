// Package modes has pages with page modes: ssr=false and csr=false, beside
// the layout word, on a parameter route and on an optional one.
package modes

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:layout
func Layout() templ.Component { return templ.Layout("app.Layout") }

//templstack:page
func Home() templ.Component { return templ.Text("app.Home") }
