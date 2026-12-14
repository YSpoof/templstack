package groups

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Print writes its own document: no layout.
//
//templstack:page bare
func Print() templ.Component { return templ.Text("app.Print") }
