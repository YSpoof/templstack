# Routing

Files and directories give the URLs; directive comments mark roles; parameters
come from Go signatures. Examples are files of `examples/routing`, `layouts`, `params`, or of the
route trees in `internal/routes/testdata/golden` (`golden/NAME` below).
A small tree to run: `examples/routing` (pages, a parameter, a layout, the error page).

## From files to URLs

A route tree starts at the directory that holds `app.templ`: the root, URL `/`.
Every directory below it is an ordinary Go package and adds its name as one URL
segment. Directories named `testdata`, `vendor` or `node_modules`, or starting
with `.` or `_`, are ignored. A directory with no Go or `.templ` files adds its
segment but is not a package.

A page's URL is its directory's URL plus the file name without its last
extension, so a dotted name keeps its dots (`golden/dotted`: `todos.json.go`
serves `/todos.json`, `feed.xml.go` serves `/feed.xml`, `about.v2.templ` serves
`/about.v2`). The page of `app.templ` and of `index.templ` has the directory's
URL alone. Underscores in file and directory names become hyphens:
`release_notes.templ` is `/release-notes`, and a directory `service_orders/`
adds the segment `service-orders` (`golden/endpoints`:
`service_orders/list.go` is `/service-orders/list`).
A file or directory name may use letters of any script, digits, `-`, `_`, `.`
and `~`; any other character is an error. This holds for every directory,
groups and parameter directories included, and for names starting with `{`; a
bad directory name is reported without a file position: `routes: directory "my
docs": file and directory names in a route tree may use letters, digits, '-',
'_', '.' and '~'`. A template whose name starts with `.`
or `_` is an error, since the Go tool ignores the file generated from it:
`.json.templ:1:1: a template whose name starts with . or _ is ignored by the Go
tool, and so is the Go generated from it: rename it` (`cmd/templstack/route_names_test.go`). In `examples/routing`, `app.templ` is
`/`, `books/index.templ` is `/books` and `books/book.templ` is
`/books/{id}`.

## Pages

A page is a templ component with `//templstack:page` in the comment block directly
above it. Its name is free. A file holds at most one page. A page takes no
context parameter: `ctx` is templ's own. `examples/routing/app.templ`: `//templstack:page`
above `templ Home() {`, with the comment `// Home is the page for /, the directory of app.templ.`

A marked function in a plain `.go` file that returns `templ.Component` is a
page too. Its URL comes from the file's name, not the
function's: `redirects.go` serves `/redirects`. To serve another path, rename the
file, or call it `index.go` in a directory of that name. A `.templ` file with no marked component adds no URL. The directive
has to be in the doc comment of the function: a blank line makes it an ordinary
comment, and `templstack generate` reports `//templstack:page must be in the doc comment
of a function declaration`. In the root package a page may be unexported; below
it the name must be exported, since the handler calls it from the root.

A page's URL answers `GET` and `HEAD`, and `POST` for the submissions of
forms (`docs/forms.md`): a `POST` whose query's `_form` names a form, behind
the cross-origin protection and the page's middleware; a `POST` without
`_form` gets 405.

A Go page function runs before its layouts render: a check a layout makes,
such as a sign-in guard that renders `@ui.Redirect(...)`, comes after the
function's eager work. Do the check in the function as well, or keep the work
lazy, inside the component it returns (`docs/server.md`, Redirects).

## Path parameters

A parameter of a page is a path parameter. When no enclosing directory declares
a parameter of that name, the file's own segment becomes that parameter.
`posts/post.templ`:

```templ
//templstack:page
templ Post(id int) {
```

serves `/posts/{id}`. A file takes at most one parameter this way;
`app.templ` and `index.templ` take none. A static file beats a parameter:
`posts/new.templ` beside it owns `/posts/new`. Parameter names do not make
URLs differ: `/posts/{slug}` and `/posts/{id}` conflict.

A parameter is a `string`, an `int` (canonical decimal form only: `/posts/042`,
`/posts/+42` and `/posts/-0` match no page, `/posts/-3` gives `-3`), or a
named type whose pointer has `UnmarshalText`. A value that does not parse
names no page: the error page, status 404. So does a `string` or rest parameter
whose decoded value is `.` or `..`, or holds a slash, a backslash or a NUL byte
(`/files/a%2Fb`). A typed parameter never gets `.` or `..` either; its
`UnmarshalText` decides the rest, as an `int` does. Other integer types, such
as `int64`, are refused, unless as a named type with `UnmarshalText`; an
application whose ids are `int64` takes an `int` and converts at the boundary
(`int64(id)`): `int` is 64 bits on the 64-bit platforms (amd64, arm64).
Unsigned types, `uint64` among them, are refused too, and the message names
the conversion to write.

