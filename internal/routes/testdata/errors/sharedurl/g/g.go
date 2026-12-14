// Package g is a group with its own error page.
//
//templstack:group
package g

import "github.com/a-h/templ"

//templstack:error
func Oops(status int) templ.Component { return nil }
