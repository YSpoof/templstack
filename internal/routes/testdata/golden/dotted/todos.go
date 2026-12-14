package dotted

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Todos() templ.Component { return templ.Text("todos") }
