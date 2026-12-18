// Package outer is behind middleware that refuses nobody; its directory
// inner is hidden.
package outer

import (
	"net/http"

	"github.com/yspoof/templstack/ui/uitest/internal/hidden/kit"
)

// Pass records each request.
//
//templstack:middleware
func Pass(next http.Handler) http.Handler { return kit.Pass("outer", next) }
