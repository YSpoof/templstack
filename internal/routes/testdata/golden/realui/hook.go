package realui

import (
	"io"
	"net/http"
)

// Hook is for other sites.
//
//templstack:handler POST open
func Hook(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "hooked") }
