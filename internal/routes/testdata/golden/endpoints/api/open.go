package api

import (
	"io"
	"net/http"
)

// Open answers every method, from any site.
//
//templstack:handler open
func Open(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "open "+r.Method) }
