package misc

import "github.com/a-h/templ"

//templstack:pgae
func Home() templ.Component { return nil }

//templstack:page
var notAFunction = 1

type T struct{}

//templstack:page
func (T) Method() templ.Component { return nil }

//templstack:param id int

//templstack:error
func Missing(status int) templ.Component { return nil }

//templstack:error
func AlsoMissing(status int) templ.Component { return nil }
