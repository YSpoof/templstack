package admin

import "net/http"

//templstack:middleware
func AlsoAdmin(next http.Handler) http.Handler { return next }
