package api

import (
	"io"
	"net/http"
	"strings"
)

// Files takes the rest of the path.
//
//templstack:handler GET
func Files(w http.ResponseWriter, r *http.Request, path []string) {
	_, _ = io.WriteString(w, "api.Files ["+strings.Join(path, "|")+"]")
}
