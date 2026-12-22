package open

import (
	"io"
	"net/http"
)

// Ping takes GET alone: another method gets the mux's 405.
//
//templstack:handler GET
func Ping(w http.ResponseWriter, r *http.Request) {
	_, _ = io.WriteString(w, "pong")
}
