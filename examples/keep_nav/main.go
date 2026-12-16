// Command keepnav shows elements kept across a navigation in place: a panel
// marked { Keep()... } that stays the same node, with what the
// visitor typed, scrolled and loaded, when the next page renders it too,
// and a details element whose open state the next page keeps. Regenerate
// its Go with
//
//	go run ./cmd/templstack generate examples/keep_nav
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
