package api

import (
	"io"
	"net/http"
)

// Hook answers POST only: it gets no link.
//
//templstack:handler POST
func Hook(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "api.Hook") }
