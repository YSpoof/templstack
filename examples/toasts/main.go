// Command toasts shows on.Flash and on.Failure: a toast stack in the layout,
// a reactive component with no script of the page's own, filled by the
// flash of an answer in place, a failed request and the flash of a
// redirect. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/toasts
package main

import (
	"flag"
	"log"
	"net/http"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	flag.Parse()
	log.Printf("listening on http://%s", *addr)
	server := &http.Server{Addr: *addr, Handler: Handler(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	log.Fatal(server.ListenAndServe())
}
