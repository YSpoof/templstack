// Command live_resource shows a live resource: a counter that every open
// page shows, read from a resource registered with ui.Live; a button's
// procedure adds one and calls ui.Invalidate, and every other page that
// shows the counter asks again for it, one request each; the page that
// clicked gets it in the call's answer (ui.Refreshes). Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/live_resource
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
