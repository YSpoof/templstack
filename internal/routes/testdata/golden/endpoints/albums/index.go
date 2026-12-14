// Package albums has a handler in index.go, which answers the directory's
// own URL, /albums, as index.go does for a page.
package albums

import (
	"io"
	"net/http"
)

//templstack:handler GET
func Albums(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "albums") }
