// Command files shows an application's own public files: ui.Files serves
// static/ of package assets at /static/, beside the generated handler on one
// mux, with one content hash in every address the page writes, so the
// module's relative import and the stylesheet's url(...) need no rewriting.
// Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/files
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/yspoof/templstack/examples/files/assets"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	flag.Parse()
	log.Printf("listening on http://%s", *addr)
	server := &http.Server{Addr: *addr, Handler: app(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	log.Fatal(server.ListenAndServe())
}

// app serves the application's files at /static/ and everything else with
// the generated handler.
func app() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/static/", assets.Static)
	mux.Handle("/", Handler())
	return mux
}
