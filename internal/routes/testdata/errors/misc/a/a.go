package a

import "github.com/a-h/templ"

//templstack:param id int

//templstack:layout
func Layout(other string) templ.Component { return nil }

//templstack:error
func missing(status int) templ.Component { return nil }
