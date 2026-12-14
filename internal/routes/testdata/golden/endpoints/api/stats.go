// Package api holds handlers.
package api

import (
	"io"
	"net/http"
)

// Stats answers every method.
//
//templstack:handler
func Stats(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "stats "+r.Method) }
