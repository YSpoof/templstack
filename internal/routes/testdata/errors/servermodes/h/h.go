package h

import "github.com/a-h/templ"

// H is csr=false and kept on the server by its own directive.
//
//templstack:server
//templstack:page csr=false
func H() templ.Component { return nil }
