package refresh

import "net/http"

// Submit changes state: the cross-origin protection refuses other sites.
// It sets the Cache-Control that X-Endpoint-Cache names.
//
//templstack:handler POST
func Submit(w http.ResponseWriter, r *http.Request) {
	Ran.Add(1)
	if v := r.Header.Get("X-Endpoint-Cache"); v != "" {
		w.Header().Set("Cache-Control", v)
	}
	_, _ = w.Write([]byte("submitted"))
}
