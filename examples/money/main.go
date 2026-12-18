// Command money shows package functions called from reactive expressions:
// an amount typed as "1.234,56" read into integer cents, a line total and its
// text, computed by the same Go on the server and in the browser.
// Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/money
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/yspoof/templstack/ui"
)

// The pages are in the default document: ui.Lang gives its html element
// the language of the page.
func init() { ui.Lang("pt-BR") }

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	flag.Parse()
	log.Printf("listening on http://%s", *addr)
	server := &http.Server{Addr: *addr, Handler: Handler(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	log.Fatal(server.ListenAndServe())
}
