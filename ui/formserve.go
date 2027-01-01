package ui

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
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

// formPost returns h behind screen, for the POST of a page of a route
// tree: the checks run before the page's middleware, so it never sees a
// forged submission or data request. Any other POST, a page data request
// the page does not serve included (isData), gets 405 once the page's
// middleware handed it on, as a path that names no page gets its 404.
func formPost(h http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r = screen(rw, r); r == nil {
			return
		}
		_, data := r.Context().Value(dataKey{}).(*http.Request)
		_, answered := r.Context().Value(answerKey{}).(routeAnswerOf) // the route handler's own answer, as the 308 of the other form
		if _, form := r.Context().Value(checkedKey{}).(*form); !form && !(data && isData(r)) && !answered {
			r = routeAnswer(r, http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { methodNotAllowed(rw, r, "GET, HEAD") }))
		}
		h.ServeHTTP(rw, r)
	})
}

// screenedKey is the key of the request context that marks a request
// screen passed.
type screenedKey struct{}

// screen runs the checks of a POST to a route tree's URL that read no
// application code, before any middleware, alike at a page (formPost), at
// a path that names no page and at an endpoint behind middleware (behind),
// so that what they answer tells none of them from another: a route tree
// reserves the query words _form and _upload and the header
// X-Templstack-Data on all its addresses. checkData's for a page data
// request, once the tree serves one anywhere (dataScreened), checkForm's
// for a form submission or an upload hook, a POST that carries _form or
// _upload. It returns r with what passed in
// its context, or nil once it answered; another request passes unchanged.
func screen(rw http.ResponseWriter, r *http.Request) *http.Request {
	r = r.WithContext(context.WithValue(r.Context(), screenedKey{}, true))
	switch {
	case r.Method != http.MethodPost:
		return r
	case dataScreened(r):
		if !checkData(rw, r) {
			return nil
		}
		return r.WithContext(context.WithValue(r.Context(), dataKey{}, entered(r)))
	case r.URL.Query().Get(formQuery) == "" && !r.URL.Query().Has(uploadQuery):
		return r
	}
	f, ok := checkForm(rw, r)
	if !ok {
		return nil
	}
	ctx := context.WithValue(r.Context(), checkedKey{}, f)
	if kept, ok := r.Body.(*keptBody); ok {
		// Found again behind a body the page's middleware wrapped.
		ctx = context.WithValue(ctx, keptKey{}, kept)
	}
	if f.refreshes().resources != nil {
		// The request its riding reads are built from (resourceride.go).
		ctx = context.WithValue(ctx, formEnteredKey{}, entered(r))
	}
	return r.WithContext(ctx)
}

// checkForm answers a POST with _form that is no acceptable form
// submission and reports whether r passed: 403 for a request from
// another site or origin (as procedures: no token and no custom header
// needed, so a form without JavaScript passes), 412 for a submission of the
// runtime from a page of another build (refuseStale), 400 for a _key that
// is empty, repeated or no key of an instance, 415 for a body neither
// URL-encoded UTF-8 nor multipart/form-data; only then 404 when _form names
// no form, so the checks before it tell no name. A submission that passes
// has its body bounded by the form's limit, or FormBodyBytes for a body of
// a type the form does not take, which serveForm answers 415 after the
// page's middleware (formBodyType). A hook request of direct uploads
// (_upload) gets checkUpload's checks instead of the body type's, and 404
// for a form without Direct.
func checkForm(rw http.ResponseWriter, r *http.Request) (*form, bool) {
	if !checkFormRequest(rw, r) {
		return nil, false
	}
	return findForm(rw, r)
}

// checkFormRequest is the part of checkForm that reads no declaration, so
// it tells no name, and reports whether r passed.
func checkFormRequest(rw http.ResponseWriter, r *http.Request) bool {
	query := r.URL.Query()
	name := query.Get(formQuery)
	rw.Header().Set("Cache-Control", "no-store")
	if refuseCrossSite(rw, r, crossOrigin, false, formEndpoint, name) {
		return false
	}
	// A submission of the runtime carries its page's build: another build
	// is 412, before anything is read or run (add-build-check). A document
	// submission carries none and is served as it is.
	if r.Header.Get(requestHeader) == "1" && refuseStale(rw, r) {
		return false
	}
	if keys, ok := query[formKeyQuery]; ok && (len(keys) != 1 || !render.ValidFormKey(keys[0])) {
		badRequest(rw, r)
		return false
	}
	// A hook of direct uploads (formdirecthooks.go).
	_, hook := query[uploadQuery]
	_, multipart := multipartBoundary(r)
	switch {
	case hook:
		if !checkUpload(rw, r, name) {
			return false
		}
	case !multipart && !urlEncoded(r):
		answerError(rw, r, "415 unsupported media type: application/x-www-form-urlencoded or multipart/form-data is required", http.StatusUnsupportedMediaType)
		return false
	}
	return true
}

