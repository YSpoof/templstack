// Package admin is behind its own middleware, with a layout and an error
// page.
package admin

import (
	"net/http"

	"github.com/yspoof/templstack/ui/uitest/internal/slasherr/kit"
)

// Guard is admin's middleware.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler { return kit.Guard("admin", next) }
