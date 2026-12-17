// Package b is kept on the server above its package clause.
//
//templstack:server
package b

import "github.com/a-h/templ"

//templstack:page
//templstack:server please
func Page() templ.Component { return nil }

//templstack:server
