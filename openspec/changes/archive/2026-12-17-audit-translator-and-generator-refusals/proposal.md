# Proposal

## Why

The audit of the translator and of the generator found constructs that
generated without an error and rendered differently on the server and in the
browser, or published what a guard keeps, or ran on a page that loads no
runtime. Each was fixed with a refusal and a test; the specs did not say so:

- `x *= y` on floats, `return append(s, x)` of a variable around a literal, and
  `Set` inside a value the server also computes, gave other results in Go and
  in JavaScript;
- `nil` for a function parameter panicked the translator; `nil` for a slice
  parameter was an empty slice at one kind of call only;
- a value whose type has a `Format` method, a reactive attribute named
  `data-srcdoc` or `x:srcdoc`, a name that is no attribute name, and a form
  path the generator never checked were written by the browser's builder
  another way than the server's;
- a `csr=false` page was not checked for the runtime when a mark or its
  package's mark covered it, and values behind conversions, Go literals and
  `templ.Join` passed unchecked;
- a component of a package whose middleware guards its code was copied into a
  public view or block, or read its handle without a marker outside the guard;
- the warning of unread fields counted what a file reads, not what the page
  renders;
- an option holding a comma stood as two options of a marker, and a trigger's
  name was not checked.

## What Changes

- Expression translation refuses the six constructs above, each with what to
  write.
- Blocks and views stop for a `Format` method, a form path not checked, a
  reactive attribute name outside the shared rule, and a guarded component
  (class `guardedCode`).
- A `csr=false` page is checked for the runtime whatever marks it; values it
  cannot check are refused behind conversions, literals and `templ.Join`; its
  `ui.Head` writes no region comments.
- The unread-fields warning counts what the page renders. A marker's option is
  one item; a trigger's name must name a trigger.

## Capabilities

### Modified Capabilities

- `expression-translation`, `reactive-structure`, `page-modes`,
  `guarded-code`, `page-views`, `templ-integration`.

## Impact

`internal/transpile` (`stmt.go`, `slices.go`, `call.go`, `funcvalue.go`),
`internal/templgen` (`blockjs.go`, `blockform.go`, `blockmarkers.go`,
`check.go`, `guards.go`, `foreign.go`, `formhandles.go`, `nojs.go`,
`nojsvalues.go`, `pagecheck.go`, `pagereads.go`, `componentreads.go`),
`internal/render` (`options.go`), `ui` (`head.go`, `pagehead.go`), `rx/ref`,
`browser/blockRender.js`, `browser/bind.js`.
