package x

import "github.com/a-h/templ"

// Y with a parameter claims /x/{id}, which the rest page of x.go also
// serves: neither is more specific.
//
//templstack:page
func Y(id string, tab *string) templ.Component { return nil }
