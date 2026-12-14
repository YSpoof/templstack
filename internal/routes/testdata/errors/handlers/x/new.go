package x

import "net/http"

// New answers every method on /x/new, more specific than the page's path
// but more general in method: the mux refuses the pair.
//
//templstack:handler
func New(w http.ResponseWriter, r *http.Request) {}
