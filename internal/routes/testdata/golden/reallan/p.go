package reallan

import "github.com/a-h/templ"

// P is the page of the tree, at /p/{token}.
//
//templstack:page
func P(token string) templ.Component { return templ.Raw("lan " + templ.EscapeString(token)) }
