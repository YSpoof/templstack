// Command structure shows if, for and switch that follow state in the
// browser: a list filtered as the visitor types, a panel that opens with
// markup the server never wrote, a list kept in localStorage, rows with
// their own state, a block inside a shard, and 1000 rows at /many.
// Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/structure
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
