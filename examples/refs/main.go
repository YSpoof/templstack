// Command refs shows element references: a handler that focuses a field,
// opens a dialog, which no state can do, and gives the focus back to a
// button of another shard by its id. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/refs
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
