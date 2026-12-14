// Command statuses shows pages and procedures that answer with a status they
// choose: a layout that refuses a visitor, a page that is gone, a page whose
// data does not exist, a procedure that refuses a name, and an error page
// that shows the status. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/statuses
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
