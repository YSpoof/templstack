package ui

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"reflect"
	"strings"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// Form submissions: a POST to a page's URL whose query's _form names a
// form. The checks that need no application code run first (checkForm),
// before the page's middleware in a route tree (formPost); then the page,
// the body and the form's function (serveForm, from servePage).

// formQuery is the query parameter that names the form a POST submits, and
// formKeyQuery the one that names its instance (Form.At).
const (
	formQuery    = "_form"
	formKeyQuery = "_key"
)

// stayHeader marks the answer to a submission of the runtime whose function
// called cx.Stay: a success that does not navigate. Its value is 1, or keep
// for cx.Stay(ui.KeepValues).
const stayHeader = "X-Templstack-Stay"

// stayValue is the value of stayHeader: keep when the controls keep their
// values.
func stayValue(keep bool) string {
	if keep {
		return "keep"
	}
	return "1"
}

// checkedKey is the key of the request context that holds the form whose
// submission passed checkForm.
type checkedKey struct{}

func init() { link.FormPost = formPost }

// formPost returns h behind checkForm, for the POST of a page of a route
// tree, or behind checkData for a page data request (pagedata.go): the
// checks run before the page's middleware, so it never sees a forged
// submission or data request.
func formPost(h http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if isData(r) {
			if checkData(rw, r) {
				h.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), dataKey{}, entered(r))))
			}
			return
		}
		f, ok := checkForm(rw, r)
		if !ok {
			return
		}
		ctx := context.WithValue(r.Context(), checkedKey{}, f)
		if f.refreshes().resources != nil {
			// The request its riding reads are built from (resourceride.go).
			ctx = context.WithValue(ctx, formEnteredKey{}, entered(r))
		}
		h.ServeHTTP(rw, r.WithContext(ctx))
	})
}

// checkForm answers a POST that is no acceptable form submission and
// reports whether r passed: 405 without _form, the development host check,
// 403 for a request from another site or origin (as procedures: no token
// and no custom header needed, so a form without JavaScript passes), 404
// when _form names no form, 412 for a submission of the runtime from a page
// of another build (refuseStale), 400 for a _key that is empty, repeated or
// no key of an instance, 415 for a body that is not URL-encoded UTF-8, or
// not multipart/form-data for a form with a file field. A submission that
// passes has its body bounded by the form's limit. A hook request of
// direct uploads (_upload) gets checkUpload's checks instead of the last
// two.
func checkForm(rw http.ResponseWriter, r *http.Request) (*form, bool) {
	name := r.URL.Query().Get(formQuery)
	if name == "" {
		methodNotAllowed(rw, "GET, HEAD")
		return nil, false
	}
	rw.Header().Set("Cache-Control", "no-store")
	if crossSite(r) {
		refuse(rw, r, formEndpoint, name, "cross-site request")
		return nil, false
	}
	if err := crossOrigin.Check(r); err != nil {
		refuse(rw, r, formEndpoint, name, "cross-origin request: "+err.Error())
		return nil, false
	}
	// A submission of the runtime carries its page's build: another build
	// is 412, before anything is read or run (add-build-check). A document
	// submission carries none and is served as it is.
	if r.Header.Get(requestHeader) == "1" && refuseStale(rw, r) {
		return nil, false
	}
	f := lookupForm(name)
	if f == nil || !servedHere(r.Context(), formEndpoint.key, name) {
		http.NotFound(rw, r)
		return nil, false
	}
	if keys, ok := r.URL.Query()[formKeyQuery]; ok && (len(keys) != 1 || !render.ValidFormKey(keys[0])) {
		badRequest(rw)
		return nil, false
	}
	// A hook of direct uploads (formdirecthooks.go).
	if _, ok := r.URL.Query()[uploadQuery]; ok {
		return f, checkUpload(rw, r, f, name)
	}
	limit := int64(render.FormBodyBytes)
	if f.limit > 0 {
		if _, ok := multipartBoundary(r); !ok {
			http.Error(rw, "415 unsupported media type: multipart/form-data is required", http.StatusUnsupportedMediaType)
			return nil, false
		}
		limit = f.limit
	} else {
		media, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		charset, hasCharset := params["charset"]
		if err != nil || media != "application/x-www-form-urlencoded" || len(params) > 1 || len(params) == 1 && (!hasCharset || !strings.EqualFold(charset, "utf-8")) {
			http.Error(rw, "415 unsupported media type: application/x-www-form-urlencoded is required", http.StatusUnsupportedMediaType)
			return nil, false
		}
	}
	// The body is bounded from here: the page's middleware, which runs
	// next, may read it too (r.FormValue, r.ParseMultipartForm).
	r.Body = http.MaxBytesReader(rw, r.Body, limit)
	return f, true
}

var formEndpoint = endpoint{refused: "ui: form submission refused", key: "form"}