// findForm is the part of checkForm after checkFormRequest: the form _form
// names, or 404, also for a form with an action at another path (postedAt),
// and the body's bound.
func findForm(rw http.ResponseWriter, r *http.Request) (*form, bool) {
	query := r.URL.Query()
	name := query.Get(formQuery)
	_, hook := query[uploadQuery]
	_, multipart := multipartBoundary(r)
	f := lookupForm(name)
	if f == nil || !servedHere(r.Context(), formEndpoint.key, name) || hook && f.direct == nil || !f.postedAt(r, name) {
		answerNotFound(rw, r)
		return nil, false
	}
	if hook {
		return f, true
	}
	// The body is bounded from here: the page's middleware, which runs
	// next, may read it too (r.FormValue, r.ParseMultipartForm). The form's
	// own body type is answered after it (formBodyType), so a guard answers
	// first; a body of another type gets the smaller bound.
	limit := int64(render.FormBodyBytes)
	if f.limit > 0 && multipart {
		limit = f.limit
	}
	r.Body = http.MaxBytesReader(rw, r.Body, limit)
	if f.limit == 0 && !multipart {
		r.Body = &keptBody{ReadCloser: r.Body}
	}
	return f, true
}

// keptBody is the bounded body of a URL-encoded submission on its way to
// the form: it keeps what is read from it, at most the bound, so that the
// form decodes the body the visitor sent (decodeBody) also when the page's
// middleware read it first (r.FormValue, r.ParseForm, the bytes), through
// a reader of its own too: the request's context holds it (keptKey).
type keptBody struct {
	io.ReadCloser
	read []byte
}

// keptKey is the key of the request context that holds the keptBody of a
// submission screen passed.
type keptKey struct{}

// sent returns the body as the visitor sent it: what was read of it, then
// the rest.
func (b *keptBody) sent() io.Reader {
	return io.MultiReader(bytes.NewReader(b.read), b.ReadCloser)
}

func (b *keptBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	b.read = append(b.read, p[:n]...)
	return n, err
}

// formBodyType answers 415 to the submission r to f whose body is not of
// the type f takes, multipart/form-data for a form with a file field and
// URL-encoded UTF-8 for another, and reports whether it is.
func formBodyType(rw http.ResponseWriter, r *http.Request, f *form) bool {
	_, multipart := multipartBoundary(r)
	switch {
	case f.limit > 0 && !multipart:
		answerError(rw, r, "415 unsupported media type: multipart/form-data is required", http.StatusUnsupportedMediaType)
		return false
	case f.limit == 0 && !urlEncoded(r):
		answerError(rw, r, "415 unsupported media type: application/x-www-form-urlencoded is required", http.StatusUnsupportedMediaType)
		return false
	}
	return true
}

// urlEncoded reports whether the body of r is URL-encoded UTF-8:
// application/x-www-form-urlencoded with no parameter but charset=utf-8.
func urlEncoded(r *http.Request) bool {
	media, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	charset, hasCharset := params["charset"]
	return err == nil && media == "application/x-www-form-urlencoded" && (len(params) == 0 || len(params) == 1 && hasCharset && strings.EqualFold(charset, "utf-8"))
}

var formEndpoint = endpoint{refused: "ui: form submission refused", key: "form"}

