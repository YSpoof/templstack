// Package items has a handler with an int parameter that takes GET alone.
package items

import (
	"io"
	"net/http"
	"strconv"
)

//templstack:handler GET
func Item(w http.ResponseWriter, r *http.Request, id int) {
	_, _ = io.WriteString(w, "item "+strconv.Itoa(id))
}
