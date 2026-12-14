// Package photo is a directory parameter below the directory photos.
package photo

import (
	"io"
	"net/http"
)

//templstack:param photo string

// File serves one photo.
//
//templstack:handler GET
func File(w http.ResponseWriter, r *http.Request, token, photo string) {
	_, _ = io.WriteString(w, "file "+r.Method+" "+token+" "+photo)
}