// serveForm serves the submission r to a page whose function is page: the
// checks, unless formPost ran them, the page function (404 for a path that
// names no page), the visitor of the page it came from (412,
// refuseVisitor), the body's type (415), the body (413, 400), the form's function and the answer.
// For a failure of a document submission it answers nothing and returns
// the request to render the page again with, which carries the outcome:
// the page then renders with status 422.
func serveForm(rw http.ResponseWriter, r *http.Request, page func(*http.Request) templ.Component) (again *http.Request, done bool) {
	f, checked := r.Context().Value(checkedKey{}).(*form)
	query := r.URL.Query()
	named := false
	if !checked {
		// Not a page of a route tree, whose POST formPost checked: a
		// POST without _form, or to a path that names no page (the
		// not-found handler), renders as before forms, the latter with
		// its error page. The checks that read no declaration come before
		// the page function, which namesPage runs.
		if query.Get(formQuery) == "" {
			return r, false
		}
		if !checkFormRequest(rw, r) {
			return nil, true
		}
		if !namesPage(r, page) {
			return r, false
		}
		if f, checked = findForm(rw, r); !checked {
			return nil, true
		}
		named = true
	}
	// checkForm set Cache-Control: no-store for every answer from here.
	name, key := query.Get(formQuery), query.Get(formKeyQuery)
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
		answerNotFound(rw, r)
		return nil, true
	}
	if !named && !namesPage(r, page) {
		return r, false // the 404 page, as for the path's GET
	}
	// An abort changes nothing of the visitor it runs for: it frees the
	// upload a token the server sealed names, which the page that began it
	// holds. Refused, the upload would stay in the store.
	if query.Get(uploadQuery) == "abort" {
		markVisitor(rw, r, formEndpoint, name)
	} else if refuseVisitor(rw, r, formEndpoint, name) {
		return nil, true
	}
	if query.Has(uploadQuery) {
		serveDirect(rw, r, f, name)
		return nil, true
	}
	if !formBodyType(rw, r, f) {
		return nil, true
	}
	// The default destination, the page's own URL, is the visitor's: one no
	// destination can hold is refused before the body is read or the
	// function runs, as a redirect rule refuses it, unlogged: 414 for its
	// length, 400 for one a browser would take to another origin
	// (leavesOrigin) and for a request line in absolute form without a
	// path (POST http://host?_form=NAME), which only a page served without
	// a mux gets. A page without a path otherwise, as behind
	// http.StripPrefix, is served: its default destination alone is
	// refused, after the function (answerFormSuccess). The action of a form
	// on a page whose URL is that long leaves the URL out and says so
	// (_long): it is answered 414 here too.
	back := withoutForm(r.URL)
	if len(back) > render.MaxDestination || query.Has(render.FormLongQuery) {
		answerError(rw, r, "414 URI Too Long", http.StatusRequestURITooLong)
		return nil, true
	}
	if leavesOrigin(back) || r.URL.Path == "" && r.URL.Host != "" {
		badRequest(rw, r)
		return nil, true
	}
	values, cleanup, err := decodeBody(r, f)
	if err != nil {
		if _, tooBig := errors.AsType[*http.MaxBytesError](err); tooBig || errors.Is(err, render.ErrFormTooLarge) {
			// The application's text, plain, of the whole form's problem.
			cx := &Cx{ctx: r.Context(), request: r, form: true}
			answerError(rw, r, wordProblem(cx, "", render.FormTooLarge, http.StatusRequestEntityTooLarge), http.StatusRequestEntityTooLarge)
			return nil, true
		}
		if errors.Is(err, errBodyRead) {
			logFailure(r, Failure{Kind: formEndpoint.key, Name: name, Status: http.StatusBadRequest}, bodyReadMessage, "method", r.Method, "path", r.URL.Path, formEndpoint.key, name)
		}
		badRequest(rw, r)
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
			badRequest(rw, r)
			return nil, true
		}
	}
	in, _ := r.Context().Value(formEnteredKey{}).(*http.Request)
	openStored(values, f, tokenScope(name, key))
	if runtime {
		flashAsEvent(r)
	}
	cx := &Cx{ctx: r.Context(), request: r, form: true}
	errs := wordProblems(cx, values.Problems)
	var shown reflect.Value // the input of an Again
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
				answerFailure(rw, r, int(status))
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
	// The files are gone when the page renders: f.Values gives none, of
	// the decoded input or of the one an Again gave, stored ones included;
	// nor a sensitive field (Sensitive).
	input := values.Input
	if shown.IsValid() {
		input = shown
	}
	outcome := &render.FormOutcome{Name: name, Key: key, Input: render.Shown(input, f.fields), Errors: errs}
	// The controls show what was sent (Field); after an Again, the value
	// of each field sent, zero included.
	if !shown.IsValid() {
		outcome.Texts = values.Texts
	} else {
		outcome.Sent = map[string]bool{}
		for path := range values.Texts {
			outcome.Sent[path] = true
		}
	}
	if err := outcome.CheckText(); err != nil {
		formEndpoint.failed(rw, r, name, err)
		return nil, true
	}
	if runtime {
		// The runtime keeps the page as it is: an Again alone changes there
		// only what the browser renders from the values, which a page that meant its buttons to post
		// (formmethod="post") or to act in place should know. Development
		// tells its author, once per form.
		if render.Dev && shown.IsValid() && len(errs) == 0 && !f.againWarned.Swap(true) {
			slog.WarnContext(r.Context(), "ui: form shown again to a submission in place, where only what the browser renders from f.Values and f.Field shows the new input: if the server writes the controls, give the buttons formmethod=\"post\", or handle them in place", formEndpoint.key, name)
		}
		var member []jsontext.Value
		if valuesAsked(r.Header.Get(valuesHeader), outcome) {
			member = outcome.Member()
		}
		if err := writeFieldErrors(rw, r, errs, member); err != nil {
			formEndpoint.failed(rw, r, name, err)
		}
		return nil, true
	}
	return r.WithContext(render.WithFormOutcome(r.Context(), outcome)), false
}

