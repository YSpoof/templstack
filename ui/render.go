package ui

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// Page returns a handler that renders the component returned by page for
// each request. The request passed to page carries the render context, so
// page may create signals from r.Context() with rx.State. The whole page is
// rendered into memory first: on success it is sent with the status the
// render asked for (200, or 404 through NotFound); on an error or a panic
// the response is 500 with none of the page, and the failure is logged. A
// render that recorded a redirect (Redirect, Moved) answers with it instead,
// whatever error it returned; a panic stays a 500. A render that failed with
// a status (Fail) answers with the plain answer of that status, without
// any of the page, and is not logged. A page rendered for GET or HEAD carries the header X-Templstack-Page with the
// program's build, the one its script element announces, which the browser
// runtime requires before it shows a page in place, and Vary:
// X-Templstack-Navigate (see Scripts). A page answered with 200 carries
// Cache-Control: private, no-cache, unless the application set a
// Cache-Control before; one with a status from 400, NotFound's included, is
// no-store whatever was set. A prefetch of the runtime that carries a flash
// cookie is answered 204 No Content without running page (Flashed). The
// runtime's navigation in place whose page rendered whole with 200 and a
// head digest other than the one the request names in X-Templstack-Head
// (none, for a page marked csr=false) is answered, after the render, 204
// No Content with X-Templstack-Page and Cache-Control: no-store, and sends
// none of the render's cookies but those of Once nor the deletion of the
// flash cookie: the runtime loads the address as a document, which shows
// the flash. Every other outcome (an error page, a failure, a redirect) is
// answered as without the header. Once
// ServerNavigation(false) turned it on, a POST with X-Templstack-Data: 1
// is a page data request: the answer holds the results of the resource
// reads its body names, and the page does not render; with
// X-Templstack-Navigate and X-Templstack-Frame beside it, a view
// navigation, answered with the page's layouts around an empty region, or
// as the page's GET navigation (viewnav.go).
func Page(page func(r *http.Request) templ.Component) http.Handler {
	return servePage(page, nil)
}

// servePage is Page with error pages. When the page fails, returns NoPage
// or fails with a status by Fail, errorPages gives the error pages to try,
// nearest first, for status 500, 404 or the chosen one; each is rendered in
// turn until one succeeds, which is sent with that status. When errorPages
// is nil or none of them renders, the answer is the plain one of the status.
// Every failure but a chosen status is logged once, and nothing is sent
// before a render succeeded.
func servePage(page func(r *http.Request) templ.Component, errorPages link.ErrorPages) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		r, report := collectFailures(r)
		defer report()
		if refuseDevHost(rw, r) || declinePrefetch(rw, r) {
			return
		}
		noteEntry(r)
		r = withMode(r, routeMode(r))
		// One that formPost passed as a data request is one here too, also
		// when ServerNavigation changed in between.
		if _, checked := r.Context().Value(dataKey{}).(*http.Request); checked || isData(r) {
			if viewNavigation(r) {
				serveViewNavigation(rw, r, page, errorPages) // viewnav.go
				return
			}
			serveData(rw, r) // pagedata.go
			return
		}
		if r.Method == http.MethodPost {
			// A form submission: answered, or the page rendered again for
			// its failure, with r carrying the outcome.
			var done bool
			if r, done = serveForm(rw, r, page); done {
				return
			}
		}
		answerPage(rw, r, page, errorPages)
	})
}

// answerPage renders page for r and answers it, as servePage describes:
// the page, its redirect, or for a failure the first of errorPages that
// renders, else the plain answer of the status.
func answerPage(rw http.ResponseWriter, r *http.Request, page func(r *http.Request) templ.Component, errorPages link.ErrorPages) {
	// One value for the header and the script element, also when a
	// registration lands during the render.
	build := currentBuild()
	// Page code cannot reach the response, so its headers are the ones it
	// is written with.
	policy := responsePolicy(rw.Header())
	r = withAnswerHeader(r, rw.Header()) // for the visitor's tag (snapshot.go)
	restore := savedRecord(r)
	out, err := renderPage(page, r, build, policy)
	// Only a page that rendered whole with 200 is replaced: an error page,
	// a failure and a redirect are answered as without the header, so a
	// page a guard refused and a path that names no page stay alike.
	if err == nil && !out.redirected && out.status == http.StatusOK && otherHead(r, out.head) {
		restore()
		answerDocument(rw, r, build)
		return
	}
	if err != nil {
		status, told := http.StatusInternalServerError, http.StatusInternalServerError
		// Read once: the error hook is told the status answered below.
		ended := r.Context().Err() != nil
		gone := ended && clientGone(r)
		if ended {
			told = endedStatus(gone)
		}
		chosen, failed := errors.AsType[failStatus](err)
		switch {
		case errors.Is(err, errNoPage):
			status = http.StatusNotFound
		case failed:
			status = int(chosen)
		default:
			logFailure(r, Failure{Kind: "page", Status: told, Err: err}, "ui: page render failed",
				"method", r.Method, "path", r.URL.Path, "error", err)
		}
		// One decision with a path that names no page (answerStatus),
		// which also names what it read in Vary.
		shown := answersPage(rw.Header(), r)
		// A render that ended with its context done failed because of it:
		// answered as a resource's read is (answerContextDone), with no
		// error page, whose render would end with the context too.
		if ended {
			renderEnded(r.Context(), told)
			answerContextDone(rw, r, gone)
			return
		}
		if shown {
			out, err = renderErrorPage(errorPages, r, status, build, policy)
		}
		if err != nil {
			answerFailure(rw, r, status)
			return
		}
	}
	writePage(rw, r, out, build)
}

