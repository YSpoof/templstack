// Package admin starts a fresh chain of layouts: none above its own.
package admin

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:layout bare
func Layout() templ.Component { return templ.Layout("admin.Layout") }

//templstack:page
func Index() templ.Component { return templ.Text("admin.Index") }
