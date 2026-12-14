// Command daisyui shows daisyUI: the command templstack daisyui writes the
// plugin files, styles/app.css loads one, and the page uses the components'
// class names. Regenerate its Go and its stylesheet with
//
//	go run ./cmd/templstack generate examples/daisyui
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
