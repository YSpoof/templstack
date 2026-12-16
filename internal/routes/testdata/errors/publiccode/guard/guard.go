package guard

import "net/http"

//templstack:middleware
func RequireUser(next http.Handler) http.Handler { return next }
