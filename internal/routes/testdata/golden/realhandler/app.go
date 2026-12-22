// Package realhandler is generated with the default configuration: templ
// and the real github.com/yspoof/templstack/ui. Its handlers take path
// values: admin's behind admin's middleware, with admin's error page;
// open's behind none, where no error page serves.
package realhandler

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realerrorpage/kit"
)

//templstack:layout
func Layout() templ.Component { return kit.Layout("root") }

//templstack:page
func Home() templ.Component { return kit.Text("home") }
