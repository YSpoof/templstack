package admin

import (
	"net/http"
	"sync/atomic"
)

// Exported counts the runs of Export.
var Exported atomic.Int64

// Export is the endpoint POST /admin/export, behind Guard and the
// cross-origin protection.
//
//templstack:handler POST
func Export(w http.ResponseWriter, r *http.Request) {
	Exported.Add(1)
	_, _ = w.Write([]byte("exported"))
}
