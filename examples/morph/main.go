// Command morph shows a shard updated in place: the field the visitor types
// in sits inside the shard the server renders again, and keeps its focus and
// its text; keyed rows keep theirs while rows are added and moved.
// Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/morph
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
