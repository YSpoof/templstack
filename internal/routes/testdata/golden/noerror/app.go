// Package noerror has no error page.
package noerror

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Home() templ.Component { return templ.Text("noerror.Home") }
