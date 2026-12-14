// Package items has an endpoint that takes a string and the rest of the path.
package items

import (
	"io"
	"net/http"
	"strings"
)

//templstack:handler GET POST
func Item(w http.ResponseWriter, r *http.Request, item string, rest []string) {
	_, _ = io.WriteString(w, "items.Item "+item+" ["+strings.Join(rest, "|")+"]")
}
