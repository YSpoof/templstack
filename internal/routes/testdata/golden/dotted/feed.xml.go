package dotted

import (
	"io"
	"net/http"
)

//templstack:handler GET
func Feed(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "feed.xml") }