**Typed parameter.** `golden/typed`: `app.go` declares `Slug`, a string whose
`UnmarshalText` accepts lower-case letters, and `post.go` takes it for the
file's segment:

```go
func Post(slug Slug) templ.Component { return templ.Text("app.Post " + string(slug)) }
```

`/hello` is the page; `/Hello` is a 404. Values are decoded first: `/tags/a%20b`
gives `a b`, and a typed value gets the decoded text as it is, an encoded slash
included (`TestEscapedPaths`, `internal/routes/handlertest`). A type of
another package needs an import in the file and an exported type
(`colors/shade.go`: `func Shade(c *kinds.Color)`); its package name may differ
from its import path's last element (`github.com/gofrs/uuid/v5`; see
`testdata/errors/importname` for the message when the import is not found).
`templstack generate` reports a type whose pointer has no `UnmarshalText` at the
parameter, in your file (`cmd/templstack/routes_test.go`): `tags/tag.templ:6:11:
parameter name of page Tag has type kinds.Plain, which has no method
UnmarshalText([]byte) error on its pointer; path parameters must be string, int
or a named type whose pointer implements encoding.TextUnmarshaler`. A method on
the value is refused: `... has type kinds.Value, whose method UnmarshalText has
a value receiver, so the value it reads is lost: declare it on the pointer, func
(v *Value) UnmarshalText(text []byte) error`.

**Rest parameter.** `golden/tails/files.go`: a last parameter of type `[]string`
takes the rest of the path: `func Files(path []string) templ.Component`. It serves `/files` (empty), `/files/a` and `/files/a/b/d%20e` (three
segments: `a`, `b`, `d e`), not `/files/`; each segment is decoded on its own. A more specific page wins:
`files/new.go` owns `/files/new`; `/files/new/x` is the rest page. On an index
page (`wiki/index.go`) it takes the directory's URL and everything below.

**Optional parameter.** `golden/tails/docs.go`: a last parameter of pointer type
may be missing, and is `nil` then: `func Docs(lang *string) templ.Component`
serves `/docs` and `/docs/en`, not `/docs/en/more`; `/docs/intro` belongs to
`docs/intro.go`. `posts/post.go` has `func Post(id int, page *int)`: `/posts/7`
and `/posts/7/2`.

Only the last parameter may be rest or optional: `parameter lang of page B is
*string, an optional parameter: only the last parameter may be one`. A directory
parameter is always present: `a directory parameter is always present; write
name string`, and a layout takes `lang string`, not `*string`.

**Directory parameter.** A directory becomes a parameter with
`//templstack:param name type` in one of its files, on a line of its own
(`examples/params/users/user/user.go`: `//templstack:param name string`).

A page below it takes it by declaring a parameter `name string`: in the
example, `users/user/index.templ` (`templ Profile(name string)`) is
`/users/{name}` and `users/user/likes.templ` (`templ Likes(name string)`) is
`/users/{name}/likes`. A page that does not take it still matches only values
of the declared type. A layout may take parameters declared by its own or an
enclosing directory. Parameter names along one path must differ. The type may
come from another package: `//templstack:param c kinds.Color` in
`golden/typed/palette/pick/index.go`.

## Layouts

A component marked `//templstack:layout` wraps every page of its directory and of
all directories below, with `{ children... }` where the page goes; the root
layout is outermost. `examples/layouts/posts/layout.templ`:

```templ
//templstack:layout
templ Layout() {
	<section class="posts">
		<h2>Posts</h2>
		{ children... }
	</section>
}
```

`GET /posts` renders `Index` inside the `posts` layout, inside the root layout.
The root layout of `examples/pagehead`, in `app.templ`, holds the whole document, with
`@ui.Scripts()` in the head and the default title and description in a
`@ui.Head()`; a page's own `@ui.Head()` renders later, inside
`{ children... }`, and wins (`about.templ`; `docs/templates.md`). A
directory holds at most one layout.

**Breaking out.** `golden/groups`. `//templstack:page bare` renders a page inside no
layout (`print.go`); `//templstack:page root` inside the root layout only
(`shop/receipt.go`). On a layout, `root` skips the layouts between it and the
root (`section/docs/index.go`: `/section/docs` is the root layout, `docs.Layout`
and the page, without `section.Layout`), and `bare` starts a chain with none
above (`admin/index.go`: `/admin` is `admin.Layout` and the page). The root layout
has nothing to leave out: write `//templstack:layout`.

**Groups.** `golden/groups/marketing/about.go`. A directory with `//templstack:group`
in a comment above the package clause of one of its files adds no URL segment:

