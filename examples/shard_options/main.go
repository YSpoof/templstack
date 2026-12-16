// Command shardoptions shows when a shard asks the server: a search that
// waits for a pause in typing (ui.Debounce), a clock rendered again every
// second (ui.Every), and a part far down that loads when scrolled near
// (Lazy). Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/shard_options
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
