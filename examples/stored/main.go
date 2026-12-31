// Command stored shows storage signals: favourites kept in the browser's
// localStorage, a heart on every card, a tip dismissed for the tab in
// sessionStorage, and a note the open tabs share. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/stored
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
