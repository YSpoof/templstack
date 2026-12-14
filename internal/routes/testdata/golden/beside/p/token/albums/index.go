// Package albums answers HEAD at its directory's URL, beside albums.go.
package albums

import "net/http"

//templstack:handler HEAD
func Index(w http.ResponseWriter, r *http.Request, token string) {
	w.Header().Set("X-Albums", "index "+token)
}
