// Package serviceorders is the directory service_orders, whose underscore
// becomes a hyphen in the URL, as in a file name: /service-orders/list.
package serviceorders

import (
	"io"
	"net/http"
)

//templstack:handler GET
func List(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, "service orders") }
