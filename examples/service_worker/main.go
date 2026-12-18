// Command serviceworker shows the built-in service worker: the tree's
// generated ServiceWorker around its handler precaches the framework's
// files of this build and the files listed in PublicFiles, here the icon
// and the web manifest that two endpoints serve, and the runtime registers
// it. No JavaScript is written. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/service_worker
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
	server := &http.Server{Addr: *addr, Handler: app(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	log.Fatal(server.ListenAndServe())
}
