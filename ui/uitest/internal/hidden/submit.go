package hidden

import "net/http"

// Submit changes state, behind no middleware: the cross-origin protection
// refuses other sites.
//
//templstack:handler POST
func Submit(w http.ResponseWriter, r *http.Request) {
	Runs.Add(1)
	_, _ = w.Write([]byte("submitted"))
}
