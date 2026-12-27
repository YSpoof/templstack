# Endpoints

The functions of a route tree (`docs/routing.md`) that answer requests themselves; `golden/NAME` below is a tree
of `internal/routes/testdata/golden`.

`golden/endpoints`. A function marked `//templstack:handler` answers requests at the
URL its file name gives, with no layouts: `api/stats.go` has `//templstack:handler`
above `func Stats(w http.ResponseWriter, r *http.Request)`, which answers
every method at `/api/stats`. Path parameters are further parameters and replace the
file's segment, as for pages: `api/users/user.go`, `func User(w
http.ResponseWriter, r *http.Request, id int)` marked `//templstack:handler GET
POST`, is `/api/users/{id}`; `api/files.go` takes `path []string`. A value that
does not parse never reaches the handler: an `int` that is not one in its
canonical form; a `string`, a `*string` or a segment of a `[]string` that is
empty, `.` or `..`, malformed, or once decoded holds a `/`, `\` or NUL or is not
valid UTF-8; for a typed parameter, only `.`, `..` and what its `UnmarshalText`
refuses, which gets any other decoded value as it is, a `/`, a NUL or invalid
UTF-8 included, and must refuse what the handler cannot take. Such a request gets the answer of a path that names nothing in the same directory, written
behind the middleware that already ran, so a guarded handler's pattern and a
name nothing declares answer alike (`TestBadHandlerValueAnswersAsUnknown`). As for a
page, a handler in `index.go` answers its directory's URL: `albums/index.go`
is `/albums`.

A file beside a directory of the same name is fine: below a directory parameter
`token`, `p/token/photos.go` marked `//templstack:handler POST` is
`/p/{token}/photos`, and `p/token/photos/photo/file.go` (a directory parameter
`photo`) marked `//templstack:handler GET` is `/p/{token}/photos/{photo}/file`
(`golden/beside`). The two URLs differ. Only a route of the directory's own
URL conflicts with `photos.go`: a page there (`photos/index.templ`) always,
since a page and a handler cannot share a URL, and a handler in
`photos/index.go` when both name a same method or neither lists methods
(`testdata/errors/besidepage`, `besidemethod`). As in `http.ServeMux`, `GET`
beside `HEAD`, or no method list beside `POST`, is not a conflict: the
pattern with the method is more specific (`p/token/albums.go` and
`albums/index.go` in `golden/beside`).

A method list limits the handler: other methods get 405 and an `Allow` header
(`GET, HEAD, POST` for `GET POST`; `GET` alone gives `Allow: GET, HEAD`).

An endpoint that parses a multipart body (`r.ParseMultipartForm`,
`r.FormValue`, `r.FormFile`) removes the temporary files itself. `net/http`
removes those of the request it made, and an endpoint gets a copy of it,
which carries the request record: without the removal every upload leaves
its files in `os.TempDir()`.

```go
if err := r.ParseMultipartForm(1 << 20); err != nil {
	http.Error(w, "400 bad request", http.StatusBadRequest)
	return
}
defer r.MultipartForm.RemoveAll()
```

An endpoint that answers a method other than GET, HEAD or OPTIONS (also one with
no method list) has the cross-origin protection of procedures: a request a
browser marks as cross-site, or whose `Origin` differs from its `Host`, gets 403
unless `ui.TrustOrigin` admitted its origin; a trusted origin's request
reaches only endpoints: at a page, a path that names no page or a method an
endpoint does not take, one its browser marks cross-site gets 403 as from
any other site. A client that is not a
browser passes. No other check of procedures applies (`docs/security.md`). GET,
HEAD and OPTIONS pass from any site, so an endpoint's code runs for them: it
must not change state on a safe method. List the methods in the directive
instead of switching on the method inside. An endpoint that upgrades a
`GET` (a WebSocket, an event stream) gets no check from the framework: it asks
`ui.SameOrigin(r)` first, which answers by the same rules for any method
(this origin or a trusted one; a client that sends neither `Sec-Fetch-Site`
nor `Origin`, no browser, passes: authenticate it), then who the visitor is:

```go
//templstack:handler GET
func Terminal(w http.ResponseWriter, r *http.Request) {
	if !ui.SameOrigin(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if !signedIn(ui.Session(r.Context())) { // your store looks the id up
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	// upgrade with your WebSocket library: it takes the connection over
}
```

The upgrade's answer carries no cookie: one set before the connection is
taken over is not sent, one set after panics (`docs/sessions.md`); set
cookies in an earlier request (`TestSameOrigin`, `TestCookieHijack`). For
an endpoint that other sites may call, end the list with `open`: `//templstack:handler
POST open` (`golden/realui/hook.go`). A bad list is refused (`testdata/errors/handlers`):
`//templstack:handler takes HTTP methods in upper case, each once, and last the word
open for an endpoint that other sites may call, such as //templstack:handler GET POST
or //templstack:handler POST open; without methods every method reaches the handler`;
and `//templstack:handler GET open: open lets other sites send requests that change
state, and GET, HEAD and OPTIONS reach the handler from any site anyway: leave
open out`.

The protection runs before the directory's middleware, at every address of
the tree, a page and a path that names no page too, so another site's
request with an unsafe method reaches no middleware; only an `open`
endpoint takes it to its chain, whose guard answers first
(`docs/securityanswers.md`). A route tree reserves the
query words `_form` and `_upload` and the header `X-Templstack-Data` on all its
addresses: a request to an endpoint, `open` or not, with or without
middleware, that carries one is checked as a form post, upload hook or page
data request is, before any middleware, and refused as one is (a cross-site
`POST /hook?_form=x` gets 403); the endpoint's own answer keeps the cache
headers it sets. Without them another site's request reaches an `open`
endpoint unchanged (`ui/uitest` `TestTreeReservesTheFrameworkWords`).

An endpoint a page pattern covers is not a page: the page list names it as
never a page, so its links load as documents (`docs/navigation.md`). A page and
a handler cannot share a URL. A handler with no method list, more specific than
a page's URL, is an error: `pattern /x/new of handler New conflicts with pattern
GET /x/{id} of page Item at x/item.go:6: http.ServeMux cannot tell which one
serves the requests both match`. List its methods, as `posts/feed.go` does
(`//templstack:handler GET`, `/posts/feed` beside the page `/posts/{id}`).
