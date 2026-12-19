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
`/books/{id}`. These addresses end without a slash; a tree may choose to end
them in one (Trailing slash).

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
`_form`, and any other method, gets 405 once the page's middleware handed it
on, as a path that names no page gets its 404; from another site, an unsafe
method gets 403 before any middleware.

A Go page function runs before its layouts render: a check a layout makes,
such as a sign-in guard that renders `@ui.Redirect(...)`, comes after the
function's eager work. Do the check in the function as well, or keep the work
lazy, inside the component it returns (`docs/server.md`, Redirects).

`//templstack:server` in a page's doc comment, beside `//templstack:page`,
keeps the page rendered by the server only: it gets no view
(`docs/pageviews.md`). Above a package clause it covers the pages of that
directory, not those below. Words after it, on the same line, are its
reason: `//templstack:server reads the session`. A page that is not
universal must carry it (`docs/structure.md`, "The universal rule");
`todo:` starts the reason `templstack generate -mark` writes. In the doc
comment of a component it keeps the component out of the browser's renders
(`docs/pageviews.md`). Placed where it marks nothing, `templstack generate`
reports `//templstack:server marks a page or a component: put it in the doc
comment of one, or above the package clause`.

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
segments: `a`, `b`, `d e`); `/files/` is the other form of `/files`
(Trailing slash); each segment is decoded on its own. A more specific page wins:
`files/new.go` owns `/files/new`; `/files/new/x` is the rest page. On an index
page (`wiki/index.go`) it takes the directory's URL and everything below.

**Optional parameter.** `golden/tails/docs.go`: a last parameter of pointer type
may be missing, and is `nil` then: `func Docs(lang *string) templ.Component`
serves `/docs` and `/docs/en`, not `/docs/en/more`; `/docs/intro` belongs to
`docs/intro.go`. `posts/post.go` has `func Post(id int, page *int)`: `/posts/7`
and `/posts/7/2`. A page whose optional parameter is a `*string` renders in the
browser too (`docs/pageviews.md`); one of another type stays on the server.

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
The root layout of `examples/page_head`, in `app.templ`, holds the whole document, with
`@ui.Scripts()` in the head and the default title and description in a
`@ui.Head()`; a page's own `@ui.Head()` renders later, inside
`{ children... }`, and wins (`about.templ`; `docs/templates.md`). A
directory holds at most one layout.

The generated handler puts the page (or error page) inside its layouts as the
page region (`ui.PageRegion`), or, without a layout, inside the framework's
default document (`ui.Document`, `docs/layouts.md`): a navigation in place to a page whose layouts
render the same replaces the page alone, and the layouts stay on screen with
their state; one to a page of other layouts, or whose layouts render
differently, replaces the body (`docs/layouts.md`;
`examples/layouts`, its sidebar). A support package of its own
(`routes.Config.SupportPath`) provides `PageRegion(page C) C` and
`Document(children C) C` beside `Wrap`.

**Breaking out.** `golden/groups`. `//templstack:page bare` renders a page inside no
application layout, in the framework's default document (`print.go`); `//templstack:page root` inside the root layout only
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
one, exported below the root. For a path that names no page, any method,
the directory whose URL starts the path decides: where two such directories
differ at a segment, the one with the literal there wins over the one with a
parameter (as the mux prefers it), else the deeper one; none: the nearest above.
The error page and the middleware of an unknown path are always those of the same
directory (`golden/guardbeside`: `/admin/reports/x` is `admin`'s, not that of
the parameter directory `{team}/reports` beside it). The
page renders inside the layouts of its directory and above, with status 404. A
page that fails (an error or a panic; the log has it, the page none) gets the
nearest error page from its own directory, with status 500. A layout that cannot
take a path's parameter is skipped with its error page: `/shop/abc/nothing` gets
that of `shop`, not of `shop/item` (`golden/errorpages`). A middleware that
refuses with `ui.ErrorPage(w, r, status)` gets the error page of its own
directory or the nearest above, inside the layouts above it, never one of a
directory below (`docs/middleware.md`, What a guard answers a navigation in
place).

