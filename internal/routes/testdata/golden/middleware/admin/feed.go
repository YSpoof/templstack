package admin

import (
	"io"
	"net/http"
)

// Feed answers GET only: no cross-origin protection, still behind the
// middleware.
//
//templstack:handler GET
func Feed(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "admin.Feed") }
