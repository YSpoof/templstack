package ui

import "net/http"

// SameOrigin reports whether r comes from this origin or from one
// TrustOrigin admitted, by the check an endpoint of a route tree applies to
// a request with an unsafe method (refuseCrossSite), whatever r's method:
// true for Sec-Fetch-Site same-origin or none, false for any other value
// unless the Origin is trusted; without Sec-Fetch-Site (or with it empty),
// true when the Origin's host is r.Host (the scheme is not compared:
// browsers that send no Sec-Fetch-Site are old ones) or a trusted origin,
// false for any other Origin, "null" included. Behind a proxy that rewrites
// Host, TrustOrigin the origin the browser sees. A request with neither
// header is true, as the unsafe-method check takes it: it comes from a
// program that is no browser (a browser's WebSocket handshake always
// carries Origin). Such a client, a WebSocket one included, is told apart
// by the application's own authentication, never by this answer.
//
// The framework refuses such a request for unsafe methods only. An
// endpoint that upgrades a GET (a WebSocket, an event stream) asks it
// before upgrading:
//
//	if !ui.SameOrigin(r) {
//		http.Error(w, "forbidden", http.StatusForbidden)
//		return
//	}
//
// It only reports; it answers nothing and logs nothing.
func SameOrigin(r *http.Request) bool {
	unsafe := *r // the check passes every safe method
	unsafe.Method = http.MethodPost
	return crossOrigin.Check(&unsafe) == nil
}
