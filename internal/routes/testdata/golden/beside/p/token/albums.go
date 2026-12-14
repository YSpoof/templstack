package token

import (
	"io"
	"net/http"
)

// Albums answers GET at /p/{token}/albums, which albums/index.go answers
// for HEAD: GET is more general than HEAD, so http.ServeMux takes both.
//
//templstack:handler GET
func Albums(w http.ResponseWriter, r *http.Request, token string) {
	_, _ = io.WriteString(w, "albums "+r.Method+" "+token)
}