```go
// Package marketing is a group: its pages are at the root's URL, inside its
// layout.
//
//templstack:group
package marketing
```

`about.go` and `pricing.go` are `/about` and `/pricing`, inside
`marketing.Layout`; `/marketing` is a 404. A directory below a group, such as
`shop/products`, is `/products`, with the group's layout and error page. The
directive may stand in a Go file or a template (`TestGroupInTemplate`,
`cmd/templstack/routes_test.go`). Refused: below the package clause
(`//templstack:group must be above the package clause: put it in the comment above
package groups`), with arguments, in the root directory, or on a directory
parameter (`directory a is a group, which adds no URL segment, so it cannot be a
parameter`). Two directories with one URL and different error pages are an
error: `directory g/docs has the URL /docs, as directory docs has, but other
error pages serve the paths below it, so which one an unknown path below /docs
gets would depend on the directories' names: put the error page in a directory
above both, or give one of them another URL` (`testdata/errors/sharedurl`).

## The error page

`examples/layouts/app.templ`:

```templ
// Missing is the root's error page, for a path no directory below answers.
//
//templstack:error
templ Missing(status int) {
	<h1 class="missing">Not found</h1>
	<p>Nothing lives at <code>{ ui.Request(ctx).URL.Path }</code>.</p>
}
```

The signature is `func(status int)`; `status` is 404, 500, or the status from
400 to 599 a page, layout or Go page function chose with `ui.Fail`. A directory holds
one, exported below the root. For a path that names no page, any method, the
deepest directory whose URL starts the path decides, else the nearest above; the
page renders inside the layouts of its directory and above, with status 404. A
page that fails (an error or a panic; the log has it, the page none) gets the
nearest error page from its own directory, with status 500. A layout that cannot
take a path's parameter is skipped with its error page: `/shop/abc/nothing` gets
that of `shop`, not of `shop/item` (`golden/errorpages`).

When the nearest error page, or a layout around it, fails to render, the next
one up is tried, and so on; the status stays 404, 500 or the chosen one throughout
(`golden/fallback`: `/broken` gives `app.Oops` with 500 because the layout of
`broken` fails). The plain answer comes only when none renders. Without an error
page an unknown path gets an empty 404 and a failing page a plain 500
(`golden/noerror`); when every error page fails the answer is the plain one too
(`golden/brokenerror`). A page's URL with another method keeps its 405. A page
can decide that its data does not exist: `posts/post.templ` wraps its answer
with `@ui.NotFound(missing(id))` when `find(id)` finds no post: status 404.
An error page sets its title with `@ui.Head()` as a page does
(`posts/oops.templ`: `No such post`); what the failed page set does not reach
it (`TestPageHeadErrorPages`).

A page, layout or Go page function that renders `@ui.Fail(status)` gets the
nearest error page from the page's directory, rendered with that status and
the page header, so a link to it shows it in place; without an error page the
answer is the plain one of the status, without the header, and a link to it
loads as a document (`docs/server.md`, Failing with a status). Generated
route code is the same. An error page written as `if status == 404 { ... }
else { ... }` shows its `else` branch for a chosen 403; a `switch` names the
statuses it expects (`examples/statuses/app.templ`):

```templ
//templstack:error
templ Missing(status int) {
	<h1 class="status">{ strconv.Itoa(status) } { http.StatusText(status) }</h1>
	switch status {
		case 401:
			<p>Say who you are: <a href="/staff?as=grace">/staff?as=grace</a>.</p>
		case 403:
			<p>Only the lead of the team may enter <code>{ ui.Request(ctx).URL.Path }</code>.</p>
		case 404:
			<p>Nothing lives at <code>{ ui.Request(ctx).URL.Path }</code>.</p>
	}
	<p><a href="/">Home</a></p>
}
```

A `Fail` inside an error page, or inside a layout around it, makes that error
page fail without a log line: the next one up is tried, the status unchanged.
So a guard in a layout is safe: an error page under the guarded layout fails
the same way, and the one above it renders. Each error page under the guard is
tried first, a cost bounded by the tree's depth; `examples/statuses` puts its error
page in the root, above the guarded `staff`, so it renders at once. HTTP
asks for a `WWW-Authenticate` header with 401; browsers accept the status
without it, and a handler around the program's can add it.

`//templstack:notfound` is gone: `app.go:5:1: //templstack:notfound is replaced by
//templstack:error: write //templstack:error above templ Name(status int), which renders
for a path that names no page (status 404) and for a page that fails (status
500)`.

## Endpoints

