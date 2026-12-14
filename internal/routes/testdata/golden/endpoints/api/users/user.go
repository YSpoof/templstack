// Package users has a handler with a parameter, for two methods.
package users

import (
	"io"
	"net/http"
	"strconv"
)

//templstack:handler GET POST
func User(w http.ResponseWriter, r *http.Request, id int) {
	_, _ = io.WriteString(w, "user "+r.Method+" "+strconv.Itoa(id))
}
