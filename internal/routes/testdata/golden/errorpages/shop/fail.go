package shop

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Fail() templ.Component { return templ.Panic("fail") }
