package endpoints

import "net/http"

// Upload answers POST only.
//
//templstack:handler POST
func Upload(w http.ResponseWriter, r *http.Request) { write(w, r, "upload") }
