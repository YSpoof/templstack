// Package brokenerror has an error page that fails itself: the answers
// are the plain 404 and 500.
package brokenerror

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Boom() templ.Component { return templ.Panic("boom") }

//templstack:error
func Oops(status int) templ.Component { return templ.Panic("oops") }
