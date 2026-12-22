package admin

import (
	"io"
	"net/http"
	"strings"
)

// Files takes the rest of the path.
//
//templstack:handler
func Files(w http.ResponseWriter, r *http.Request, path []string) {
	_, _ = io.WriteString(w, "files ["+strings.Join(path, "|")+"]")
}
