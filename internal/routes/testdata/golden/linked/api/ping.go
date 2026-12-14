// Package api has endpoints: those that answer GET get links.
package api

import (
	"io"
	"net/http"
)

//templstack:handler GET
func Ping(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "api.Ping") }
