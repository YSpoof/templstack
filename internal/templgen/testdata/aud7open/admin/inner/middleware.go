// Package inner is the directory /admin/inner, behind the middleware of
// admin and its own, Guard.
package inner

import "net/http"

// Guard runs, after admin's, before what inner and the directories below
// it serve.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler { return next }
