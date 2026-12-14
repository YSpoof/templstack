// Command optimistic shows optimistic values: a handler shows the expected
// value at once with SetOptimistic, and the page shows the server's answer,
// or the old value again after a failure. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/optimistic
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
