package slash

import (
	"io"
	"net/http"
)

// A is an endpoint whose address is a prefix of the page /a/b.
//
//templstack:handler GET
func A(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "a") }
