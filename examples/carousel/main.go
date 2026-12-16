// Command carousel shows a carousel without a script: previous and next
// buttons and dots that scroll a track to a slide (ScrollToChild), a dot that
// follows a scroll by hand (on.ScrollEnd with e.ScrollLeft and
// e.ClientWidth), and autoplay that pauses while the pointer is over it.
// Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/carousel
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
