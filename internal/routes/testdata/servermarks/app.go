// Package servermarks has a page per kind of server mark, for
// routes.Output.Pages.
package servermarks

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Home carries no mark.
//
//templstack:page
func Home() templ.Component { return templ.Text("page") }
