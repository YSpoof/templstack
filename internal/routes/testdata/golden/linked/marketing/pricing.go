// Package marketing is a group.
//
//templstack:group
package marketing

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Pricing() templ.Component { return templ.Text("marketing.Pricing") }
