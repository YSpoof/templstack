// Package token is a directory parameter, with a handler file beside the
// directory photos.
package token

import (
	"io"
	"net/http"
)

//templstack:param token string

// Photos takes uploads.
//
//templstack:handler POST
func Photos(w http.ResponseWriter, r *http.Request, token string) {
	_, _ = io.WriteString(w, "photos "+r.Method+" "+token)
}
