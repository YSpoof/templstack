// Package api has endpoints: a protected one, one that answers GET, and
// one with a rest parameter.
package api

import (
	"io"
	"net/http"
)

// X answers POST, behind the cross-origin protection.
//
//templstack:handler POST
func X(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "api.X") }
