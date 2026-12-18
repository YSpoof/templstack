# Proposal

## Why

The audit of the forms found that a password reached places the visitor had
not seen it in, and that a form's descriptor reached visitors its middleware
never admitted:

- a password written as `<input type="password" { f.Field("Password")... }/>`
  was given back unless `ui.Sensitive` also named it: in member `o` of the
  page's table (the outcome of a 422 page the browser renders), in `f.Values`
  and in the descriptor; and the runtime emptied only the controls of fields
  `ui.Sensitive` named;
- a form of a guarded package written in a branch the render does not take
  published its name, upload limit, stored and sensitive field paths and what
  it refreshes, in the document and in the page a refused view navigation
  falls back to; an error page carried the descriptors of the forms of the
  route's view that had refused the visitor;
- the browser's `formField` and `errorFor` wrote a name, an id and a marker
  from any string, where the server's `Field` and `ErrorFor` panic for a path
  that is no field of the input.

## What Changes

- A field written on an `<input type="password">` takes the kind `password`,
  and each generated file registers, by the form's input type, the password
  paths its templates write (`gen.RegisterPasswords`): every form of that input
  treats them as sensitive from start-up. A password input the generator cannot
  follow stops the block or view. The runtime empties every password input
  after a 422 in place or a stay that keeps the values.
- A form's descriptor is in a page's table only for a form placed for the
  render's request; an error page's table has none of its route's view.
- `formField` and `errorFor` of the browser throw for a path outside the
  field-path grammar.

## Capabilities

### Modified Capabilities

- `forms`: passwords, descriptors, field paths.

## Impact

`internal/render` (`form.go`, `formoutcome.go`, `formvalues.go`,
`formdesc.go`, `formmultipart.go`), `ui` (`form.go`, `gen/gen.go`, `render.go`),
`internal/templgen` (`passwords.go`, `forms.go`, `blockform.go`,
`componentform.go`, `rewrite.go`), `browser` (`form.js`, `formRender.js`),
`rx/ref/form.go`.
