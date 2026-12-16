// Command resources shows resources: a list read from a server function
// that follows a search box and a page number in the browser, a detail a
// handler waits for, a procedure that refreshes the list, and a failure
// with its retry. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/resources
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