// serveForm serves the submission r to a page whose function is page: the
// checks, unless formPost ran them, the page function (404 for a path that
// names no page), the body (413, 400), the form's function and the answer.
// For a failure of a document submission it answers nothing and returns
// the request to render the page again with, which carries the outcome:
// the page then renders with status 422.
func serveForm(rw http.ResponseWriter, r *http.Request, page func(*http.Request) templ.Component) (again *http.Request, done bool) {
	f, checked := r.Context().Value(checkedKey{}).(*form)
	named := false
	if !checked {
		// Not a page of a route tree, whose POST formPost checked: a
		// POST without _form, or to a path that names no page (the
		// not-found handler), renders as before forms, the latter with
		// its error page.
		if r.URL.Query().Get(formQuery) == "" || !namesPage(r, page) {
			return r, false
		}
		if f, checked = checkForm(rw, r); !checked {
			return nil, true
		}
		named = true
	}
	// checkForm set Cache-Control: no-store for every answer from here.
	name := r.URL.Query().Get(formQuery)
	// A middleware that parsed a multipart body itself (r.FormValue,
	// r.ParseMultipartForm) left files the server does not remove for a
	// request it passed on: they go with this answer, whatever it is.
	if parsed := r.MultipartForm; parsed != nil {
		defer func() { _ = parsed.RemoveAll() }()
	}
	// A form is submitted only behind the middleware of its package: on
	// another page it is not there.
	if err := formPlaced(r.Context(), name); err != nil {
		slog.DebugContext(r.Context(), formEndpoint.refused, formEndpoint.key, name, "reason", err.Error())
		http.NotFound(rw, r)
		return nil, true
	}
	if !named && !namesPage(r, page) {
		http.NotFound(rw, r)
		return nil, true
	}
	if _, ok := r.URL.Query()[uploadQuery]; ok {
		serveDirect(rw, r, f, name)
		return nil, true
	}
	// The default destination, the page's own URL, is the visitor's: one no
	// destination can hold is refused before the body is read or the
	// function runs, as a redirect rule refuses it, unlogged.
	back := withoutForm(r.URL)
	if len(back) > render.MaxDestination {
		http.Error(rw, "414 URI Too Long", http.StatusRequestURITooLong)
		return nil, true
	}
	values, cleanup, err := decodeBody(r, f)
	if err != nil {
		if _, tooBig := errors.AsType[*http.MaxBytesError](err); tooBig || errors.Is(err, render.ErrFormTooLarge) {
			http.Error(rw, "413 request body too large", http.StatusRequestEntityTooLarge)
			return nil, true
		}
		badRequest(rw)
		return nil, true
	}
	// Whatever the decoding stored goes when the answer is written, or
	// before the page renders again for a failure, whatever the function
	// did.
	defer cleanup()
	runtime := r.Header.Get(requestHeader) == "1"
	// The shards and resources a submission in place carries
	// (singleflight.go, resourceride.go), checked before anything else of
	// the submission; a document submission's are dropped. Resources ride
	// on a route tree's page only, whose request as it entered the page's
	// middleware formPost kept: around a page mounted by hand the
	// application's own middleware may have stored what the resource's
	// endpoint would not see.
	var riders []rider
	var reads []resourceRead
	if runtime {
		if riders, reads, err = formAllRiders(values.Shards, values.Resources, f.refreshes()); err != nil {
			badRequest(rw)
			return nil, true
		}
	}
	in, _ := r.Context().Value(formEnteredKey{}).(*http.Request)
	openStored(values, f, tokenScope(name, r.URL.Query().Get(formKeyQuery)))
	if runtime {
		flashAsEvent(r)
	}
	errs := values.Errors
	var shown reflect.Value // the input of an Again
	cx := &Cx{ctx: r.Context(), request: r, form: true}
	if len(errs) == 0 {
		// A panic is a 500, a redirect wins over a failure and over the
		// error returned, as for procedures.
		panicked, err := runForm(cx, f, values)
		var ok bool
		switch {
		case panicked:
		case cx.redirected || err == nil && cx.failure == nil:
			to := cx.redirect
			if !cx.redirected {
				to = back
			}
			// The events reach a submission of the runtime, after its
			// destination is shown or at once after a stay; a document
			// submission loads a page, which nothing dispatches them on,
			// so they are dropped. A shard to refresh reaches the stay
			// answer of the runtime only: a redirect's destination, and the
			// page a document submission loads, render anew.
			emitted := cx.emits
			if !runtime {
				emitted.events = nil
			}
			if !writeEmits(rw, r, emitted, formEndpoint, name) {
				return nil, true
			}
			if cx.stay && runtime {
				writeRefresh(rw.Header(), cx)
				rw.Header().Set(stayHeader, stayValue(cx.keep))
				entries := renderInline(r, cx, riders, formEndpoint, name)
				items, gens := rideResources(r, in, cx, reads)
				if entries != nil || items != nil {
					writeEnvelope(rw, shardsAnswer{Shards: entries, Resources: items, Live: gens})
					return nil, true
				}
				rw.WriteHeader(http.StatusNoContent)
				return nil, true
			}
			answerFormSuccess(rw, r, to, runtime, name)
			return nil, true
		case cx.failure != nil:
			// A status outside 400 to 599 is no chosen status: a 500,
			// logged, as for a procedure.
			if status, chosen := errors.AsType[failStatus](cx.failure); chosen {
				answerFailure(rw, int(status))
				return nil, true
			}
			err = cx.failure
		default:
			errs, shown, ok = fieldErrors(err, f)
		}
		if !ok {
			formEndpoint.failed(rw, r, name, err)
			return nil, true
		}
	}
	if runtime {
		// The runtime keeps the page as it is: an Again alone changes
		// nothing there, which a page that meant its buttons to post
		// (formmethod="post") or to act in place should know, once per form:
		// any visitor can send such a submission, as often as they like.
		if shown.IsValid() && len(errs) == 0 && !f.againWarned.Swap(true) {
			slog.WarnContext(r.Context(), "ui: form shown again to a submission in place, which shows nothing: give its buttons formmethod=\"post\", or handle them in place", formEndpoint.key, name)
		}
		writeFieldErrors(rw, errs)
		return nil, true
	}
	// The files are gone when the page renders: f.Values gives none, of
	// the decoded input or of the one an Again gave, stored ones included;
	// nor a sensitive field (Sensitive).
	input := values.Input
	if shown.IsValid() {
		input = shown
	}
	outcome := &render.FormOutcome{Name: name, Key: r.URL.Query().Get(formKeyQuery), Input: render.Shown(input, f.fields), Errors: errs}
	// The controls show what was sent (Field), unless an Again replaced it.
	if !shown.IsValid() {
		outcome.Texts = values.Texts
	}
	return r.WithContext(render.WithFormOutcome(r.Context(), outcome)), false
}

