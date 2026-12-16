// Command forms shows a form that works without JavaScript and is submitted
// in place with it: typed input, errors next to the fields, the typed values
// kept after a failure, a button disabled while a submission is under way,
// a flash after the redirect; and a dialog whose form stays open for the
// next entry, refreshing a list and showing a flash; and a shelf of rows,
// each with its own instance of one form, busy and failing on its own.
// Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/forms
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/yspoof/templstack/ui"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	flag.Parse()
	// Several instances behind a load balancer share one secret, so the
	// flash a redirect sets in one is shown by the one the destination hits.
	if secret := os.Getenv("FORMS_SECRET"); secret != "" {
		if err := ui.Secret([]byte(secret)); err != nil {
			log.Fatal(err)
		}
	}
	log.Printf("listening on http://%s", *addr)
	server := &http.Server{Addr: *addr, Handler: Handler(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	log.Fatal(server.ListenAndServe())
}
