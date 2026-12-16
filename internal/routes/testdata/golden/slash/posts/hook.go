package posts

import (
	"io"
	"net/http"
)

// Hook answers POST beside the page /posts/{id}, whose GET pattern matches
// its address too.
//
//templstack:handler POST
func Hook(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "posts.Hook") }
