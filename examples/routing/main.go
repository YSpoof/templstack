// Command routing shows a route tree: pages from files, a path parameter,
// a layout around every page and an error page. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/routing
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
	server := &http.Server{Addr: *addr, Handler: app(http.HandlerFunc(oldInterface)), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	log.Fatal(server.ListenAndServe())
}
