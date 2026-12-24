## Why

The warnings of a value read once say that the browser keeps the first render's
value where it renders again. The browser renders nothing of a `csr=false` page
again, so there they said nothing to act on: a sign-in page without the runtime
that gave a form's error to a component was warned.

## What Changes

- Generation says none of three warnings (a form read given to a component, a
  resource read given to a component, a value declared from state) in a
  `csr=false` page that no other markup of its package places, nor in an
  unexported component that such a page places and only such functions do.
  A component no `csr=false` page places keeps them, in a cycle too, and only
  the generated route handler's calls are left out.
- Where one of them stays in markup that another page may show, its text ends
  with a clause saying that there is nothing to do where every page that shows
  it is marked `csr=false`. A page with the runtime and an error page keep the
  text they had.
- Only the uses in the package are seen: a `csr=false` page that another
  package places, or mounts with `ui.Page`, on a page with the runtime is not
  detected.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `templ-integration`: ADDED "A value read once is not warned where the browser
  renders nothing"; MODIFIED "A declaration from state that the browser does not
  follow is warned".
- `resources`: MODIFIED "Warnings about resource reads".
- `forms`: ADDED "A form's state given to a component as a value is warned"
  (no requirement stated this warning).

## Impact

`internal/templgen/quiet.go`, `internal/templgen/implicitreads.go`,
`internal/templgen/resources.go`, `internal/templgen/staledecl.go`,
`internal/templgen/templgen.go`, `docs/forms.md`, `docs/reactivity.md`,
`docs/resources.md`, `docs/pageviews.md`. Specification only: no code is changed
here.
