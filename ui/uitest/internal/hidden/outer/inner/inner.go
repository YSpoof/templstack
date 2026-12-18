// Package inner is hidden from anonymous visitors, below outer.
package inner

import (
	"net/http"

	"github.com/yspoof/templstack/ui/uitest/internal/hidden/kit"
)

// Guard answers a visitor without the cookie user with ui.ErrorPage and
// 404.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler { return kit.Guard("inner", next) }
