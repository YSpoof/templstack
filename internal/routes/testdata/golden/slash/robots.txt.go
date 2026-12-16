package slash

import (
	"io"
	"net/http"
)

// Robots is a file-like endpoint: its address keeps no slash.
//
//templstack:handler GET
func Robots(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "robots") }
