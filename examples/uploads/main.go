// Command uploads shows a form that takes files: a file input with multiple,
// the upload's progress in a bar and in bytes, a button that cancels it, a
// rule per file returned as a field error, and a larger upload limit.
// Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/uploads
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
	// No ReadTimeout: it would cut a slow upload. ReadHeaderTimeout bounds
	// the start of a request; a proxy in front has its own body timeout.
	server := &http.Server{Addr: *addr, Handler: Handler(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	log.Fatal(server.ListenAndServe())
}
