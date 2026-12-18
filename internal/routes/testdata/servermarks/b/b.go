package b

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Page() templ.Component { return templ.Text("page") }
