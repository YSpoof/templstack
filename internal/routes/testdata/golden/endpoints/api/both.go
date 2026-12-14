package api

import (
	"io"
	"net/http"
)

// Both lists GET and HEAD: GET answers HEAD already.
//
//templstack:handler GET HEAD
func Both(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "both "+r.Method) }
