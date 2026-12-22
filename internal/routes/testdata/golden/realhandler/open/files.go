// Package open has a handler that takes the rest of the path, behind no
// middleware, where no error page serves.
package open

import (
	"io"
	"net/http"
	"strings"
)

//templstack:handler
func Files(w http.ResponseWriter, r *http.Request, path []string) {
	_, _ = io.WriteString(w, "files ["+strings.Join(path, "|")+"]")
}
