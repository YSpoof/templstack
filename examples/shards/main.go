// Command shards shows a shard: a part of the page that the server renders
// again when a signal it takes changes. One shard is placed twice, with a
// signal and a plain argument, and the page reads its request state.
// Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/shards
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
