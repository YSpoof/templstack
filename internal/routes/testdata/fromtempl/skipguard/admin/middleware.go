// Package admin is the directory /admin, behind the middleware Guard, which
// guards the browser code of the packages at or below it: also of _kit,
// which the tree's walk leaves out.
package admin

import "net/http"

// Guard runs before what admin and the directories below it serve.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler { return next }
