// Command streams shows a stream: a server function that sends values one by
// one over a single call, shown as they arrive. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/streams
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
	// No ReadTimeout or WriteTimeout: they would cut a slow upload and a slow
	// download. A stream would outlast both: it clears them for itself.
	server := &http.Server{Addr: *addr, Handler: Handler(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	log.Fatal(server.ListenAndServe())
}
