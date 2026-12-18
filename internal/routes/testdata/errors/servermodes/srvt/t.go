package srvt

import "github.com/a-h/templ"

// T is csr=false in a //templstack:server package through another file.
//
//templstack:page csr=false
func T() templ.Component { return nil }
