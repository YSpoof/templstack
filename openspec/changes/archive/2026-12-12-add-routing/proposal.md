# Proposal

## Why

A page can be written and served, but each one has to be mounted by hand and
has no shared layout. The framework's promise is that the directory tree is
the route table. This change adds that: pages, layouts and path parameters
found from files and directories, and one generated handler for the whole
application.

## What Changes

- A route tree starts at the directory that holds `app.templ`. That file is
  the page for `/` and normally holds the root layout, as in Topcoat.
- Inside the tree, a file name is a URL segment and a directory name is a URL
  segment. Each directory stays an ordinary Go package.
- A templ component marked with the directive comment `//templstack:page`
  directly above `templ Name(params)` is the page of its file. A component
  marked `//templstack:layout` renders `{ children... }` and wraps every page of
  its directory and of the directories below.
- Path parameters are parameters of the page component, of type `string` or
  `int`; a page takes no context parameter. A parameter turns the file's
  segment into a parameter with that name and type. A directory becomes a
  parameter through `//templstack:param name type`.
- The generator writes one function, `Handler()`, into the root package. It
  routes every page, nests the layouts around the page through templ's
  children, reads and converts parameters from the request, answers 404 for
  unknown paths and serves the framework's browser files.
- The handler registers the tree's page patterns, so the browser follows
  links to the application's pages in place (change `add-navigation`).
- A not-found page: a component marked `//templstack:notfound` in the root
  package.
- The example application moves to this structure.

Not in this change: layout groups, catch-all segments, API routes (ordinary
`net/http` handlers can be mounted beside `Handler()`), guards, redirects
through errors, client-side navigation.

## Capabilities

### New Capabilities

- `routing`: how files and directories become URLs, how pages, layouts and
  parameters are declared, and what the generated handler does.

### Modified Capabilities

None.

## Impact

- Depends on the change `use-templ` (templ components, `ui.Page` taking a
  `templ.Component`, `templstack generate` on `.templ` files).
- Code: `internal/routes` (exists on this branch for the old signatures) is
  moved to templ components; `cmd/templstack generate` runs it after template
  generation; `examples/hello` is restructured.
- Public API: directive comments `//templstack:page`, `//templstack:layout`,
  `//templstack:param`, `//templstack:notfound`; generated `Handler()`.
- Dependencies: none beyond templ.
