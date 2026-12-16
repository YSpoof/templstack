// Command devsignals shows the development list of signals: with
// TEMPLSTACK_DEV=1 the page lists its signals and their values, and without
// it nothing is written. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/dev_signals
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
