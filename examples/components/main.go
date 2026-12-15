// Command components shows components: a component that wraps what its
// caller puts inside it, one signal per call of a component, and shared
// components of another package that take handlers and a ref from their
// caller. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/components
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
