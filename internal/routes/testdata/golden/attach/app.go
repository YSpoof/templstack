//templstack:attach github.com/yspoof/templstack/internal/routes/testdata/attachlib/share

// Package attach attaches a feature package at its root, which has no
// middleware, and one behind the middleware of admin; its page uses a
// library of no tree that holds templates.
package attach

import (
	"github.com/yspoof/templstack/internal/routes/testdata/attachlib/lib"
	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:page
func Home() templ.Component { return templ.Text("app.Home " + lib.Name) }
