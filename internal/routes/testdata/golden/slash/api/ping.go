package api

import (
	"io"
	"net/http"
)

// Ping answers GET.
//
//templstack:handler GET
func Ping(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "api.Ping") }