`golden/endpoints`. A function marked `//templstack:handler` answers requests at the
URL its file name gives, with no layouts: `api/stats.go` has `//templstack:handler`
above `func Stats(w http.ResponseWriter, r *http.Request)`, which answers
every method at `/api/stats`. Path parameters are further parameters and replace the
file's segment, as for pages: `api/users/user.go`, `func User(w
http.ResponseWriter, r *http.Request, id int)` marked `//templstack:handler GET
POST`, is `/api/users/{id}`; `api/files.go` takes `path []string`. A value that
does not parse is a plain `404 page not found`, not the error page. As for a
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
unless `ui.TrustOrigin` admitted its origin. A client that is not a
browser passes. No other check of procedures applies (`docs/security.md`). GET,
HEAD and OPTIONS pass from any site, so an endpoint's code runs for them: it
must not change state on a safe method. List the methods in the directive
instead of switching on the method inside. For
an endpoint that other sites may call, end the list with `open`: `//templstack:handler
POST open` (`golden/realui/hook.go`). A bad list is refused (`testdata/errors/handlers`):
`//templstack:handler takes HTTP methods in upper case, each once, and last the word
open for an endpoint that other sites may call, such as //templstack:handler GET POST
or //templstack:handler POST open; without methods every method reaches the handler`;
and `//templstack:handler GET open: open lets other sites send requests that change
state, and GET, HEAD and OPTIONS reach the handler from any site anyway: leave
open out`.

An endpoint a page pattern covers is not a page: the page list names it as
never a page, so its links load as documents (`docs/navigation.md`). A page and
a handler cannot share a URL. A handler with no method list, more specific than
a page's URL, is an error: `pattern /x/new of handler New conflicts with pattern
GET /x/{id} of page Item at x/item.go:6: http.ServeMux cannot tell which one
serves the requests both match`. List its methods, as `posts/feed.go` does
(`//templstack:handler GET`, `/posts/feed` beside the page `/posts/{id}`).

## Middleware

`golden/middleware`. A function marked `//templstack:middleware` is the middleware
of its directory: it runs before everything served for that directory and the
directories below it. Its form is the standard one, so any Go middleware fits:

```go
// admin/auth.go
//templstack:middleware
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Admin") == "" {
			http.Redirect(w, r, "/signin", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}
```

The directive takes no words and sits directly above the function. A
directory holds at most one, exported below the root; compose two in Go,
`return session(requireAdmin(next))`. The middleware of a request is that of
the root down to the directory that serves it, outermost first: with
`logRequests` at the root, `GET /admin/users` runs `logRequests`, then
`RequireAdmin`, then the page. `admin/users`, without its own, has the chain of
`admin`.

It covers, for its directory and those below:

- pages, with their layouts and their error page, in one request: a page that
  fails renders its error page behind the same middleware, once. A page marked
  `root` or `bare` leaves out layouts, never middleware (`admin/print.go`).
  Path parameters are converted inside the chain, so the middleware runs
  before a 404 for a value that does not parse.
- endpoints. One behind the cross-origin protection has it outside the
  middleware: a forged cross-site `POST /admin/export` gets 403 and the
  middleware does not run.
- a path that names no page, as the error page picks it: the deepest
  directory, not a group, whose URL starts the path. `/admin/nothing` runs
  `RequireAdmin`, so it asks for sign-in instead of telling which pages exist.
- a group's pages and endpoints: `staff`, a group with `StaffOnly`, guards
  `/dashboard`. An unknown path never selects a group's own level.

Not covered: the clean-path redirect, the browser files under `/_templstack/`,
`OPTIONS *`, the mux's 405 for another method on a page URL, and the checks
of a form submission that need no application code (405 without `_form`,
403, 404, 415): they run before it. A form submission's function runs
behind the page's chain. For logging,
compression or headers of the whole site, wrap the handler instead:
`Handler: logging(Handler())` in the `http.Server` (`docs/server.md`, Deploying).

A value the middleware puts in the request's context with
`context.WithValue` reaches the page, its layouts, its error page and every
component, through `ctx` and `ui.Request(ctx)`.

A middleware of a directory with a path parameter (`shares/{token}`) also
guards the procedures, shards, streams and forms its package declares. A form
posts to the page's URL and has the path value; a procedure call, a shard
rendered again and a stream are requests to `/_templstack/...`, where
`r.PathValue("token")` is empty, so a middleware that checks it refuses every
one. Declare those in a package whose middleware does not read the path value,
or pass the token as an argument and check it in the function.

