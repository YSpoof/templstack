package api

import (
	"io"
	"net/http"
)

// Any answers every method.
//
//templstack:handler
func Any(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "api.Any "+r.Method) }
