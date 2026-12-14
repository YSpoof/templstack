package posts

import (
	"encoding/json/v2"
	"net/http"
)

// Feed answers GET /posts/feed with the posts as JSON, for other programs.
//
// An endpoint gets none of the checks of a procedure: any site may read it,
// so it only reads, and only for GET and HEAD. The method list is also what
// lets /posts/feed stand beside the page /posts/{id}.
//
//templstack:handler GET
func Feed(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.MarshalWrite(w, all); err != nil {
		http.Error(w, "the feed could not be written", http.StatusInternalServerError)
	}
}
