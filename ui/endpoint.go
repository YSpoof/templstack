package ui

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// The checks that the requests of the browser runtime share: procedure
// calls, streams, shard and resource requests, live connections. All arrive
// from the browser and are user input, so every check runs before any
// function of the application.

// requestHeader, set to 1, marks a request of the browser runtime: a
// procedure call, a stream, a shard or resource request, a live
// connection, a page data request or a submission in place.
const requestHeader = "X-Templstack-Request"

// maxBody limits a request body, so a client cannot make the server buffer
// an unbounded amount of memory.
const maxBody = 1 << 20

var (
	// crossOrigin also covers browsers that send no Sec-Fetch-Site, by
	// comparing Origin with Host.
	crossOrigin = http.NewCrossOriginProtection()
)

// TrustOrigin lets procedure calls, shard requests and requests to the
// protected endpoints of route trees from origin pass the cross-origin
// check. origin is scheme and host, such as
// "https://example.com". A request from a browser that sends no
// Sec-Fetch-Site header is checked by comparing its Origin with the
// request's Host; behind a reverse proxy that rewrites Host, call
// TrustOrigin with the origin the browser sees. Only a protected endpoint
// accepts from origin a request that the browser itself marks as coming
// from another site; procedure calls, shard requests, form posts and every
// other address of a route tree (a page, a path that names no page, a
// method an endpoint does not take) refuse it before any middleware.
func TrustOrigin(origin string) error {
	return crossOrigin.AddTrustedOrigin(origin)
}

// endpoint names the kind of request in the log records of refused ones.
type endpoint struct {
	refused string // the message of the record
	key     string // the attribute that holds the name
}

var (
	routeEndpoint    = endpoint{refused: "ui: request refused", key: "path"}
	procEndpoint     = endpoint{refused: "ui: procedure call refused", key: "procedure"}
	shardEndpoint    = endpoint{refused: "ui: shard request refused", key: "shard"}
	resourceEndpoint = endpoint{refused: "ui: resource request refused", key: "resource"}
)

// refuse answers a request that failed a check with 403, and logs why at
// debug level: the answer itself says little, and a refused request behind a
// proxy is otherwise hard to explain.
func refuse(rw http.ResponseWriter, r *http.Request, e endpoint, name, reason string) {
	e.logRefused(r, name, reason)
	http.Error(rw, "403 forbidden: "+reason, http.StatusForbidden)
}

// logRefused logs at debug level why the request r, of name, was refused.
func (e endpoint) logRefused(r *http.Request, name, reason string) {
	slog.DebugContext(r.Context(), e.refused, e.key, name, "reason", reason,
		"host", r.Host, "origin", r.Header.Get("Origin"))
}

// refuseCrossSite answers 403 to a request with an unsafe method from
// another site or origin, by protection's check (http.CrossOriginProtection:
// Sec-Fetch-Site of another site, or without it an Origin other than the
// Host), and reports whether it answered. Unless trusted, as only an
// endpoint of a route tree is, a request with an unsafe method its browser
// marks cross-site (crossSite) is refused also from an origin TrustOrigin
// admitted. The answer is one at
// every address, a route tree's and the framework's own endpoints alike
// (crossSiteAnswer), so it tells none from another; why goes to the log at
// debug level.
func refuseCrossSite(rw http.ResponseWriter, r *http.Request, protection *http.CrossOriginProtection, trusted bool, e endpoint, name string) bool {
	reason := "cross-site request"
	if err := protection.Check(r); err != nil {
		reason = err.Error()
	} else if trusted || !crossSite(r) || r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
		return false
	}
	e.logRefused(r, name, reason)
	crossSiteAnswer(rw)
	return true
}

// crossSiteAnswer writes the one answer to a request refused as coming
// from another site or origin: 403, "403 forbidden: cross-site request",
// never stored.
func crossSiteAnswer(rw http.ResponseWriter) {
	rw.Header().Set("Cache-Control", "no-store")
	http.Error(rw, "403 forbidden: cross-site request", http.StatusForbidden)
}

// failed answers a request whose function, called name, failed with err: 500
// without detail, since a panic's message may hold server details, which stay
// in the log.
func (e endpoint) failed(rw http.ResponseWriter, r *http.Request, name string, err error) {
	e.logFailed(r, name, err)
	http.Error(rw, "500 internal server error", http.StatusInternalServerError)
}

// logFailed logs the failure err of the function called name, a 500.
func (e endpoint) logFailed(r *http.Request, name string, err error) {
	logFailure(r, Failure{Kind: e.key, Name: name, Status: http.StatusInternalServerError, Err: err}, "ui: "+e.key+" failed", e.key, name, "error", err)
}

// methodNotAllowed answers 405 to a request whose method is not among
// allow, never stored, as every error answer of the framework.
func methodNotAllowed(rw http.ResponseWriter, allow string) {
	rw.Header().Set("Allow", allow)
	rw.Header().Set("Cache-Control", "no-store")
	http.Error(rw, "405 method not allowed", http.StatusMethodNotAllowed)
}

