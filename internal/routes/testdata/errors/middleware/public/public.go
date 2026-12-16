// Package public is below the root's middleware, which guards code.
package public

import "net/http"

//templstack:middleware publiccode
func Unguard(next http.Handler) http.Handler { return next }
