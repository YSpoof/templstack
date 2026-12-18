// Command universal shows, in pages the browser renders on navigation, the
// constructs a page's view writes as the server does: a list over a
// resource with a pager on URL state, rows through a component of another
// package with children and attributes, statements and loops, classes over
// state, formatted cells, a title from the resource; a detail page with a
// route parameter, a ref, a derived value, a form-less editor bound field
// by field with a leave guard, and a deferred island; procedures whose
// answers carry the list. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/universal
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/yspoof/templstack/ui"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	flag.Parse()
	// The browser renders navigations to the pages that have a view
	// (experimental, off by default).
	ui.ServerNavigation(false)
	log.Printf("listening on http://%s", *addr)
	server := &http.Server{Addr: *addr, Handler: Handler(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	log.Fatal(server.ListenAndServe())
}
