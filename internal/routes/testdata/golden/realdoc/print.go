package realdoc

import "github.com/a-h/templ"

// Print renders on the server alone, with no browser runtime.
//
//templstack:page csr=false
func Print() templ.Component { return text("<p>print</p>") }
