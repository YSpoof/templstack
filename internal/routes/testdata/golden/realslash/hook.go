package realslash

import (
	"io"
	"net/http"
)

// Hook answers POST, behind the cross-origin protection.
//
//templstack:handler POST
func Hook(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "hook "+r.URL.Path) }
