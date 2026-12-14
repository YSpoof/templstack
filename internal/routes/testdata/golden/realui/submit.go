package realui

import (
	"io"
	"net/http"
)

// Submit changes state: it is behind the cross-origin protection.
//
//templstack:handler POST
func Submit(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "submitted") }
