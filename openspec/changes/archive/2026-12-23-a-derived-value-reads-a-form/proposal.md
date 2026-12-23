## Why

`{{ d := rx.Derived(ctx, signup.Error("Name")) }}`, and the same with
`Failed()`, `Pending()` or `Values`, passed generation and failed the page's
render with a 500 (`ui.Form[...]: field name is unexported`): a derived
value's captures were not converted as a marker's are.

## What Changes

- A derived value reads a form or a form instance: its captures carry the form
  as a marker's do, with the errors the render shows.
- In the browser it follows the form's errors, pending and failed state in
  place.
- A span that shows a derived value over a form whose outcome the page shows
  counts in the frame digest.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-reactivity`: ADDED "Derived value over a form".

## Impact

`rx/ref/derived.go`, `internal/render/live.go`; fixtures in
`internal/coherence/blocks` and `internal/coherence/pages`. The browser
runtime is unchanged: it decodes a derived value's captures as a marker's.
