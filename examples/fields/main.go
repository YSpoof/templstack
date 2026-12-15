// Command fields shows two-way bindings: a field of each kind bound to a
// signal with Bind, a group of radio buttons with BindGroup, and two fields
// bound to the fields of a struct signal with BindField. Regenerate its Go
// with
//
//	go run ./cmd/templstack generate examples/fields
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
