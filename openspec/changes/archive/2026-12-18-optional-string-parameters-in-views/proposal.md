# Proposal

## Why

A page whose last parameter is optional (`templ Docs(lang *string)`, nil when
the address leaves its segment out) had no view: a pointer does not travel, so
the page stayed on the server, as did every page that linked to it with the
generated link function of an optional parameter.

## What Changes

- The last page parameter of type `*string` travels to a view as `null` or a
  string (descriptor `?t`, code `o`); the generator gives the page a view, the
  server writes the payload entry `null` for nil, and the browser reads it from
  the address on both patterns of the route.
- The translator compares it with nil (`p == nil`, `p != nil`), dereferences it
  (`*p`, nil panics as in Go, so the navigation goes to the server) and passes
  it on to components and functions that take a `*string`, `nil` included
  (`null`, in views and in blocks).
- It refuses what would tell a pointer from its value or hold one where only
  values go: comparing two optional strings, `&s`, `*p = …`, a `*string` in a
  struct, a slice or a signal.
- Any other optional or typed parameter (`*int`, `*Code`, a named type) keeps
  the page on the server, with a message that says what a view takes.
- The generated link function of an optional `*string` parameter is written
  with `templstackOptionalString`, which the browser translates, so such a link
  runs in the browser with the same URLs and refusals.

## Capabilities

### Modified Capabilities

- `page-views`: the page check's parameter types, the optional string in a view.
- `expression-translation`: capture type `?t`, optional strings in expressions,
  typed links of an optional `*string`.
- `browser-runtime`: the wire's optional string.

## Impact

`browser/wire.js`, `browser/expr.js` (`deref`), `browser/navigateView.js`
(`readParams`), `internal/transpile` (`optionalKind`), `internal/render/payload.go`,
`rx/ref/captures.go`, `internal/routes/emit_links.go`
(`templstackOptionalString`), `internal/templgen/pagecheck.go` and
`blockcalls.go`. Generated files change (route goldens, page views): a module
is generated in one run.
