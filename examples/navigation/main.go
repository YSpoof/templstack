// Command navigation shows how a page moves to another: links followed in
// place, ui.Go, ui.Replace and ui.Back from handlers, and a link that loads
// a new document. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/navigation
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
