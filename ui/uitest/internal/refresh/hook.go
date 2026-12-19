package refresh

import "net/http"

// Hook is for other sites.
//
//templstack:handler POST open
func Hook(w http.ResponseWriter, r *http.Request) {
	Ran.Add(1)
	_, _ = w.Write([]byte("hooked"))
}
