// Command keep shows elements that keep the visitor's version when their
// shard renders again: a whole element with { Keep()... }, and the
// attribute list form, { Keep("class")... }. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/keep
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
