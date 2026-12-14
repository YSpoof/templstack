package admin

import (
	"io"
	"net/http"
)

// Export changes state, so it is behind the cross-origin protection, which
// runs before the middleware.
//
//templstack:handler POST
func Export(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "admin.Export") }
