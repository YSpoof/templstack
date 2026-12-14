// Package pagelistonly is imported by handlertest for its initializer only:
// its Handler is never called.
package pagelistonly

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Home() templ.Component { return templ.Text("home") }
