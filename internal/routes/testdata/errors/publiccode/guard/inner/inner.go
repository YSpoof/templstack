package inner

import "net/http"

//templstack:middleware publiccode
func Unguard(next http.Handler) http.Handler { return next }
