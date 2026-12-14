package admin

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Print leaves the layouts out, never the middleware.
//
//templstack:page bare
func Print() templ.Component { return templ.Text("admin.Print") }
