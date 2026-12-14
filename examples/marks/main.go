// Command marks shows the marks the runtime sets while pages change, and the
// CSS that shows them: a link being followed, a slow navigation, and the links
// to the page on screen. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/marks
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
