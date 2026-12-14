package swatches

import (
	"fmt"
	"net/http"
)

// Swatch answers /swatches/{hex} with a square of the colour, as SVG. The
// parameter after the request is a path parameter, as for a page.
//
//templstack:handler GET
func Swatch(w http.ResponseWriter, r *http.Request, hex Hex) {
	w.Header().Set("Content-Type", "image/svg+xml")
	fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64"><rect width="64" height="64" fill="#%s"/></svg>`, hex)
}
