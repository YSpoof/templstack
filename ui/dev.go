package ui

import (
	"crypto/rand"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// devHosts are the host names that TEMPLSTACK_DEV_HOSTS, comma-separated,
// adds to those development mode serves (see refuseDevHost).
var devHosts = parseDevHosts(os.Getenv("TEMPLSTACK_DEV_HOSTS"))

// parseDevHosts returns the names of list, comma-separated, in lower case.
func parseDevHosts(list string) []string {
	var hosts []string
	for host := range strings.SplitSeq(list, ",") {
		if host = strings.ToLower(strings.TrimSpace(host)); host != "" {
			hosts = append(hosts, host)
		}
	}
	return hosts
}

func init() { link.RefuseDevHost = refuseDevHost }

// devHostRefused is the answer of refuseDevHost.
const devHostRefused = "403 forbidden: in development mode only an IP address, localhost, a name ending in .localhost or a name listed in TEMPLSTACK_DEV_HOSTS is served"

// refuseDevHost answers 403 and reports true when development mode is on and
// r's Host, port ignored, is none of: an IP address, localhost, a name
// ending in .localhost, a name of TEMPLSTACK_DEV_HOSTS. A page of another
// site could otherwise reach the development server under a name of its own
// that resolves to the server's address (DNS rebinding). The generated
// route handler (gen.RefuseDevHost) and Assets call it first, for every
// path below them; a page's handler calls it too, since Page serves
// outside a route tree.
func refuseDevHost(rw http.ResponseWriter, r *http.Request) bool {
	if !render.Dev {
		return false
	}
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(strings.TrimSuffix(strings.TrimPrefix(host, "["), "]"))
	if _, err := netip.ParseAddr(host); err == nil || host == "localhost" || strings.HasSuffix(host, ".localhost") || slices.Contains(devHosts, host) {
		return false
	}
	http.Error(rw, devHostRefused, http.StatusForbidden)
	return true
}

// buildID names this process: the browser reloads when the stream brings
// another identity than the page was rendered with, which means the
// application was restarted with a new build. rand.Text needs no escaping.
var buildID = rand.Text()

// devEventsPath is the event stream of development mode.
const devEventsPath = AssetsPath + "dev/events"

// devPing is how often an idle stream sends a comment, so proxies and the
// browser keep the connection.
var devPing = 15 * time.Second

// serveDevEvents sends the build identity and then keeps the connection open
// until the client goes away or the server shuts down: the drop is how the
// browser learns of a restart.
func serveDevEvents(rw http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(rw, http.MethodGet)
		return
	}
	// Another site's page may not read the build identity or hold
	// connections of the development server. Browsers omit Sec-Fetch-Site
	// on plain-http hosts that are not loopback, but send Origin with a
	// stream another origin opens.
	if crossSite(r) || otherOrigin(r) {
		http.Error(rw, "403 forbidden: cross-site request", http.StatusForbidden)
		return
	}
	flusher, ok := rw.(http.Flusher)
	if !ok {
		http.Error(rw, "500 streaming is not supported", http.StatusInternalServerError)
		return
	}
	// Registered before the first write, so a shutdown that begins right
	// after it still ends the stream.
	shutdown := shutdownOf(r)
	rw.Header().Set("Content-Type", "text/event-stream")
	rw.Header().Set("Cache-Control", "no-store")
	rc := http.NewResponseController(rw)
	defer endDeadline(rc)
	send := func(text string) {
		// A deadline around each write only, which replaces the server's
		// WriteTimeout: on HTTP/2 a deadline is a timer that resets the
		// stream when it fires, a write under way or not.
		_ = rc.SetWriteDeadline(time.Now().Add(streamWriteTimeout))
		fmt.Fprint(rw, text)
		flusher.Flush()
		_ = rc.SetWriteDeadline(time.Time{})
	}
	send(fmt.Sprintf("retry: 300\n\ndata: %s\n\n", buildID))
	tick := time.NewTicker(devPing)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-shutdown:
			return
		case <-tick.C:
			send(": ping\n\n")
		}
	}
}

// otherOrigin reports whether r carries an Origin header whose host and
// port differ from r's Host.
func otherOrigin(r *http.Request) bool {
	origin := r.Header.Values("Origin")
	if len(origin) == 0 {
		return false
	}
	u, err := url.Parse(origin[0])
	return err != nil || u.Host != r.Host
}

// shutdowns holds, for each server, a channel closed when the server shuts
// down, and stays closed: the flag that a stream starting later ends at
// once. http.Server.Shutdown waits for active connections to go idle, which
// a stream never does by itself.
//
// Shutdown runs only the hooks registered before it began, and net/http
// does not tell otherwise that it began: so Assets registers a server at
// its first request of any kind (the runtime's script comes before a page's
// first stream), and a server's first request arriving during its shutdown
// is the one case missed. A server is kept for the life of the program: a
// program has few, which live as long as it does; a weak.Pointer key would
// need a cleanup to delete its entry, more code for tests only.
var shutdowns sync.Map // *http.Server -> chan struct{}

// shutdownOf returns the channel of the server that serves r, or nil,
// registering the server at its first call.
func shutdownOf(r *http.Request) <-chan struct{} {
	srv, _ := r.Context().Value(http.ServerContextKey).(*http.Server)
	if srv == nil {
		return nil
	}
	if ch, ok := shutdowns.Load(srv); ok {
		return ch.(chan struct{})
	}
	ch, loaded := shutdowns.LoadOrStore(srv, make(chan struct{}))
	if !loaded {
		srv.RegisterOnShutdown(func() { close(ch.(chan struct{})) })
	}
	return ch.(chan struct{})
}
