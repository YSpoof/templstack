# Design

## Context

`use-templ` gives templ templates, one generate command and `ui.Page` taking
a `templ.Component`. The user decided earlier that routing follows Topcoat: a
file or directory name is a URL segment and each route directory stays a
normal Go package. The user set the templ form of pages and layouts on
2026-12-12 (`docs/context.md`, decision 24, "Routing on templ"). The other
details below were decided without the user **(unreviewed)** and are listed
in `docs/context.md`.

Verified earlier on this machine: an import path cannot contain `[`, and a
directory starting with `_` is skipped by `./...`. Both rule out SvelteKit's
and Topcoat's parameter and group spellings as directory names.

What exists: package `internal/routes` on this branch implements discovery,
the checks and the emission of `Handler()` for templ components, with tests
and golden files (commits `eb88fc2`, `c22467e`, `76f8027`, `0da91c4`,
reviewed). It reads Go syntax only and takes the source name of each file
and the root from its caller. Not done: the wiring into `templstack generate`
(root by `app.templ`, generated Go from memory, positions mapped to `.templ`
files), `ui.Wrap`, the example and the documentation.

## Goals / Non-Goals

**Goals:**

- The route table can be read from the tree and the component signatures; no
  registration code written by hand.
- Generated routing is plain `net/http`: one `http.ServeMux`, patterns of the
  standard library.

**Non-Goals:**

- Layout groups, catch-all segments, guards, API routes, redirects, trailing
  slash handling. Each needs its own decision.

## Decisions

### 1. Directives mark pages and layouts

Go's way to annotate a declaration is a directive comment (`//go:embed`,
`//go:generate`). `//templstack:page` plays the part of Topcoat's `#[page]`. The
component name stays free, so several pages can live in one package.

In a `.templ` file the directive is the line directly above `templ
Name(params)`. A directive separated from its declaration by a blank line is
an error. templ removes a blank line between a comment and a `templ` block
when it generates, so in a `.templ` file the directive still attaches; this
was read from templ's source and is not tested. templ copies the comments above a `templ` block into the doc
comment of the generated function (second spike round), so discovery reads
the directive from the generated Go like from a plain `.go` file.

Alternative: a naming convention (the component named after the file is the
page). Rejected: a component `Sidebar()` in `sidebar.templ` would silently
become the page `/sidebar`.

### 2. Parameters come from the signature

`templ Post(id int)` in `posts/post.templ` serves `/posts/{id}`. The file
name is then only a name for people, as in Topcoat, where `posts/id.rs`
serves `/posts/{post_id}` because of its declaration. The type converts the
value; a failed conversion is a 404. A page has no context parameter: templ
passes `ctx` to every component, and `State(ctx, ...)` reads the render
context from it.

A directory needs its own declaration because several files share it:
`//templstack:param name type` in any file of the directory. Components below ask
for the value by declaring a parameter of that name.

### 3. Layouts render templ's children

A layout is `templ Layout(params) { ... { children... } ... }`. It takes no
view parameter; the page arrives as templ's children through the context.
This is templ's own composition, so a layout is also usable by hand as
`@Layout() { ... }`.

### 4. Discovery after template generation

Route discovery reads Go syntax: the ordinary `.go` files of each directory
and the generated `*_templ.go` source of its templates, from memory, so the
tree does not have to be generated first. A page may therefore also be
written in plain Go as a function returning `templ.Component`. Directives are
read from the doc comment of function declarations and from any comment for
`//templstack:param`.

Each file keeps its source name (`about.templ`), which gives the URL segment.
Errors in generated Go are mapped back to the `.templ` position through
templ's source map, as `use-templ` does for its own errors.

Signatures are checked syntactically (result `templ.Component`, parameters
`string` or `int`); the Go compiler then checks the generated calls for real.

### 5. Generated handler

`routes_templstack.go` in the root package, in outline:

```go
func Handler() http.Handler {
	templstackMux := http.NewServeMux()
	templstackMux.Handle("GET /{$}", templstackui.Page(func(r *http.Request) templ.Component {
		return templstackui.Wrap(Layout(), Home())
	}))
	templstackMux.Handle("GET /posts/{id}", templstackui.Page(func(r *http.Request) templ.Component {
		v1, ok := templstackInt(r.PathValue("id"))
		if !ok {
			return templstackNotFound()
		}
		return templstackui.Wrap(Layout(), templstackui.Wrap(templstackr1.Layout(), templstackr1.Post(v1)))
	}))
	templstackAssets := templstackui.Assets()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. unclean path: 307 to the clean path, any method
		// 2. /_templstack/ and /_templstack: browser files
		// 3. no page under GET: not-found page, any method
		// 4. otherwise the mux
	})
}
```

`ui.Wrap(outer, inner)` renders `outer` with `inner` as its templ children.
The standard mux gives static-over-parameter precedence, `HEAD` for `GET`
patterns and 405 for other methods; because an `int` value is converted
inside the page, after the mux matched, a wrong method gets 405 whatever the
value. A path that no page matches under `GET` gets the not-found page for
every method; registering it on `/` would match every method and keep the mux
from answering 405.

Clean paths first: the mux would redirect an unclean path itself, but only
for paths it routes; doing it first means no unclean name reaches the browser
files or a page. The browser files are served before the mux because their
pattern has no method, and beside a page pattern that starts with a
parameter (`GET /{name}/posts`) neither would be more specific, so the mux
would refuse the second. The prefix without its slash goes to them as well,
so a root parameter page never sees the value `_templstack`.

`int` values match only in canonical decimal form (`strconv.Itoa(v) == s`),
so each page has one URL per value.

The root package imports the packages below it; a route package that imports
the root is an error at the import, since it would be a cycle. The generated
file declares `Handler` and names starting with `templstack` and imports `http`,
`strconv`, `strings`, `path` and `net/url` (as `url`), so those names are reserved in the root
package. A directory without Go files still contributes its segment; only
its subdirectories hold pages.

The page patterns are registered with `ui.RegisterPages` in a package
initializer of the generated file, so registration happens once, at program
start: a program that links a route package but never calls `Handler()` still
serves its list, and calling `Handler()` twice registers nothing twice.

Not found: `templstackNotFound()` returns `ui.NotFound(...)` around the not-found
component wrapped in the root layout, or a plain 404 page when there is none.
`ui.NotFound` and the status read by `ui.Page` exist (`use-templ` moves them
to `templ.Component`).

### 6. Command

`templstack generate` generates templates per directory, then, for each directory
holding `app.templ`, discovers the tree and writes the handler. Route errors
are reported like template errors, with file, line and column.

## Risks / Trade-offs

- [Syntactic signature check] An alias for `templ.Component` is not
  recognized. → The error says which form is expected.
- [Directive placement depends on templ] The directive works because templ
  copies comments above a `templ` block into the doc comment. → A test
  generates a marked component and fails if a templ upgrade drops it.
- [Everything imported by the root] The root package imports every route
  package, so the whole application compiles as one unit. → Fine at this
  size; that is also how Topcoat's module tree works.
- [No trailing slash handling] `/posts/` is a 404. → Later decision.

## Open Questions

- Marker for layout groups.
- Catch-all segments.
- Whether `//templstack:param` in a `.templ` file survives templ's generation in
  every place a comment can stand, or must be written in a `.go` file.
- Whether a layout that never writes `{ children... }` is an error at
  generation.
