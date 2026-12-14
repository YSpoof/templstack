package item

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Broken() templ.Component { return templ.Panic("broken") }
