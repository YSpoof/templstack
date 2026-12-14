# Design

## Context

`add-routing` gives a route tree of templ pages and layouts with `string` and
`int` parameters and a not-found page; `add-navigation` follows links to
listed pages in place. The user compared the routing of SvelteKit, Next.js,
Astro, React Router and Nuxt and chose the forms below (decided by the user,
reviewed). Implementation in `internal/routes` is in progress.

## Goals / Non-Goals

**Goals:** the route forms real applications need, without changing how a
route is declared.

**Non-Goals:** a route table command, falling through to other routes,
data loaders.

## Decisions

### 1. The routing model stays

Directives in comments mark pages and layouts, and parameters come from Go
signatures. Go forbids SvelteKit's directory spellings such as `[id]` and
`(group)` as import paths, and one package per directory may hold several
pages, so the name of a directory or file cannot carry what a declaration
can. File names such as `+page.templ` would have been legal Go and were not
chosen: the directive already says what a file holds, and a page's file name
gives its URL segment.

There is no `load` function: a page is a Go function that reads its data
itself, and the page is rendered into memory before anything is sent, so a
failure still gives a clean error response.

### 2. One error page

`//templstack:error` above `templ Oops(status int)` replaces `//templstack:notfound`.
It renders for a path that names no page (404) and for a page whose render
fails (500, no detail on the page). The nearest error page going up the tree
from the page's directory (or, for a path that names no page, from the
deepest directory the path reaches) is used, inside the layouts of its own
directory and above; when a layout above it takes a parameter that does not
parse for the requested path, the next error page up the tree is used. An
error page that itself fails gives the plain 500, without the page header.

In a program without any error page, a path that names no page gets the
plain 404 (`http.Error`, text), and a page that fails gets the plain 500; a
plain answer never carries the page header.
`ui.NotFound(component)` inside a page stays for a page that finds its
resource missing. The response carries the page header, so in-place
navigation shows the error page.

`//templstack:notfound` is an error at generation that names `//templstack:error`.

### 3. Parameter forms

- Rest: a last parameter of type `[]string` takes zero or more segments,
  each decoded on its own; `/files` gives an empty slice. Only last, only
  once.
- Optional: a last parameter of pointer type: nil for `/docs`, set for
  `/docs/en`. Not together with a rest parameter.
- Typed: a named type whose pointer implements `encoding.TextUnmarshaler`.
  An error from `UnmarshalText` means the path names no page; there is no
  falling through to other routes. `int` keeps its canonical form. Whether a
  type qualifies is checked by the compiler through the generated file; the
  message names the type and the missing method, at the generated file's
  position (a better position is planned).

Rules as the generator's messages state them: only the last parameter may be
rest or optional; a layout cannot take them (a layout takes directory
parameters, which are always present); a directory parameter is always
present, so a page cannot take it as optional; a parameter type from another
package must be imported by the file and exported.

### 4. Groups

A directory whose package carries `//templstack:group` adds no URL segment. The
directive stands in the doc comment of the package clause of a Go file (in a
`.templ` file it is unverified). Its layout and error page still apply to the
pages inside. Two pages that come to the same URL through groups are an
error. An unknown path never selects a group directory's own level (its URL
equals its parent's); the group's error page serves the directories below
it.

### 5. Breaking out of layouts

`//templstack:page root` renders the page inside the root layout only;
`//templstack:page bare` inside no layout, so the page writes its own document.
The same words on `//templstack:layout` apply to everything below that layout:
`root` places it directly inside the root layout, skipping layouts between;
`bare` makes it the outermost layout.

### 6. Endpoints

`//templstack:handler` above `func Name(w http.ResponseWriter, r *http.Request,
params...)` serves a URL formed by the page rule exactly: a path parameter of
the function replaces the file's own segment, so `api/item.go` with
`Item(w, r, id int)` serves `/api/{id}`, as `posts/post.templ` with
`Post(id int)` serves `/posts/{id}`. No layouts. It answers all methods
unless the directive lists them (`//templstack:handler GET POST`); another method
gets 405 with an `Allow` header that also names `HEAD` when `GET` is listed
(the standard mux's answer). A parameter that does not parse answers a plain
404. Endpoints are never in the page list. A page and a handler on one path
conflict. A handler without a method list whose path is more specific than a
page's path that also matches (`/x/new` beside the page `/x/{id}`) is an
error at generation, because `http.ServeMux` cannot tell them apart; listing
the handler's methods resolves it.

### 7. Page list

An optional parameter registers both paths (`/docs` and `/docs/{}`). A rest
parameter registers `/files/{...}`, which stands for `/files` and everything
below it. The browser's matcher reads the new form.

### 8. Names

The directive `//templstack:handler` and the function names of package `on` in
`use-templ` (such as `on.Click`) are unrelated: an event handler in a
template is not an endpoint.

### 9. Conflict rules checked against the standard mux

The conflict rules between routes (patterns that differ only in parameter
names, a handler beside a more general page, `/{$}` inside a rest pattern)
were checked against `http.ServeMux` itself for every pair of 44 patterns,
so a pair the mux would refuse is an error at generation and a pair it
accepts is not.

## Later (not chosen now)

- A command that prints the route table.
- Falling through to other routes when a typed parameter does not parse.

## Risks / Trade-offs

- [Breaking `//templstack:notfound`] Applications must rename the directive and
  add `status int`. → The generation error names the new form.
- [Rest pattern in the page list] `/files/{...}` makes every path below
  `/files` a page for the browser, also paths another handler serves. → The
  page header check of `add-navigation` loads those as documents.
