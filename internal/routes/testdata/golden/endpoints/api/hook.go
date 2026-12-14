package api

import (
	"io"
	"net/http"
)

// Hook is called by other sites: it is open.
//
//templstack:handler POST open
func Hook(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "hook "+r.Method) }
