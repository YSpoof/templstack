// Command ownworker shows an application's own service worker:
// serviceWorker.js, embedded and given to the tree's generated ServiceWorker
// as Source, imports
// the build module the framework serves (version, buildFiles, publicFiles)
// and precaches the listed icon. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/own_worker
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
