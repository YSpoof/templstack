// Package publiccode has middleware at the root that guards no code, and
// below it a guard with a publiccode middleware inside it: refused, as the
// guard keeps the code below it.
package publiccode

import "net/http"

//templstack:middleware publiccode
func resolveVisitor(next http.Handler) http.Handler { return next }
