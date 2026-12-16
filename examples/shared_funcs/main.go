// Command sharedfuncs shows functions of another package of the module
// called from the handlers of pages in two packages: the input masks of
// internal/masks, written once, run in the browser as the visitor types and
// on the server when it renders. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/shared_funcs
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
