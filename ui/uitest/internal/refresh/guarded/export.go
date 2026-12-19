package guarded

import "net/http"

// Export changes state: the cross-origin protection refuses other sites.
//
//templstack:handler POST
func Export(w http.ResponseWriter, r *http.Request) {
	Ran.Add(1)
	_, _ = w.Write([]byte("exported"))
}
