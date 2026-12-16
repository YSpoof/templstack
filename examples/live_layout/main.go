// Command live_layout shows a layout fed by live data: a player bar whose
// position a stream keeps current, and whose "now playing" is a live
// shard. A navigation between its pages replaces the page alone, the bar
// keeps playing, and the page's scroll container scrolls as the window
// does. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/live_layout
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
