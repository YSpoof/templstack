// Package slasherr is a route tree for the tests of ui.ErrorPage in a tree
// whose addresses end in a slash (//templstack:slash in app.templ): the
// middleware of its root and of its directory admin answer with
// ui.ErrorPage when a request says so (X-Refuse), each directory with a
// layout and an error page of its own. Regenerate its Go with
//
//	go run ./cmd/templstack generate ui/uitest/internal/slasherr
package slasherr

import (
	"net/http"

	"github.com/yspoof/templstack/ui/uitest/internal/slasherr/kit"
)

// Guard is the root's middleware.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler { return kit.Guard("root", next) }