The handler registers a chain for every directory with Go files at or below
one with middleware, with its package's import path (`main` for a root
package `main`), and imports each such package, blank when it holds no marked
function (`admin/jobs`). The procedures and shards created by that package's
code are served behind its chain (`docs/server.md`, `docs/shards.md`). A
package with a marked function may not import the root package, like any
route package. The handler
imports only packages the root can import: a package `main`, one below an
`internal` directory, one whose every file has a build constraint, and one
with no marked function that imports the root (directly or through others)
are registered by their import path alone, and their code is behind the
chain once whatever imports them runs it. The generator sees only the files
the generating machine's build includes and the directories its walk enters,
so a package whose only file is for another system or behind a build tag
(`//go:build enterprise`), one in `testdata`, `vendor`, `node_modules` or a
directory whose name starts with `_` or `.`, and one of a nested module get no
chain of their own. At run time, such a package takes the chain of the nearest
registered package above it by path segments: `admin/audit` is behind
`admin`'s, `administrators` beside `admin` is not. The generated code, for
`golden/middleware`:

```go
templstackPage(templstackMux, "GET /admin", templstackui.Behind(templstackM3, templstackui.Route(...)))
templstackMux.Handle("POST /admin/export", templstackui.RouteProtect(templstackui.Behind(templstackM3, http.HandlerFunc(...))))
...
var (
	templstackM1 = templstackui.Chain(nil, ".../golden/middleware", logRequests)
	templstackM3 = templstackui.Chain(templstackM1, ".../golden/middleware/admin", templstackr2.RequireAdmin)
	templstackM6 = templstackui.Chain(templstackM3, ".../golden/middleware/admin/users")
	...
)

// templstackMissing serves a path that names no page, behind the middleware
// of the deepest directory, not a group, whose URL starts the path.
func templstackMissing(templstackR *http.Request) http.Handler {
	templstackH := templstackui.RouteNotFound(templstackNotFound)
	templstackS := templstackSegments(templstackR)
	switch {
	...
	case len(templstackS) >= 1 && templstackS[0] == "admin":
		return templstackui.Behind(templstackM3, templstackH)
	...
	}
	return templstackui.Behind(templstackM1, templstackH)
}
```

A tree without the directive generates the same file as before. Errors
(`testdata/errors/middleware`): `middleware Endpoint must be func(next
http.Handler) http.Handler`; `//templstack:middleware takes no arguments`; `a
second middleware in this directory, which already has middleware
RequireAdmin at admin/a.go:6: a directory holds at most one middleware;
compose two in Go, as return First(Second(next))`; a method, type parameters,
an unexported name below the root and a detached directive as for the other
directives.

At start-up, `gen.Chain` panics when one program registers a package twice with
other middleware: `ui: package P is registered twice with other middleware: two
route trees cannot share a package`. The chain of a package decides which
middleware guards the procedures and shards its code creates, so a package has
one. It takes two chains for one import path in one program: two generated
handlers that both list the package (a generated file left stale after a
directory below it became the root of another tree), or a hand-written
`gen.Chain` call. Generate every tree again, keep each package in one tree, and
leave `gen.Chain` to the generated handler. The same package registered again
with the same middleware is the same chain, not an error. Every package below a
middleware that the generator sees is registered, also one the handler does not
import (a package `main`, one below an `internal` directory, one whose files
all have a build constraint the generating machine satisfies, one that imports
the root); every other package below it takes the chain of the nearest
registered package above it at run time.

Attribution reads the package of each function on the creating stack by the
name the runtime reports, so the handler of every tree, with middleware or
without, proves it works at start: registering its tree (`gen.Tree`) panics
with `ui: the route handler of P runs as package "X": this build rewrites
function names (an obfuscator?)` unless `ui`'s own functions and the root
package's carry their import paths (the root's: `main` for a package `main`).
Such a build would otherwise serve every guarded procedure, shard and form
without its middleware, or in no tree, silently
(`TestAttributionProvenForEveryTree`). The proof covers `ui` and the root
package; an obfuscator told to rewrite only some packages below the root is not
detected: do not rewrite names. A test binary names a root package `main` by
its import path; the chain registered as `main` covers it there too, so a test
of the root package exercises its guards.

### Route trees and isolation

A tree's `Handler()` serves only the procedures, streams, shards and forms
that the code of its own packages created, and a directory may attach a package
outside the tree with `//templstack:attach`, so that the directory's
middleware guards it. What a handler serves, the attach directive, the move
from programs that served every name, and two trees on two listeners are in
`docs/trees.md`.

## Typed links

`golden/linked`. A link written as a string, `"/posts/" + strconv.Itoa(id)`,
breaks silently when the page is renamed, moved or given another parameter.
Ask for typed links instead: one package of the tree that holds no pages
carries `//templstack:links` above its package clause, in a Go file or a
`.templ` file:

```go
// links/links.go
//
//templstack:links
package links
```