// badRequest answers 400; the reason may hold what the visitor sent and
// stays out.
func badRequest(rw http.ResponseWriter) {
	http.Error(rw, "400 bad request", http.StatusBadRequest)
}

// writeFieldErrors answers 422 with the field errors errs, as the runtime
// reads them: {"errors": {FIELD: MESSAGE}}.
func writeFieldErrors(rw http.ResponseWriter, errs map[string]string) {
	body, _ := json.Marshal(map[string]map[string]string{"errors": errs}, json.Deterministic(true)) // strings only: cannot fail
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(http.StatusUnprocessableEntity)
	_, _ = rw.Write(body) // the client went away; nothing to do
}

// runForm calls the form's function and turns a panic into an error that
// holds the stack, reporting it as panicked.
func runForm(cx *Cx, f *form, values render.FormValues) (panicked bool, err error) {
	panicked = true // until the function returns
	defer recoverPanic(&err)
	err = f.run(cx, values.Input)
	return false, err
}

// namesPage reports whether page names a page for r: its function returns
// a component other than NoPage. A panic of the function names none, but a
// resource's read that stops it (a guard that redirects, a chosen status)
// does: the function got as far as reading the page's data; except a 404,
// which says that data, and so the page, is not there.
func namesPage(r *http.Request, page func(*http.Request) templ.Component) (ok bool) {
	rc := &render.Context{}
	defer func() {
		if v := recover(); v != nil {
			if v == http.ErrAbortHandler {
				panic(v)
			}
			_, stopped := v.(stopRender)
			ok = stopped && !(rc.Outcome.Failed && rc.Outcome.Status == http.StatusNotFound)
		}
	}()
	rc.Request = r.WithContext(render.With(r.Context(), rc))
	c := page(rc.Request)
	return c != nil && c != noPage && c != skipped
}

// answerFormSuccess answers a submission whose function succeeded with the
// redirect to to, as a 204 redirect answer for the runtime and a 303 for a
// document. A destination the rule refuses, the empty one of
// cx.Redirect("") included, is a 500, logged; one refused for its length
// alone a 414, unlogged.
func answerFormSuccess(rw http.ResponseWriter, r *http.Request, to string, runtime bool, name string) {
	if tooLong(to) {
		http.Error(rw, "414 URI Too Long", http.StatusRequestURITooLong)
		return
	}
	if !redirectAllowed(to) {
		logFailure(r, Failure{Kind: formEndpoint.key, Name: name, Status: http.StatusInternalServerError, Err: fmt.Errorf("ui: redirect destination %q refused", to)},
			"ui: redirect destination refused", "method", r.Method, "path", r.URL.Path, "destination", to, formEndpoint.key, name)
		http.Error(rw, "500 internal server error", http.StatusInternalServerError)
		return
	}
	if runtime {
		writeRedirectAnswer(rw, to, "")
		return
	}
	rw.Header().Set("Location", to)
	rw.WriteHeader(http.StatusSeeOther)
}

// withoutForm returns the path and query of u without its _form
// parameters, the rest kept as written but for what the destination rule
// refuses, percent-encoded as escapeQuery does: a browser sends a
// backslash of the query raw.
func withoutForm(u *url.URL) string {
	kept := render.WithoutFormQuery(u.RawQuery)
	out := u.EscapedPath()
	if len(kept) > 0 {
		out += "?" + escapeQuery(strings.Join(kept, "&"))
	}
	return out
}

// formStatus is the status of a page render that shows the failed
// submission in ctx: 422, else 200.
func formStatus(ctx context.Context) int {
	if render.HasFormOutcome(ctx) {
		return http.StatusUnprocessableEntity
	}
	return http.StatusOK
}