// headHeader carries the head digest of the page on screen on the
// runtime's navigation in place (browser/navigateFetch.js).
const headHeader = "X-Templstack-Head"

// otherHead reports whether r, a navigation in place (IsNavigation) that
// is no prefetch, names in X-Templstack-Head a head digest of the page on
// screen other than head, the one of the page rendered for it ("" for
// none: a page marked csr=false or without a head element), which the
// runtime would load as a document. The header is the client's claim: it only makes the answer
// shorter (answerDocument), never changes what the visitor may read. A
// prefetch gets the page, which its click compares: it never consumes a
// flash (declinePrefetch).
func otherHead(r *http.Request, head string) bool {
	claim := r.Header.Get(headHeader)
	return claim != "" && claim != head && IsNavigation(r) && !runtimePrefetch(r)
}

// answerDocument answers r, a navigation in place to a page the runtime
// cannot show in place, with 204 No Content, build in X-Templstack-Page,
// Cache-Control: no-store and no body: the runtime loads the address as
// a document (browser/navigateFetch.js), whose render shows the page. It
// consumes nothing: the flash cookie r carried stays (keepFlash), also
// when a middleware or the render read it, for that render to show.
func answerDocument(rw http.ResponseWriter, r *http.Request, build string) {
	keepFlash(r)
	// A view navigation set a page's before its reads (viewnav.go): the
	// short answer has the same headers on every path.
	rw.Header().Del("Content-Type")
	rw.Header().Del("Content-Length")
	rw.Header().Set(pageHeader, build)
	rw.Header().Set("Cache-Control", "no-store")
	rw.WriteHeader(http.StatusNoContent)
}

// savedRecord returns what restores the cookies and the flash state of the
// request record of r to what they are now (render.Request.Reset): the
// answer of a render that is not sent sends none of the render's.
func savedRecord(r *http.Request) func() {
	rec := render.RequestFrom(r.Context())
	if rec == nil {
		return func() {}
	}
	saved := rec.Cookies()
	return func() { rec.Reset(saved) }
}

// writePage answers r with out, a page rendered for it that announces
// build: its redirect, or its HTML with its status.
func writePage(rw http.ResponseWriter, r *http.Request, out rendered, build string) {
	sessionCache(rw.Header(), r)
	if out.redirected {
		answerPageRedirect(rw, r, out.to, out.status, build)
		return
	}
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	if isGetOrHead(r) {
		rw.Header().Set(pageHeader, build)
		// Scripts varies by it.
		rw.Header().Add("Vary", navigateHeader)
	}
	privateCache(rw.Header())
	if out.status >= 400 { // an error page, NotFound's, or the page around a refused form
		markFailure(rw, r)
	}
	rw.WriteHeader(out.status)
	_, _ = rw.Write(out.html) // the client went away; nothing to do
}

// rendered is a page that rendered: its HTML and status, or, when
// redirected, the redirect to to its render recorded, with the redirect's
// status; head and frame are its head and frame digests, "" for none, and
// visitor the attribute of the visitor's tag its script element wrote
// (visitorTagAttribute).
type rendered struct {
	html                 []byte
	status               int
	redirected           bool
	to                   string
	head, frame, visitor string
}

// privateCache sets Cache-Control: private, no-cache on a page response
// that carries no Cache-Control: a page is one visitor's render, with its
// token, which no shared cache may store. A Cache-Control the application
// set before, as in a handler around the page's, stays.
func privateCache(h http.Header) {
	if len(h.Values("Cache-Control")) == 0 {
		h.Set("Cache-Control", "private, no-cache")
	}
}

