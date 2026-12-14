package docs

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Guide() templ.Component { return templ.Panic("guide") }
