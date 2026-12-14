package api

import (
	"io"
	"net/http"
)

// Ping answers HEAD only.
//
//templstack:handler HEAD
func Ping(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "ping") }