// errorPageKey marks the context of an error page's render
// (renderErrorPage): the render is not of its route's page, so it carries
// nothing of the route's view (render.Context.RouteView: the descriptors of
// the forms the view reaches, its development record).
type errorPageKey struct{}

// errNoPage is what renderPage returns for a page function that returned
// NoPage.
var errNoPage = errors.New("ui: the path names no page")

// renderErrorPage renders the first of the error pages that renders, with
// status unless it redirected, and logs each one that fails but by a chosen
// status (Fail). A page that is
// nil, because its layouts cannot take the path's parameters, is passed
// over. None is tried once the request's context is done: nobody reads it.
func renderErrorPage(errorPages link.ErrorPages, r *http.Request, status int, build, policy string) (rendered, error) {
	if errorPages == nil || r.Context().Err() != nil {
		return rendered{}, errNoPage
	}
	// An error page is a page of its own, with the runtime, and not its
	// route's page: nothing of the route's view goes with it.
	r = withMode(r, "")
	r = r.WithContext(context.WithValue(r.Context(), errorPageKey{}, true))
	for _, errorPage := range errorPages(r, status) {
		out, err := renderPage(func(*http.Request) templ.Component {
			c := errorPage()
			if c == nil {
				return skipped
			}
			return c
		}, r, build, policy)
		if errors.Is(err, errSkipped) {
			continue
		}
		// An error page that failed by Fail is passed over, the status
		// of the request kept, without a log line: a guard in a layout
		// around it chose that.
		if _, failed := errors.AsType[failStatus](err); failed {
			continue
		}
		if err != nil {
			logFailure(r, Failure{Kind: "error page", Status: status, Err: err}, "ui: error page render failed",
				"method", r.Method, "path", r.URL.Path, "status", status, "error", err)
			continue
		}
		if !out.redirected {
			out.status = status
		}
		return out, nil
	}
	return rendered{}, errNoPage
}

// renderPage renders the page for r into memory, so that nothing is sent
// before the whole page has rendered, and turns a panic into an error. The
// script element announces build; the head digest holds policy, as
// responsePolicy writes it. A redirect the render recorded wins over the
// status and over the error the render returned, but not over a panic; a
// failure the render recorded (Fail) is returned as the error failure
// gives, also over the error the render returned.
func renderPage(page func(r *http.Request) templ.Component, r *http.Request, build, policy string) (out rendered, err error) {
	defer dropCookies(r, &err)()
	defer recoverPanic(&err)
	mode := pageMode(r.Context())
	rc := &render.Context{BrowserView: mode == link.SSROff}
	if r.Context().Value(errorPageKey{}) == nil {
		rc.RouteView = routeView(r)
	}
	rc.KeepTable()
	keepViewGens(rc, r) // viewnav.go
	base := r.Context()
	if emptyRegion(r, mode) {
		// The frame document's render with no reads (PageRegion): the layouts
		// around an empty region, which the runtime fills (pagemode.go).
		base = context.WithValue(base, viewSlotKey{}, []render.ResourceRead(nil))
	}
	ctx, hs := withHead(withBuild(render.With(base, rc), build))
	ctx, links := withCodeLinks(ctx)
	// The request that page and ui.Request see carries the render context.
	rc.Request = r.WithContext(ctx)
	var buf bytes.Buffer
	tag := ""
	// A resource read in the page function or the render may stop it, with
	// an outcome to answer (stoppable).
	err = stoppable(func() error {
		switch component := page(rc.Request); component {
		case nil:
			return errors.New("ui: the page function returned no component")
		case noPage:
			return errNoPage
		case skipped:
			return errSkipped
		default:
			// The visitor the page names (by the middleware or the page
			// function) decides what its frame digest leaves out; the
			// script element must name the same one.
			tag = visitorTag(ctx)
			rc.NamedVisitor = namesVisitor(tag)
			return component.Render(ctx, &buf)
		}
	})
	warnVisitor(rc, rc.Request) // snapshot.go
	if rc.Outcome.Failed {
		return rendered{}, failure("ui.Fail", rc.Outcome.Status)
	}
	if rc.Outcome.Ended() {
		return rendered{status: rc.Outcome.Status, redirected: true, to: rc.Outcome.Redirect}, nil
	}
	if err != nil {
		return rendered{}, err
	}
	rc.WithholdPasswords(buf.Bytes())
	// The frame before the table: the layouts' entries count on their own
	// (render.FrameTable), the region's not at all.
	table := rc.FrameTable()
	hs.frame = frameDigest(buf.Bytes(), hs, table, rc.Cuts(), rc.Token(), templ.GetNonce(ctx))
	if rc.NamedVisitor && hs.visitor != ` data-templstack-visitor="`+tag+`"` {
		hs.frame = "" // the visitor changed before the script element named it
	}
	hs.flashed = flashShown(ctx)
	if render.Dev && hs.frame != "" {
		hs.parts = frameParts(buf.Bytes(), hs, table, rc.Cuts(), rc.Token(), templ.GetNonce(ctx))
	}
	html := buf.Bytes()
	if !noRuntime(ctx) {
		warnUnshown(rc, html)
		html = render.PlaceTable(html, rc.SignalTable())
		if err := rc.TableError(); err != nil {
			return rendered{}, err
		}
	}
	html, err = finishHead(html, hs, rc, policy)
	if err != nil {
		return rendered{}, err
	}
	return rendered{html: placeCodeLinks(html, links, rc), status: cmp.Or(rc.Status, formStatus(ctx)), head: hs.digest, frame: hs.frame, visitor: hs.visitor}, nil
}

