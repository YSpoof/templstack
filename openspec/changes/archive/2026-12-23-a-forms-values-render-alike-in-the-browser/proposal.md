## Why

After a failed submission the browser could not render what the server's 422
page shows: an answer in place carried only the errors, and with the default
setup the page's table carried no values, so a block or an expression over
`f.Values` or `f.Field` fell back to the initial values.

## What Changes

- A 422 answered in place carries member `o` (texts and input) when the runtime
  asks with `X-Templstack-Values`; without the header the body is as before.
- A 422 page's table carries `o`, also with the default setup, where the
  browser may render the form's values.
- The browser holds the failed submission as state: what reads it follows each
  answer.
- Member `o` leaves out every password input however written: hand-written
  names are registered as sensitive, an unreadable name or type withholds the
  values of the page with a note, the rendered page is scanned form by form,
  and the runtime names what only the page knows, by name, for as long as the
  page lives.
- Development logs a value that travels without a rendered control.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `forms`: MODIFIED the answers to the runtime, reading values, `ui.Again`,
  sensitive fields, the outcome in the page's table, password inputs, optional
  values and the browser's builder; ADDED the header, the browser's render
  after a failure, the three password rules and the development notice.

## Impact

`internal/render/formoutcome.go`, `internal/render/passwordscan.go`,
`ui/formserve.go`, `ui/formoutcome.go`, `ui/form.go`, `ui/gen/gen.go`,
`rx/ref/forms.go`, `browser/form.js`, `browser/formRender.js`,
`internal/templgen/literalpasswords.go`, `cmd/templstack/withheld.go`, `browser/formPasswords.js`, `browser/bind.js`,
`ui/render.go`, `rx/ref/derived.go`. A
submitter's own input, hidden fields and unmarked tokens included, and what
`ui.Again` is given, now reaches their browser in more cases.
