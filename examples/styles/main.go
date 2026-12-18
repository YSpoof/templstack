// Command styles shows Tailwind CSS: styles/app.css is the entry, templstack
// generate builds the stylesheet with the standalone compiler, and the
// default document links it. Regenerate its Go and its stylesheet with
//
//	go run ./cmd/templstack generate examples/styles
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
