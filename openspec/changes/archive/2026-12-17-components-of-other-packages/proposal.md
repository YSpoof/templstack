# Proposal

## Why

A block or a page's view could call only components of its own package
(`components-of-other-files`). A call of a component of another package of
the same module kept the block on the server and the page without a view,
though real applications keep their shared components in packages of their
own.

## What Changes

- A block or a page's view calls `pkg.Component(args)` of another package of
  the module, built from the form the component's own package built
  (`internal/templgen/foreign.go`, `componentform.go`), the forms of every
  package of a run kept for the callers.
- A component of another module (another `go.mod`, the framework's packages,
  `templ.Raw`) or written in Go stops the block; a callee that stops is named
  in the caller's warning with its stop and its place from the module's root.
- A callee whose tables are behind middleware the caller is not under keeps
  the block on the server with a warning that names the middleware; the file
  of a block that renders such a component registers the tables it uses
  (`RegisterUses`), and the block checks, where it opens, that the request
  may load them.
- The publicity check follows a struct passed to a component of another
  package by field name (`PKGPATH.Type.Field`).
- A procedure, a stream or a resource named as an argument of a component is
  passed as its handle, within a package and across packages.
- A partial run (`templstack generate ./page`) generates a package not in the
  run in memory and refuses when that package's generated files on disk are
  not what its templates generate.
- Each generated package registers the fingerprint of the forms of its
  components (`templstack_forms_templ.go`, `RegisterForms`); a file that
  copied a form checks it at start-up and panics when the component's markup
  changed since.
- `templstack generate -explain` prints, after the route trees, a section
  per package generated: which components render in the browser; `-explain=all`
  lists every stop of each page, with the components it follows, and the
  classes of the stops.

## Capabilities

### Modified Capabilities

- `reactive-structure`: added requirements for components of other
  packages, their stops, handles passed to them, the publicity check across
  packages, partial runs and the form fingerprints.
- `page-views`: a page's view calls components of other packages; the
  components section of `-explain`; `-explain=all`.
- `guarded-code`: a block that renders components of another package.

## Out of scope

Components with children, generic components, components written in Go and
those of another module (all stop), and a procedure or resource that a
component of another package declares for itself.
