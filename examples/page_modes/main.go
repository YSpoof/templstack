// Command page_modes shows the three modes of a page: the default (the
// server renders the first load, the browser renders the navigations),
// csr=false (no runtime: HTML and plain forms) and ssr=false (the browser
// renders the first load too). Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/page_modes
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
