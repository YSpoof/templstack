// Package guarded is the directory /guarded, behind the middleware Guard,
// which guards the browser code of the packages at or below it.
package guarded

import "net/http"

// Guard runs before what guarded and the directories below it serve; it
// lets every request through.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler { return next }