`templstack generate` writes `links/links_templstack.go` beside it, with one
function per page and per endpoint that answers `GET` (it lists `GET` or no
method). Each returns the page's URL as `templ.SafeURL`, so a link needs no
sanitising, and a page that changes breaks the build at every link to it:

```templ
<a href={ links.PostsPost(post.ID) }>{ post.Title }</a>
```

The name is the directory path in CamelCase (`release_notes` gives
`ReleaseNotes`; a parameter directory gives its parameter's name, a group
nothing), then the function's name. A page of the root has its name alone,
in upper case:

| Page | Link |
| --- | --- |
| `Home` in the root | `Home()` |
| `Index` in `posts/` | `PostsIndex()` |
| `Post(id int)` in `posts/` | `PostsPost(id int)` |
| `Likes(user string)` in `users/user/`, `//templstack:param user string` | `UsersUserLikes(user string)` |
| `Pricing` in the group `marketing/` | `Pricing()` |
| `Docs(lang *string)` | `Docs(lang *string)`: nil gives `/docs` |
| `Files(path []string)` | `Files(path ...string)`: none gives `/files` |
| endpoint `Ping`, `//templstack:handler GET`, in `api/` | `ApiPing()` |

Parameters come in URL order, with the page's types; a directory parameter
that the page does not take is a parameter of its link all the same, since
the URL holds it. Every value is escaped (`UsersUserLikes("a b?#%é")` is
`/users/a%20b%3F%23%25%C3%A9/likes`), and the page receives it unchanged. A
link returns only a URL that the tree's handler serves with the page it
names and the same values; otherwise the function panics, naming itself and
the parameter, and its doc comment says when:

- a `string` or rest value that is empty, `.` or `..`, or holds `/`, `\` or a
  NUL byte;
- a typed value whose `MarshalText` fails or returns an empty text, `.` or
  `..`, or a text that the type's `UnmarshalText` refuses (a typed text may
  hold `/` or `\`: it is escaped and arrives unchanged);
- a value that gives a URL a more specific route serves: `Post(slug)` at
  `/{slug}` beside the page `/docs` panics for `"docs"`, as `Files(path...)`
  beside `files/new` does for `Files("new")`;
- a URL whose decoded path starts with the segment `_templstack`, which the
  framework's browser files serve: `Post("_templstack")`, a typed
  `"_templstack/x"`, or a root rest link `Home("_templstack")`.

A link panics because a refused value is a bug in the caller, but a value a
user chose and the application stores (a slug, a file name) reaches every page
that links to it: one refused row would make each of them fail. Every link
with parameters has a companion, the same name with `OK`, that takes the same
values and returns the URL and `true`, or `""` and `false` where the link
panics; it calls the link, so the two check alike. Check a chosen value with
it before storing it:

```go
if _, ok := links.PostOK(linked.Slug(slug)); !ok {
	cx.Fail(422) // the slug names no page of its own: "docs", "..", "a/b"
}
```

A route that a more specific one serves at every URL, such as an endpoint
without methods beside a `GET` endpoint of the same URL, gets no link.

A typed parameter is written with `MarshalText` and read back with
`UnmarshalText`, as the page reads it, so its type needs both. A type of a
package outside the pages, such as `kinds.Color`, is named:
`ColorsShade(c *kinds.Color)`. The links package imports no package that
holds pages, layouts, error pages or endpoints, because those import the
links; a type declared in one of them is taken through type parameters:
`TagsTag[T encoding.TextMarshaler, P templstackPointer[T]](name T)`, where `P`
is `*T` implementing `encoding.TextUnmarshaler`. Callers write neither: both
are inferred from the value, `links.TagsTag(tags.Name("go"))`. Any type with
both methods passes there, so a type that links should check belongs in a
package without pages.

Refused (`testdata/errors/links`, `linknames`, `linkcycle`): a second links
package, a page, layout, error page, endpoint or `//templstack:param` in it,
the directive in the root package (`the root package cannot hold the typed
links, ...: put //templstack:links in a package of its own, such as
links/links.go`), two pages with one link name (`the typed link of page
PostsIndex is named PostsIndex, as the link of page Index at
posts/index.go:6 is: rename one of them`), a name that is no exported Go
name, a declaration in the links package of a link's name, of `encoding`,
`strconv`, `strings` or `url`, or of a name starting with `templstack`, and a
parameter type whose package imports the links package, directly or not.

The file is written and removed like `routes_templstack.go`: with the tree,
whole or not at all, and removed from a directory that is no longer the links
package when it starts with the generator's header. Commit it.

## Generating, and `main.go`