Two directories that are not groups and give one URL (`my_admin` and `my-admin`
are both `/my-admin`; also through a group, or parameters of other names) with
other error pages or other middleware are a generation error: which one an
unknown path below the URL reaches would depend on their names. The message
reads `directory my_admin has the URL /my-admin, as directory my-admin has, but
other middleware serves it, so which one runs for an unknown path below
/my-admin would depend on the directories' names: put the middleware in a
directory above both, or give one of them another URL`; for error pages, `but
other error pages serve the paths below it`.

An error page cannot be `bare`: `//templstack:error` takes no arguments, and the
page renders inside the layouts of its directory and above. For one without the
root layout, put the pages in a group directory with its own
`//templstack:layout bare` and `//templstack:error`; the pages that fail there
get it, an unknown path still the root's (`golden/groups/shop` shows a group
with a layout and an error page).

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
unless `ui.TrustOrigin` admitted its origin; a trusted origin's request
reaches only endpoints: at a page, a path that names no page or a method an
endpoint does not take, one its browser marks cross-site gets 403 as from
any other site. A client that is not a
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

## Middleware

Middleware, a function marked `//templstack:middleware` that guards a directory
and those below it, has its own page: `docs/middleware.md`.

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

In a tree with `//templstack:slash` (Trailing slash) every link ends in `/`,
added after the checks below, but the root's, `/`, and those of file-like
routes: `PostsPost(7)` is `/posts/7/`, `Docs(nil)` `/docs/`, `Files("a")`
`/files/a/`, a `robots.txt.go` endpoint's `/robots.txt`.

Parameters come in URL order, with the page's types; a directory parameter
that the page does not take is a parameter of its link all the same, since
the URL holds it. Every value is escaped (`UsersUserLikes("a b?#%é")` is
`/users/a%20b%3F%23%25%C3%A9/likes`), and the page receives it unchanged. A
link returns only a URL that the tree's handler serves with the page it
names and the same values; otherwise the function panics, naming itself and
the parameter, and its doc comment says when:

- a `string` or rest value that is empty, `.` or `..`, or holds `/`, `\` or a
  NUL byte;
- a typed value whose `MarshalText` fails or returns an empty text, `.`, `..`
  or `/`, or a text that the type's `UnmarshalText` refuses (a typed text may
  hold `/` or `\`: it is escaped and arrives unchanged);
- a value that gives a URL a more specific route serves: `Post(slug)` at
  `/{slug}` beside the page `/docs` panics for `"docs"`, as `Files(path...)`
  beside `files/new` does for `Files("new")`;
- a URL whose path starts with the segment `_templstack`, which the
  framework's browser files serve: `Post("_templstack")` or a root rest link
  `Home("_templstack", "x")`; a typed `"_templstack/x"` is one segment,
  `/_templstack%2Fx`, and reaches the page.

The panic's message names the value escaped, `UsersUserLikes: parameter user
is "a%2Fb" (escaped), which names no page`. A link of `string`, `int`, rest
and `*string` parameters runs in the browser too, with the same URLs and
panics; one of a typed parameter, or an optional one of another type, does
not (`docs/functions.md`, "Functions of other packages").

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
`Handler()` (timeouts: `docs/deploying.md`);
`templstack dev` regenerates and restarts on every change.

`Handler()` serves paths from the root, `/_templstack/` included, so mount it
at `/` of an outer `http.ServeMux` to serve other routes beside it; the more
specific pattern wins. The application's own scripts, stylesheets and media
go there as a `ui.Files` set, `mux.Handle("/static/", assets.Static)`, with
content-hashed addresses (`docs/files.md`):

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })
mux.Handle("/", Handler())
server := &http.Server{Addr: *addr, Handler: ui.Hosts(mux, *addr), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
```

`ui.Rules` (`docs/rules.md`) around such a mux redirects a path that is not
in its canonical spelling before any rule or handler sees it. A
handler of the application mounted beside the tree without `ui.Rules` sees
paths as sent (`GET /%68ealthz` reaches `/healthz`): compare the canonical
form, or route by `Serves`.

An application with a router of its own, which routes by raw path and has no
`http.ServeMux`, asks the tree before it hands a request over: `Serves(r)`,
declared beside `Handler()`, reports whether the tree has something of its own
for r's path, a page, an endpoint or a path under `/_templstack/`, so that no
hand-written list of prefixes is kept (`examples/routing/legacy.go`):

```go
tree := Handler()
if Serves(r) {
	tree.ServeHTTP(w, r)
} else {
	old.ServeHTTP(w, r)
}
```

