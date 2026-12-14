package admin

import (
	"io"
	"net/http"
)

// Export is an endpoint behind the same middleware.
//
//templstack:handler POST
func Export(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, "export for "+User(r.Context())+"\n")
}