// NotFound returns a component that renders c and makes the page's response
// status 404, which no cache stores (Page). A nil c renders nothing and still
// sets the status.
func NotFound(c templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		render.Must(ctx, "ui.NotFound").Status = http.StatusNotFound
		if c == nil {
			return nil
		}
		return c.Render(ctx, w)
	})
}

// Wrap returns a component that renders outer with inner as its children,
// which outer places with { children... }. The generated route handler puts
// a page inside its layouts with it.
func Wrap(outer, inner templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return outer.Render(templ.WithChildren(ctx, inner), w)
	})
}

// Scripts returns the script element that loads the browser runtime, after
// a modulepreload link for each module the runtime loads at start, among
// them the code modules of the sections behind middleware whose code the
// page uses (see Assets) and, on a page marked ssr=false, its view's
// module, so the browser asks for them all while it reads the page. Put it in the head of
// the document. In a page render it announces the render's
// token, the program's build, which the page's X-Templstack-Page header repeats,
// and the digest of the page's head, which has to be equal on two pages for
// the browser to show one in place of the other; on a page with a page
// region (PageRegion), the digest of its frame, which has to be equal for
// the browser to replace only the region; in development mode also
// the process's identity; under ServiceWorker, data-templstack-worker, which
// makes the runtime register the worker; with a session (or a name
// SnapshotVisitor gave), data-templstack-visitor, the visitor's tag the
// runtime keeps snapshots under; data-templstack-exprs and
// data-templstack-pages, the names of exprs.js and pages.js by their
// content (see Assets), which the runtime loads and the links preload,
// when the handler serving the page serves those files (not for a ui.Page
// mounted outside a route tree's handler in a program with trees, which
// loads the plain names). With a nonce in the context
// (templ.WithNonce) the element and the links carry it, for a content
// security policy with nonces:
//
//	<link rel="modulepreload" href="/_templstack/runtime-HASH/expr.js" nonce="N">...
//	<script src="/_templstack/runtime-HASH/recover.js" defer nonce="N"></script>
//	<script type="module" src="/_templstack/runtime-HASH/runtime.js" nonce="N" data-templstack-token="T" data-templstack-build="B" data-templstack-head="D" data-templstack-exprs="exprs-X.js" data-templstack-pages="pages-Y.js"></script>
//
// HASH names the runtime's modules (see Assets), the same in every mode.
// recover.js reloads the page once when the runtime fails to load
// (recoverScript). The links and it are left out of the answer to a
// navigation in place (a request with X-Templstack-Navigate: 1), whose
// runtime loaded the modules already;
// the rest of the page, the head digest included, is the same. In the
// render of a page marked csr=false it writes nothing, so the page carries
// no head or frame attribute either: the runtime's navigation to it is
// answered 204 No Content after the render (Page), and loads it as a
// document.
//
// A render writes it once: a second call in the same page render, as a
// layout-less Go page's own call inside the framework's document, writes
// nothing (firstCall).
func Scripts() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if !firstCall(ctx, func(hs *headState) *bool { return &hs.scripts }) {
			return nil
		}
		return writeScripts(ctx, w)
	})
}

