package modes

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Print has no layout and no browser runtime; the mode word comes first.
//
//templstack:page csr=false bare
func Print() templ.Component { return templ.Text("app.Print") }
