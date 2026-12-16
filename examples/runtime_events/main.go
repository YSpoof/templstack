// Command runtimeevents shows the runtime's events for a page's own script:
// templstack:shard after a shard's markup changed, templstack:error when a
// request failed, templstack:beforeshard before a shard's update, which the
// script holds while a pointer is down. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/runtime_events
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
	server := &http.Server{Addr: *addr, Handler: app(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	log.Fatal(server.ListenAndServe())
}
