package admin

import "net/http"

//templstack:middleware
func RequireAdmin(next http.Handler) http.Handler { return next }
