// Package staff is a group hidden from anonymous visitors: its pages are
// at the root's URLs.
//
//templstack:group
package staff

import (
	"net/http"

	"github.com/yspoof/templstack/ui/uitest/internal/hidden/kit"
)

// Guard answers a visitor without the cookie user with ui.ErrorPage and
// 404.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler { return kit.Guard("staff", next) }
