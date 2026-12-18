// Package nojsvalues has csr=false pages that render components and
// attributes reaching them without a call, each in its own file, and one
// page whose components and attributes the check can read.
package nojsvalues

import "github.com/a-h/templ"

// Box holds a component in a field.
type Box struct{ Body templ.Component }

var banner = Banner()

var box = Box{Body: Banner()}

var extra = templ.Attributes{"data-x": "1"}
