package posts

import (
	"io"
	"net/http"
)

// Feed is a file-like endpoint that answers POST beside the page
// /posts/{id}.
//
//templstack:handler POST
func Feed(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "posts.Feed") }
