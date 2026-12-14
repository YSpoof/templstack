// Command csp shows a content security policy with a nonce: a wrapper
// around the generated handler sends the policy with a new nonce on every
// request, and the page's script element carries the same nonce. Regenerate
// its Go with
//
//	go run ./cmd/templstack generate examples/csp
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
