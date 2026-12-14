// Command rules shows ui.Rules: redirects and headers for paths, in a list
// around the generated handler. Regenerate its Go with
//
//	go run ./cmd/templstack generate examples/rules
package main

import (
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
	server := &http.Server{Addr: *addr, Handler: app(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	log.Fatal(server.ListenAndServe())
}

// app is the generated Handler behind the rules: the old paths of the blog,
// now the posts; a short path to the newest post; and a header that keeps
// every page out of other sites' frames. A rule is data for paths, pages or
// not; the handler is opaque to it.
func app() http.Handler {
	return ui.Rules(Handler(),
		// A wildcard, copied to the destination: /blog/1/x is /posts/1/x.
		ui.Rule{Path: "/blog/{rest...}", Redirect: "/posts/{rest...}", Status: http.StatusPermanentRedirect},
		// Over a page pattern, /posts/{id}: the browser follows it in place.
		ui.Rule{Path: "/posts/latest", Redirect: "/posts/3", Status: http.StatusTemporaryRedirect},
		// A header rule: "/" is the whole site.
		ui.Rule{Path: "/", Header: http.Header{"X-Frame-Options": {"DENY"}}},
	)
}
