package hidden

import (
	"net/http"
	"sync/atomic"
)

// Runs counts the runs of the root's endpoints.
var Runs atomic.Int64

// Hook is for other sites, behind no middleware.
//
//templstack:handler POST open
func Hook(w http.ResponseWriter, r *http.Request) {
	Runs.Add(1)
	_, _ = w.Write([]byte("hooked"))
}
