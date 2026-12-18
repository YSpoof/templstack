package modes

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Plain has no browser runtime, inside the layout.
//
//templstack:page csr=false
func Plain() templ.Component { return templ.Text("app.Plain") }
