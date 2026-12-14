package noerror

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Boom() templ.Component { return templ.Panic("boom") }
