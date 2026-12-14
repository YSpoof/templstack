package middleware

import "net/http"

// The root's middleware may be unexported: the handler is in its package.
//
//templstack:middleware
func logRequests(next http.Handler) http.Handler { return next }
