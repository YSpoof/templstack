// Command redirects shows the ways a request is sent elsewhere: a page that
// moved for good, a page that redirects, and a procedure that redirects the
// browser to a place the visitor named. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/redirects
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
