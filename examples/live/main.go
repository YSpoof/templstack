// Command live is a local tool that runs a job and shows its progress in
// every open window through a live shard (ui.Live, ui.Invalidate). Its
// stop button follows the quit recipe of docs/liveshards.md: every window goes
// to /stopped, then the server shuts down. Its /inbox page shows an
// inbox per account (ui.Audience, ui.InvalidateFor). Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/live
package main

import (
	"errors"
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/yspoof/templstack/ui"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	flag.Parse()
	log.Printf("listening on http://%s", *addr)
	// Plain HTTP on a local port: ui.Hosts refuses every Host but this
	// one, so another site's page cannot reach the tool through a name
	// that resolves to it (DNS rebinding).
	s := &http.Server{Addr: *addr, Handler: ui.Hosts(Handler(), *addr), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	server.Store(s)
	if err := s.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	// ListenAndServe returns when Shutdown starts: wait until it ended, so
	// every live connection got its shutdown frame.
	<-stopped
	log.Print("stopped")
}
