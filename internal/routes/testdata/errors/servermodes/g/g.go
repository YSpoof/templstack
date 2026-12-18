package g

import "github.com/a-h/templ"

// G is ssr=false and kept on the server by its own directive.
//
//templstack:page ssr=false
//templstack:server
func G() templ.Component { return nil }
