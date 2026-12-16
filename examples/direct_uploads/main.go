// Command directuploads shows a form whose files go straight from the
// browser to object storage: ui.Direct presigns the parts of each file, the
// runtime uploads them with progress, retries and a cancel, and the form's
// function receives a reference per file, never its bytes. A fake store in
// memory stands in for the bucket, on a listener of its own.
// Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/direct_uploads
package main

import (
	"flag"
	"log"
	"net/http"
	"time"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	storeAddr := flag.String("store", "127.0.0.1:8081", "address of the fake store")
	flag.Parse()
	store = NewStore("http://"+*storeAddr, "http://"+*addr)
	go func() {
		log.Printf("the store listens on http://%s", *storeAddr)
		server := &http.Server{Addr: *storeAddr, Handler: store, ReadHeaderTimeout: 10 * time.Second}
		log.Fatal(server.ListenAndServe())
	}()
	log.Printf("listening on http://%s", *addr)
	server := &http.Server{Addr: *addr, Handler: Handler(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: time.Minute, IdleTimeout: 2 * time.Minute}
	log.Fatal(server.ListenAndServe())
}
