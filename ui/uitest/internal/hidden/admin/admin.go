// Package admin is hidden from anonymous visitors.
package admin

import (
	"net/http"

	"github.com/yspoof/templstack/ui/uitest/internal/hidden/kit"
)

// Guard answers a visitor without the cookie user as a path that names no
// page: ui.ErrorPage with 404.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler { return kit.Guard("admin", next) }
