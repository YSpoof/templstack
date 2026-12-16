// Package gated is a route tree for the tests of package uitest whose root
// has middleware: every page names the root's code module in its signal
// table (member m). Regenerate its Go with
//
//	go run ./cmd/templstack generate ui/uitest/internal/gated
package gated

import (
	"net/http"

	"github.com/yspoof/templstack/ui"
)

// Pass is the root's middleware; it lets every request through.
//
//templstack:middleware
func Pass(next http.Handler) http.Handler { return next }

// The shards of the search page.
var (
	Recent  = ui.NewShard1("gated.recent", recent)
	Results = ui.NewShard1("gated.results", results)
	Tally   = ui.NewShard1("gated.tally", tally)
	Outer   = ui.NewShard1("gated.outer", outer)
	Inner   = ui.NewShard1("gated.inner", inner)
)