`templstack generate` writes `routes_templstack.go` in the root package (see
`docs/dev.md` for the command, its order and its rules). Commit it. It declares
`Handler() http.Handler`, which serves the pages, the endpoints, the framework's
browser files and the error pages: no `ui.Page`, no mounting of `ui.Assets()`.
`examples/routing/main.go` serves it with an `http.Server` whose `Handler` is
`Handler()` (timeouts: `docs/server.md`, Deploying);
`templstack dev` regenerates and restarts on every change.

`Handler()` serves paths from the root, `/_templstack/` included, so mount it
at `/` of an outer `http.ServeMux` to serve other routes beside it; the more
specific pattern wins:

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })
mux.Handle("/", Handler())
server := &http.Server{Addr: *addr, Handler: ui.Hosts(mux, *addr), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
```

To hand dependencies such as a database to pages, procedures and shards, wrap
the handler and put them in the request's context; components read them from
`ctx`, procedures from `cx.Context()`:

```go
type storeKey struct{}

func withStore(store *Store, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), storeKey{}, store)))
	})
}

// StoreFrom returns the store withStore handed on.
func StoreFrom(ctx context.Context) *Store { return ctx.Value(storeKey{}).(*Store) }
```

and serve `withStore(store, Handler())`. `TestOuterContext`
(`internal/routes/handlertest`) runs both around a generated handler, whose
page and procedure read the value (`golden/realctx`); `ui/mount_example_test.go`
compiles the snippets.

## Errors

Every route error is `file:line:column: message`, in the `.templ` file for a
component in templ. Besides those above: `URL /posts of page Index conflicts
with URL /posts of page Posts at posts.templ:6`. The root package may not
declare `Handler`, `ServiceWorker`, `http`, `strconv`, `strings`, `path` or
`url`, nor a name
starting with `templstack`: `the root package declares Handler, which the generated
routes_templstack.go declares or imports: rename it`. A route package may not import
the root package, which imports every route package (`testdata/errors/cycle`).

## Requests

The handler answers `GET` and `HEAD` on a page's URL, and `POST` for a form
submission (`?_form=NAME`, `docs/forms.md`); `templstackPage` registers both.
Any other method there gets 405, and so does a `POST` without `_form`, also
with a wrong parameter type (`POST /posts/abc`). Any other path
gets the error page. A path that is not clean (a `.` or `..` element, repeated
slashes, no leading slash) is redirected with 307 to the clean path, query kept,
first. The prefix `/_templstack/`, with or without its slash and also when
percent-encoded (`/%5Ftemplstack`), belongs to the browser files and is never
given to a page. The request target `*` (`OPTIONS *`) is not redirected; it
gets 400.

## Redirects and headers by path

Old paths and headers for parts of the site are a list of rules around the
handler, in `main.go`:

```go
h := ui.Rules(Handler(),
	ui.Rule{Path: "/blog/{rest...}", Redirect: "/posts/{rest...}", Status: http.StatusPermanentRedirect},
	ui.Rule{Path: "/docs/", Header: http.Header{"X-Robots-Tag": {"noindex"}}},
)
server := &http.Server{Addr: *addr, Handler: ui.Hosts(h, *addr), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
```

A rule has `Path` and either `Redirect` with `Status` (301, 302, 303, 307 or
308, required: a permanent redirect stays in browsers for good, so it is
written down) or `Header`. `Path` is a pattern of `http.ServeMux` without method
or host: literal segments, `{name}`, a last `{name...}`, a trailing `/` for a
subtree, `{$}` for the exact path. `/docs/` does not match `/docs`: the mux's
own redirect to the slash is no rule, and rules never answer a redirect you did
not write.

For each request, in order [`ui/rules.go`]:

1. The request target `*`, a path that is not clean and the prefix
   `/_templstack/` (as in Requests, encoded or not, with or without its slash)
   go to the handler untouched: its 400 and 307 come first, and the browser
   files, calls and shards never see a rule.
2. A path holding `%2F`, `%5C` or `%00` (any case), or a segment that decodes to
   `.` or `..`, matches no rule and goes to the handler.
3. Every matching header rule sets its headers, in the order given; a later
   rule's value for a name replaces an earlier one's.
4. The most specific matching redirect rule (the mux's precedence) answers.
5. Otherwise the handler serves the request.

Rules win over pages: a redirect rule for `/about` serves the redirect even
when `/about` is a page, without a warning, since the handler is opaque. They
also run before the request record and every directory's middleware: a
redirect rule answers a guarded path without its guard running, a header
rule's header lands on the guard's own answer too, and a rule's answer never
carries the cookies of a session (`internal/routes/handlertest/rules_test.go`).

A destination is a path, or an absolute URL of an origin `ui.AllowRedirect`
admitted before `ui.Rules` is called. In its path, `{name}` becomes the
wildcard's value escaped as one segment, and `{name...}`, at the end only,
its value's segments, each escaped: `GET /blog/a%20b/c%3Fd` goes to
`/posts/a%20b/c%3Fd`. The request's query is kept when the destination has
none (`/old?page=2` to `/new?page=2`); a destination with its own query keeps
only its own; a fragment of the destination stays after the query. A
destination that the request's path or query makes longer than 4096 bytes, the
limit of every destination, gets `414 URI Too Long`, not logged: the visitor's
doing, not a bug.

A redirect rule answers as a page that renders `@ui.Redirect` does
(`docs/navigation.md`): a document load gets the status and `Location`; the
runtime's navigation in place gets 204 with `X-Templstack-Redirect`, and
follows it in place; another method, a form post included, gets the status and
`Location`. The runtime fetches a link in place only when a page pattern covers
its path: a rule over a page (`/posts/latest` beside `/posts/{id}`) is followed
in place, while a link to `/blog/1`, which no page covers, loads as a document
and the browser follows the 308. `ui.Rules` adds nothing to the page list;
link to the new paths from your own pages.

A header rule's headers are set before the handler runs, on every answer of its
paths, a redirect rule's included (`Strict-Transport-Security` on a redirect);
the handler may replace them. A rule's `Content-Security-Policy` and
`X-Frame-Options` count in the page's head digest, so a link from a page under
another policy loads as a document. A rule may not set `Cache-Control`, the
cache fields CDNs obey in its place (any name ending in `-Cache-Control`, such
as `CDN-Cache-Control`, `Surrogate-Control`, `Edge-Control`), `Content-Type`,
`Content-Length`, `Content-Encoding`, `Content-Range`, `Content-Location`,
`Location`, `Vary`, `ETag`, `Last-Modified`, `Accept-Ranges`, `Allow`,
`Set-Cookie`, any `X-Templstack-` header or a hop-by-hop one
(`docs/security.md`). `Content-Language` and `Content-Disposition` pass.

Every mistake panics when `ui.Rules` is called, naming the rule: `ui.Rules: rule
1 (Path "/old"): Status 0: a redirect rule needs 301, 302, 303, 307 or 308`.
Also a method or host in `Path`, a path under `/_templstack/`, two redirect
patterns the mux finds conflicting, a wildcard `Path` does not have, one outside
the destination's path, a destination the redirect rule refuses and a header
above. A loop among the redirect rules panics too, naming its rules, found by
following each rule's destination through the rules: `ui.Rules: redirect loop:
rule 1 (Path "/a") -> rule 2 (Path "/b") -> rule 1`, and so do `/old` to
`/old?x=1` and `/{rest...}` to `/new/{rest...}`. A loop through the handler
(a destination the handler redirects back) is not seen.

Middleware or a rule: middleware is code for a directory of the tree, its
pages, endpoints, procedures and shards; rules are data for paths, pages or
not, across the site. Headers for one directory's pages fit either; old paths
with no directory, and site-wide headers, fit rules. Not there: rewrites, and
conditions on host, method, cookie or header.

## Coming from SvelteKit

| SvelteKit | Here |
| --- | --- |
| `+page.svelte` | `//templstack:page` above a templ component; the file gives the URL |
| `+layout.svelte` | `//templstack:layout` and `{ children... }` |
| `+error.svelte` | `//templstack:error` above `templ Oops(status int)` |
| `+server.js` | `//templstack:handler`, one function, with an optional method list |
| `[id]` | a page parameter `id int`, or `//templstack:param` on a directory |
| `[[lang]]` | a last parameter `lang *string` |
| `[...rest]` | a last parameter `rest []string` |
| `[id=matcher]` | a named type with `UnmarshalText` |
| `(group)` | `//templstack:group` above the package clause |
| `+page@.svelte` | `//templstack:page root` (`bare`: no layout); `//templstack:layout root` |
| `load` | nothing: the page is a Go function that fetches what it needs |

The whole page is rendered before anything is sent. Go forbids `[id]` and
`(group)` as directory names, which is why directives carry these roles.

Not there: a route table command, a rest or optional parameter before the last,
and trying another route when a typed parameter does not parse.

## Client navigation

Links to pages are followed in place, without a new document: see
`docs/navigation.md`. The page list `/_templstack/pages.js` that it uses holds the
patterns of the handler's own route tree only (`TestPageListOfATree`), so a
link to another tree's page loads as a document: `/posts/{}` for a parameter, `/files/{...}` for a
rest parameter. Handlers are not in it, except as a `!` entry for an endpoint
that a page pattern covers (`!/posts/feed` beside `/posts/{}`): never a page.
