package a

import "github.com/a-h/templ"

type slug string

//templstack:page
func Page(s slug) templ.Component { return nil }
