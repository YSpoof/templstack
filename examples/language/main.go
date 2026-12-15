// Command language shows a page refreshed in place: switching the language
// sets a cookie and refreshes the page, which the server renders in the new
// language while the text the visitor typed stays. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/language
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
