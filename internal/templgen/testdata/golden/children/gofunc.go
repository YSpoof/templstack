package children

import "github.com/a-h/templ"

// goIcon is a component written in Go.
func goIcon() templ.Component { return templ.Raw("<i>go</i>") }

type person struct{ Name, Email string }

var people = []person{{"ann", "ann@example.com"}}
