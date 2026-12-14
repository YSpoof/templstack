# Proposal

## Why

Links to pages are written by hand as strings, such as `"/posts/" +
strconv.Itoa(id)`. A page that is renamed, moved or given another parameter
leaves those links broken, and nothing finds them before a visitor does. The
route generator already knows every page's URL and parameters, so it can
write the links as Go functions and let the compiler find the broken ones.

## What Changes

- New directive `//templstack:links` above the package clause of a package
  of the route tree that holds no pages, for example `links/links.go`. The
  generator writes `links_templstack.go` into that package.
- One function per page, and per endpoint that answers `GET`, named from the
  page's directory path in CamelCase and its function's name, such as
  `PostsPost(id int)`, returning `templ.SafeURL`. Parameters come in URL
  order with the page's types; an optional parameter is a pointer, a rest
  parameter `...string`.
- Every segment is escaped; a value the page's handler would refuse makes
  the function panic, naming the function and the parameter.
- A typed parameter whose type is declared in a package that holds pages is
  taken through a type parameter constrained to `encoding.TextMarshaler`;
  such a type needs `MarshalText` beside `UnmarshalText`.
- Errors at generation: a second links package, a marked function or a
  directory parameter in the links package, the directive in the root
  package, two pages with one link name, a name of the links package that
  the generated file declares or imports, and an import cycle through a
  parameter type's package.
- `templstack generate` writes and removes `links_templstack.go` with the
  route tree, whole or not at all; the development loop ignores the file as
  it ignores `routes_templstack.go`.

Not in this change: query strings and fragments in links; links to the
browser files; a link function per layout or error page.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `routing`: typed links, their package, names, parameters, escaping,
  errors, and how the generated file is written and removed.
- `dev-command`: the development loop ignores `links_templstack.go`.

## Impact

- Code: `internal/routes` (directive, checks, a second emitter),
  `internal/templgen/routes.go` (the links file with the tree's output, the
  imports of packages outside the tree), `cmd/templstack` (writing,
  providing and removing the file).
- Public API: the directive `//templstack:links`; the generated functions.
- Documentation: `docs/routing.md` section "Typed links", one line in
  `docs/reference.md`.
- Existing generated output stays byte-identical for trees without the
  directive.
