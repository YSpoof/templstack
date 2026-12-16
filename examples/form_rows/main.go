// Command formrows is a service order whose items are rows of one form:
// added and removed by buttons that post without JavaScript and act in
// place with it, each row's fields rendered by shared field components and
// given their own errors. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/form_rows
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
