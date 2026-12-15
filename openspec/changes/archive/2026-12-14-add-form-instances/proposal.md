# Proposal

## Why

An application reported that `Pending()` and `Error()` belong to a form's
name, not to the `<form>` on the page: in a list where each row holds the
same form, one row's submit shows busy, and its error, on every row, and
blocks the other rows. The larger frameworks keep this state per form
element.

## What Changes

- `func (f Form[T]) At(key string) Form[T]`: the instance of `f` with
  `key`, a row id. Everything a `Form[T]` offers works on an instance:
  `Attrs`, `Error`, `Values`, `Pending`, `Failed`, `Reset`, the progress
  reads, a capture in an expression, a component argument, a shard. `f`
  itself is the instance with the empty key: pages that never call `At`
  produce the same markup, requests and answers as before, byte for byte.
- A key is 1 to 128 bytes of valid UTF-8 without control characters; `At`
  panics, naming the form, for a key outside that rule and on an instance
  that already has a key.
- A submission of a keyed instance carries `_key=KEY` beside `_form=NAME`,
  without JavaScript and in place alike; a `_key` that breaks the key rule
  is a 400. The key is visitor-controlled on the way back: the server uses
  it only to match the outcome to the instance, and the form's function
  reads it with `cx.FormKey()`.
- The page rendered again after a failed submission without JavaScript
  shows the errors and values only on the instance with the submitted key.
- The browser keeps state per form name and key: a pending submit blocks
  only its own instance.
- The marker, the capture and the signal table gain a keyed form that a
  keyless one cannot be confused with: marker `[NAME, LIMIT, KEY]`, capture
  `[NAME, KEY, ERRORS]`, table entry `[NAME, KEY, ERRORS]` and table
  reference `[NAME, KEY]`.
- `uitest.Client.Submit` accepts an instance where it takes a form value.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `forms`: form instances (`At`), the key on the request, the outcome and
  the browser state per instance, the wire forms of a keyed instance.

## Impact

`ui/form.go`, `ui/formserve.go`, `ui/testwire.go`; `internal/render/form.go`,
`payload.go`, `table.go`, `tableread.go`; `rx/ref/form.go`; `browser/form.js`,
`browser/signalTable.js`; shared test data `browser/testdata/signaltable.json`;
one example; `docs/forms.md`, `docs/reference.md`. New
public API: `Form[T].At` and `Cx.FormKey` only.
