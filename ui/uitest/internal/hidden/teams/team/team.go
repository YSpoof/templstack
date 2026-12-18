// Package team is the parameter directory /teams/{team}, hidden from
// anonymous visitors.
package team

//templstack:param team string

import (
	"net/http"

	"github.com/yspoof/templstack/ui/uitest/internal/hidden/kit"
)

// Guard answers a visitor without the cookie user with ui.ErrorPage and
// 404, and records the path value team of a request it hands on.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler { return kit.Guard("team", next) }