The method does not decide: a path the tree has under another method is the
tree's, which answers 405; except the slash form of a path whose route under
the request's method has no slash form, where `Serves` is false, as
`Handler()` answers 404. An unclean path is answered as its clean form, to
which `Handler()` redirects, and so is the other form of a page's address
(Trailing slash); `/robots.txt/` of a slash tree is not the tree's. A path
whose value does not convert, as
`/books/two` for an int, matches the page, so it is the tree's, and the tree
answers its 404. `Serves` runs no middleware, looks at neither the host nor
development mode, reads no body and has no effect: any goroutine may call it
(`TestServes`, `internal/routes/handlertest`).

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

Route packages cannot import the root package, which imports them all. Put
`storeKey`, `StoreFrom` and `withStore` (exported, as `WithStore`) in a
package of their own in the tree that holds no page, `env` for example: the
root package and every route package can import it. Then serve
`env.WithStore(store, Handler())`. `TestOuterContext`
(`internal/routes/handlertest`) runs both around a generated handler, whose
page and procedure read the value (`golden/realctx`); `ui/mount_example_test.go`
compiles the snippets.

## Errors

Every route error is `file:line:column: message`, in the `.templ` file for a
component in templ. Besides those above: `URL /posts of page Index conflicts
with URL /posts of page Posts at posts.templ:6`. The root package may not
declare `Handler`, `Serves`, `ServiceWorker`, `http`, `strconv`, `strings`,
`sync`, `path` or `url`, nor a name
starting with `templstack`: `the root package declares Handler, which the generated
routes_templstack.go declares or imports: rename it`. A route package may not import
the root package, which imports every route package (`testdata/errors/cycle`).

## Requests

The handler answers `GET` and `HEAD` on a page's URL, and `POST` for a form
submission (`?_form=NAME`, `docs/forms.md`); `templstackPage` registers both.
Any other method there gets 405, and so does a `POST` without `_form`, also
with a wrong parameter type (`POST /posts/abc`), behind the page's
middleware. The other form of a page's
address is redirected (Trailing slash). Any other path gets the error page.

Each path has one canonical spelling, the normal form of RFC 3986 (section
6.2.2) for every segment between slashes: escapes in upper case, an escape of
an unreserved character (letter, digit, `-`, `.`, `_`, `~`) decoded, every
other escape and raw character left as it is, but an escaped `.` or `..`
segment kept escaped (`%2E`, data as the mux reads it); then the path cleaned
(no `.` or `..` element, no repeated slashes). A request in another spelling is
redirected first, for every method, with 307 to the canonical one, query kept,
in one step: `/posts/../%61bout` goes to `/about`, `/caf%c3%a9` to
`/caf%C3%A9`. Reserved characters raw and escaped are both canonical and give a
parameter the same value (`/tags/a$b`, `/tags/a%24b`), so links of typed links,
`url.PathEscape` and `encodeURIComponent` are served without a redirect, while a
literal segment, only letters, digits, `-`, `.` and `~`, has one spelling.
An encoded slash stays inside its
segment, so `/a%2Fb` is never the page `/a/b`, `/%2F` names nothing and
`/_templstack%2Fx` is not the browser files; a malformed escape (`/%zz`) gets
400 from `net/http`. The prefix `/_templstack/`, with or without its slash,
belongs to the browser files and is never given to a page. The request target
`*` (`OPTIONS *`) is not redirected; it gets 400.

A rule of the application's own that runs before the handler and reads the
path (an allowlist, a method rule) compares the canonical spelling, or asks
`Serves` and lets the handler redirect first. `ui.Page` and `ui.Assets`
mounted on a mux of the application's own get no redirect: `ui.Assets` serves
its names under their plain spelling only, and a page behind `ui.Page` sees
whatever spelling that mux let through.

## Trailing slash

A tree's page addresses end without a slash. `//templstack:slash` above the
package clause of a file of the root package (in `app.templ`, the comment
above `package main`) makes them end in one (`examples/slash`). The other form
of a page's address answers 308 to the tree's form, for every method, query
kept, so even a form posted by hand to it arrives:

| Request | Default | `//templstack:slash` |
| --- | --- | --- |
| page, the tree's form | `/about`: 200 | `/about/`: 200 |
| page, the other form | `/about/`: 308 to `/about` | `/about`: 308 to `/about/` |
| endpoint | as declared only | `/api/x` and `/api/x/`, no redirect |
| file-like route | page `/feed.xml/`: 308 to `/feed.xml`; endpoint as declared | `/robots.txt` only; `/robots.txt/` is a 404 |
| rest page `/files/{p...}` | `/files/a/`: 308 to `/files/a` | `/files/a/b`: 308 to `/files/a/b/`, value `[a b]` |
| `/`, an unknown path | unchanged; the error page, no redirect | the same |

A route is file-like when the last segment of its address is a name holding a
dot (`robots.txt.go`, `feed.xml.templ`); one with a rest or optional
parameter is not. The final slash is the form, never part of a value:
`/files/` is `Files` with no segment. Middleware, pages, endpoints and a
form's action see the address as sent (`r.URL.Path` is `/about/`), with the
path values, so a form posts to the slash address and returns there;
`r.Pattern` shows the pattern without the slash (`GET /about`). Typed links
follow the form (Typed links); `Serves` is true for both forms of a page; the
page list, and so the browser, is the same in both (`docs/navigation.md`). The
directive outside the root package, with words or twice in a tree is an error
(`testdata/errors/slash`). Each tree has its own form: two trees of one
program may differ (`golden/slash`, `handlertest/slash_test.go`).

An endpoint of a slash tree has two addresses: authorize by directory
middleware or `r.Pattern`, never by comparing `r.URL.Path` exactly, and give
a header rule for an endpoint both paths (`/api/x` and `/api/x/{$}`). The
route is looked up under the request's method first: a `POST` endpoint
`/posts/hook` beside the page `/posts/{id}` answers `POST /posts/hook` and,
in a slash tree, `POST /posts/hook/`, without a redirect (`golden/postbeside`
in a default tree: `POST /posts/hook/` is a 404).

The redirect of a page's other form is answered behind the page's own
middleware, with its pattern and path values, after the checks of a page's
`POST` (`internal/routes/emit.go`, `Handler`, `templstackAnswer`): for a visitor the
middleware refuses, a page's other form and an unknown path get the same
answer (`docs/securityanswers.md`, Refused names, unknown names and pages); for a visitor it admits, the 308. A
public tree answers as before; its middleware also runs for the 308, so a
header it sets is on the redirect too. Page addresses under a guarded
directory are not secret: the tree's `/_templstack/pages.js` lists every page
pattern of it, guarded ones included. What a page shows is what the
middleware guards.

The 307 to the canonical spelling (Requests) comes first, before any
middleware, for every path alike, so it tells no page; the form is applied
there: `/%61bout` in a slash tree is a 307 to `/about`, then a 308 to
`/about/`; one redirect when the spelling or the form alone changed. The runtime's navigation in place gets the
framework's redirect answer instead, 204 with `X-Templstack-Redirect`, and
follows it in place. A path holding an encoded slash or dot is never
redirected for its form. A value that does not convert is found inside the
page, after the redirect: `/posts/abc` of a slash tree goes to `/posts/abc/`,
the 404.

A tree without the directive changed with it in exactly these points: a
page's slash form (`/about/`, `/files/`) answers 308 for every method where
it was the error page with 404, behind the page's middleware; `Serves` is true for it; and the 307 to the canonical spelling answers
a navigation in place with 204 and `X-Templstack-Redirect`, and every redirect
of the handler carries `Vary: X-Templstack-Navigate`. The runtime itself never
fetches another spelling in place (`docs/navigation.md`): it loads it as a
document, whose 307 the browser follows to the canonical address.

A 308 stays in browsers for good: changing the form of a deployed site leaves
its visitors with the old redirect, which loops with the new one until their
cache forgets it. Choose once. `ui.Page` mounted on a mux of the application's
own gets no form handling. `ui.Rules` does not know the form: a rule matches
the path as sent and runs before the handler, so write rule paths and
destinations in the tree's form; under `ui.Rules`, a path in another spelling
and the other form gets two redirects, the rules' 307 and then the handler's
308. A redirect rule from a page's address to its other form loops with the
handler's 308.

## Redirects and headers by path

Old paths, and headers for parts of the site, are a list of rules around
the handler: `ui.Rules`, in `docs/rules.md`.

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
| `trailingSlash: 'always'` | `//templstack:slash` above the root's package clause |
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
