// Command refresh shows how a shard is rendered again on request: a
// procedure that changed the data names the shard in its answer, and a
// handler asks for the render with x.Refresh(). Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/refresh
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