// writeScripts writes what Scripts writes.
func writeScripts(ctx context.Context, w io.Writer) error {
	if noRuntime(ctx) {
		return nil // a csr=false page: no runtime at all
	}
	// In development mode the attribute holds the identity of the build
	// that rendered the page: the runtime reloads when the event stream
	// (see Assets) names another one, also when the first message it
	// receives already comes from a restarted process.
	dev := ""
	if render.Dev {
		dev = ` data-templstack-dev="` + templ.EscapeString(buildID) + `"`
	}
	nonce := nonceAttribute(ctx)
	exprs, pages, named := generatedNames(ctx)
	names := ""
	if named {
		names = ` data-templstack-exprs="` + exprs + `" data-templstack-pages="` + pages + `"`
	}
	links := ""
	if !navigating(ctx) {
		links = preloadLinks(nonce) + generatedLinks(exprs, pages, nonce) + viewLink(ctx, nonce) + codeLinksMark(ctx, nonce) + recoverScript(ctx, nonce)
	}
	_, err := io.WriteString(w, links+runtimeScriptStart()+nonce+render.TokenAttribute(ctx)+buildAttribute(ctx)+headAttribute(ctx)+dev+timeCapAttribute()+workerAttribute(ctx)+visitorAttribute(ctx)+names+`></script>`)
	return err
}

// firstCall reports whether the page render of ctx has not written the
// part that written selects of its head state yet, and records that it
// has: the first call of ui.Scripts or ui.Styles in a render writes, a
// second writes nothing. A render without a head state, outside a page's
// handler, writes every call.
func firstCall(ctx context.Context, written func(*headState) *bool) bool {
	hs, ok := ctx.Value(headKey{}).(*headState)
	if !ok {
		return true
	}
	done := written(hs)
	if *done {
		return false
	}
	*done = true
	return true
}

// generatedNames returns the names under which a page rendered in ctx
// loads exprs.js and pages.js in the runtime directory, and whether they
// are content names (contentName): in a render for a request of a tree's
// handler, or of any handler in a program without trees, where the handler
// that serves the page serves the files under those names; else the plain
// names, which every handler serves revalidated (a render without a
// request, a ui.Page mounted outside the tree's handler).
func generatedNames(ctx context.Context) (exprs, pages string, named bool) {
	if !treeRender(ctx) || (treeOf(ctx) == nil && trees.has()) {
		return "exprs.js", "pages.js", false
	}
	return contentName("exprs", exprsFor(ctx)), contentName("pages", pagesFor(ctx)), true
}

// generatedLinks returns the modulepreload links of exprs and pages in the
// runtime directory, the addresses the runtime imports them at, each with
// nonce, the attribute or "".
func generatedLinks(exprs, pages, nonce string) string {
	return modulePreload(exprs, nonce) + modulePreload(pages, nonce)
}

// recoverScript returns the element of recover.js
// (render.RecoverScriptPrefix), which Scripts writes right before the
// runtime's: when a module of the runtime's static graph fails to fetch (a
// network change while the page loads), the browser fires error on the
// runtime's element and runs none of the runtime, and the script reloads
// the page once (browser/recover.js). It is a file in the runtime
// directory, content-named and immutable, with nonce, as an inline script
// would need a nonce source or 'unsafe-inline'; it is not preloaded: one
// small file, cached for a year. It is deferred, so it does not delay the
// page: a module script is deferred too, and the browser runs both in
// document order after parsing, firing the module's error in its turn,
// after the listener is in place, also when the module failed while the
// document was still parsed (checked in Chrome: browser/e2e,
// TestRuntimeLoadRecovery). It is left out of the answer to a request that
// is not GET or HEAD (a form's submission answered with a page), whose
// reload would send the request again, and so the head digest leaves it
// out (headDigest). The answer to a navigation in place leaves it out with
// the preload links: its runtime started.
func recoverScript(ctx context.Context, nonce string) string {
	if rc := render.From(ctx); rc != nil && rc.Request != nil && !isGetOrHead(rc.Request) {
		return ""
	}
	return `<script src="` + AssetsPath + runtimeDir() + `/recover.js" defer` + nonce + `></script>`
}

// navigating reports whether the render is for the runtime's navigation in
// place (or a prefetch for one), which loaded the runtime's modules before.
func navigating(ctx context.Context) bool {
	rc := render.From(ctx)
	return rc != nil && rc.Request != nil && navigates(rc.Request)
}

// runtimeScriptStart returns the start of the runtime's script element up
// to its src, which names the runtime directory; render.RuntimeScriptPrefix
// is its prefix.
func runtimeScriptStart() string {
	return `<script type="module" src="` + AssetsPath + runtimeDir() + `/runtime.js"`
}
