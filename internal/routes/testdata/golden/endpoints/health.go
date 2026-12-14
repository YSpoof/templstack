package endpoints

import "net/http"

// Health answers GET and HEAD only.
//
//templstack:handler GET
func Health(w http.ResponseWriter, r *http.Request) { write(w, r, "health") }
