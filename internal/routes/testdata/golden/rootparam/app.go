// Package rootparam has a page whose URL starts with a parameter and has a
// second segment: its pattern GET /{team}/members must register beside the
// browser files.
package rootparam

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Home() templ.Component { return templ.Text("rootparam.Home") }
