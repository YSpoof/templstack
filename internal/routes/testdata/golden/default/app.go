// Package app uses the default configuration: templ and github.com/yspoof/templstack/ui. It is
// compared as text only, since templ is not a dependency of this module.
package app

import "github.com/a-h/templ"

//templstack:page
func Home() templ.Component { return nil }
