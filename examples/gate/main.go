// Command gate shows a gate at the root: a middleware that admits a signed-in
// visitor everywhere and an anonymous one only to the pages of a list, each
// with its own forms, while every code module stays closed to them.
// Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/gate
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
