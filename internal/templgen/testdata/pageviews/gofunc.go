package pageviews

import "github.com/a-h/templ"

// GoPage is a page written in Go.
//
//templstack:page
func GoPage() templ.Component { return templ.Raw("<p>Go</p>") }
