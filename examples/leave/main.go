// Command leave shows on.Leave: a note kept as a draft, without a question,
// when the visitor leaves its page in place, and a step kept before the next
// page is fetched (on.BeforeFetch). Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/leave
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
