// Command rootmain stands for a route tree whose root is a package main with
// middleware, as its generated handler registers it: the chain as "main",
// the name a program gives the package's functions, and the root package by
// its import path at start. A test binary names the functions by the
// import path instead.
package main

import (
	"net/http"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
	_ "github.com/yspoof/templstack/ui/internal/mwtest/rootmain/audit" // for its procedure
)

// Refuse stands for the root's middleware: it refuses every request.
func Refuse(http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "refused", http.StatusForbidden)
	})
}

var templstackM1 = gen.Chain(nil, "main", Refuse)

func init() {
	gen.RootPackage("main", "github.com/yspoof/templstack/ui/internal/mwtest/rootmain")
}

// Purge is a procedure of the root package.
var Purge = ui.NewProc0("rootmain.purge", func(*ui.Cx) string { return "purged" })

func main() {}
