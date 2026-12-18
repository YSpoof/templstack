package admin

import "net/http"

// Hook is for other sites, behind Guard.
//
//templstack:handler POST open
func Hook(w http.ResponseWriter, r *http.Request) {
	Exported.Add(1)
	_, _ = w.Write([]byte("hooked"))
}
