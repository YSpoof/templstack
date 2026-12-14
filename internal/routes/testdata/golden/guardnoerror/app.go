// Package guardnoerror has middleware in a directory and no error page: an
// unknown path below admin still runs it before the plain 404.
package guardnoerror

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Home() templ.Component { return templ.Text("app.Home") }
