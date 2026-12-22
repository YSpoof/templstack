// Package users has a handler with an int parameter, behind admin's
// middleware.
package users

import (
	"io"
	"net/http"
	"strconv"
)

//templstack:handler
func User(w http.ResponseWriter, r *http.Request, id int) {
	_, _ = io.WriteString(w, "user "+strconv.Itoa(id))
}
