// Package groups is the root.
//
//templstack:group
package groups

import "github.com/a-h/templ"

//templstack:layout root
func Layout() templ.Component { return nil }

//templstack:page sideways
func Home() templ.Component { return nil }

//templstack:group
func NotHere() {}