// crossSite reports whether the browser marks r as coming from another
// site. An empty Sec-Fetch-Site is none, as http.CrossOriginProtection
// takes it: no browser sends one, and a request without the header passes
// the site check everywhere already (the Origin decides), so this admits
// nothing new.
func crossSite(r *http.Request) bool {
	site := r.Header.Values("Sec-Fetch-Site")
	return len(site) > 0 && site[0] != "" && site[0] != "same-origin" && site[0] != "none"
}

// checkPost answers a request to the endpoint e that is not a same-origin
// POST with a JSON body from the browser runtime, and reports whether the
// request passed: 403 for an unsafe method from another site or origin
// (refuseCrossSite), whatever the method, then 405 for another method, 403
// without the header X-Templstack-Request: 1, 412 for a page of another
// build (refuseStale), 415 for a body that is not JSON.
func checkPost(rw http.ResponseWriter, r *http.Request, protection *http.CrossOriginProtection, e endpoint, name string) bool {
	if refuseCrossSite(rw, r, protection, false, e, name) {
		return false
	}
	if r.Method != http.MethodPost {
		methodNotAllowed(rw, http.MethodPost)
		return false
	}
	if !fromRuntime(rw, r, e, name) {
		return false
	}
	if refuseStale(rw, r) {
		return false
	}
	return jsonBody(rw, r)
}

// fromRuntime answers 403 to a request to the endpoint e without the
// header X-Templstack-Request: 1 and reports whether it has it. A
// cross-site form cannot set a custom header, and a cross-site script
// cannot without a CORS preflight, which is never granted here.
func fromRuntime(rw http.ResponseWriter, r *http.Request, e endpoint, name string) bool {
	if r.Header.Get(requestHeader) != "1" {
		refuse(rw, r, e, name, "X-Templstack-Request: 1 is required")
		return false
	}
	return true
}

// jsonBody answers 415 to a request whose body is not JSON and reports
// whether it is.
func jsonBody(rw http.ResponseWriter, r *http.Request) bool {
	if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || media != "application/json" {
		http.Error(rw, "415 unsupported media type: application/json is required", http.StatusUnsupportedMediaType)
		return false
	}
	return true
}

// readError returns err when it says the body was too large, so the caller
// can answer 413 rather than 400, and nil otherwise.
func readError(err error) error {
	if _, tooBig := errors.AsType[*http.MaxBytesError](err); tooBig {
		return err
	}
	return nil
}

// refuseBody answers a request whose body did not decode, for the reason
// err: 413 when it was too large, 400 otherwise, with why (refusalText).
func refuseBody(rw http.ResponseWriter, err error) {
	if readError(err) != nil {
		http.Error(rw, "413 request body too large", http.StatusRequestEntityTooLarge)
		return
	}
	http.Error(rw, "400 bad request: "+refusalText(err), http.StatusBadRequest)
}

// errUnread is why a body that could not be read is refused.
var errUnread = errors.New("the body could not be read")

// ownErrors are the types of the errors this program makes of a body:
// errors.New and fmt.Errorf, around one error or several.
var ownErrors = []reflect.Type{
	reflect.TypeOf(errUnread),
	reflect.TypeOf(fmt.Errorf("%w", errUnread)),
	reflect.TypeOf(fmt.Errorf("%w%w", errUnread, errUnread)),
}

// echoed reports whether a 400 may carry the text of err, why a body did
// not decode: an error made here of what the body holds, around nothing
// but such errors and the JSON decoder's syntax error. Any other is not
// about the body's text: what its reader failed with (a deadline, a
// connection lost, a middleware's reader), whose text names the server's
// address and the peer's, or an error of a package this one does not know.
func echoed(err error) bool {
	if _, syntax := err.(*jsontext.SyntacticError); syntax {
		return true
	}
	if !slices.Contains(ownErrors, reflect.TypeOf(err)) {
		return false
	}
	switch e := err.(type) {
	case interface{ Unwrap() error }:
		return echoed(e.Unwrap())
	case interface{ Unwrap() []error }:
		return !slices.ContainsFunc(e.Unwrap(), func(inner error) bool { return !echoed(inner) })
	}
	return true
}

// refusalText returns the text of err, why a body did not decode, for its
// 400: err's own when it may be told (echoed), which quotes at most 40
// characters of the body (docs/security.md), else errUnread's. A syntax
// error of the JSON itself is told by its cause and its offset: jsontext
// tells it with a member's whole name (one given twice) and up to 100
// bytes of the path to it, names of the body.
func refusalText(err error) string {
	if !echoed(err) {
		return errUnread.Error()
	}
	text := err.Error()
	if syntax, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
		cause := "invalid JSON"
		if syntax.Err != nil {
			cause = syntax.Err.Error()
		}
		text = strings.Replace(text, syntax.Error(), cause+" at offset "+strconv.FormatInt(syntax.ByteOffset, 10), 1)
	}
	return text
}