// badRequest answers 400; the reason may hold what the visitor sent and
// stays out.
func badRequest(rw http.ResponseWriter, r *http.Request) {
	answerError(rw, r, "400 bad request", http.StatusBadRequest)
}

// writeFieldErrors answers 422 with the field errors errs, as the runtime
// reads them: {"errors": {FIELD: MESSAGE}}, and with outcome, unless empty,
// as member o (render.FormOutcome.Member). It writes nothing and returns the
// error of errs that cannot travel (render.FormOutcome.CheckText), which the
// caller answers and reports.
func writeFieldErrors(rw http.ResponseWriter, r *http.Request, errs map[string]string, outcome []jsontext.Value) error {
	if err := (&render.FormOutcome{Errors: errs}).CheckText(); err != nil {
		return err
	}
	body, err := json.Marshal(struct {
		Errors  map[string]string `json:"errors"`
		Outcome []jsontext.Value  `json:"o,omitempty"`
	}{errs, outcome}, json.Deterministic(true))
	if err != nil {
		return err
	}
	rw.Header().Set("Content-Type", "application/json")
	markFailure(rw, r)
	rw.WriteHeader(http.StatusUnprocessableEntity)
	_, _ = rw.Write(body) // the client went away; nothing to do
	return nil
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
		answerError(rw, r, "414 URI Too Long", http.StatusRequestURITooLong)
		return
	}
	if !redirectAllowed(to) {
		logFailure(r, Failure{Kind: formEndpoint.key, Name: name, Status: http.StatusInternalServerError, Err: fmt.Errorf("ui: redirect destination %q refused", to)},
			"ui: redirect destination refused", "method", r.Method, "path", r.URL.Path, "destination", to, formEndpoint.key, name)
		answerError(rw, r, "500 internal server error", http.StatusInternalServerError)
		return
	}
	if runtime {
		writeRedirectAnswer(rw, to, "")
		return
	}
	rw.Header().Set("Location", to)
	rw.WriteHeader(http.StatusSeeOther)
}

// withoutForm returns the path and query of u without the framework's
// parameters (render.WithoutFormQuery), the rest kept as written but for what the destination rule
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

// leavesOrigin reports whether a browser given to, a page's own path and
// query, as a destination would leave the page's origin: it starts with
// two slashes, a backslash counting as one (a handler without a mux does
// not clean the path), or is an absolute http or https URL, as the
// destination rule reads one (a handler that rewrote the path), which an
// origin AllowRedirect admitted would let out. An empty or relative path
// stays on the origin, one with a colon too: as a default destination the
// rule refuses it after the function, as any other it refuses.
func leavesOrigin(to string) bool {
	slash := func(i int) bool { return len(to) > i && (to[i] == '/' || to[i] == '\\') }
	if slash(0) {
		return slash(1)
	}
	form, _ := render.RedirectForm(to)
	return form == render.Absolute
}

// formStatus is the status of a page render that shows the failed
// submission in ctx: 422, else 200.
func formStatus(ctx context.Context) int {
	if render.HasFormOutcome(ctx) {
		return http.StatusUnprocessableEntity
	}
	return http.StatusOK
}
