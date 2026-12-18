# Field component

A sign-up form whose fields are rendered by shared components: a text input,
a textarea, a select and a checkbox, each with its label, the error text, the
`input-error` class, `aria-invalid` and `aria-describedby`, which names the
error element, always there and hidden while empty; `aria-invalid` is written
`"true"` or `"false"`, since a bare one means false. The field's name is a
parameter, `Address.City` a nested one, and so is the element id, `""` for
the name, so a page that renders one name twice keeps its ids unique.
`OptionsField` takes its plain options (id, name, label) in one struct. The page has no inline style:
`styles/app.css` is built into the linked stylesheet, so it works under
`style-src 'self'`. It works without JavaScript and is submitted in place with it,
where the error state follows each answer.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/field_component
```

Try: press `Sign up` with the fields empty: every control turns red, with
its error under it. Fill in all but the email: only the email stays red.
Then turn JavaScript off in the browser and do the same: the page comes back
with status 422, the same errors and what you typed, the chosen plan and the
ticked box too.

- `field.templ`: `Field` (text input), `TextAreaField` (a textarea bound to a
  signal: the generator writes `BindContentRef` there, and the content is
  the initial value), `SelectField`, `CheckboxField`, and `fieldError`, the
  error element they share. Every expression that reads `f.Error(name)`
  captures the form and the name. The id of a control comes from
  `fieldID`, a Go function the browser translates; a component never writes
  its parameters. `OptionsField(f, o FieldOptions, value)` does the same with
  the options in one struct of plain values and the form and the bound signal
  as parameters of their own: a struct holding a form or a signal is no value
  the browser can build.
- `app.templ`: the page, rendered by the browser as by the server; the values
  come from `signUp.Values(...)`, the welcome from `Query(ctx, "welcome", "")`
  and the plans from the resource `plans`.
- `signup.go`: the input type, the form, `fieldID` and the resource `plans`.
- `styles/app.css`: the example's two rules; `styles_templstack.css` and
  `styles_templstack.go` are generated from it.
- `field_component_test.go`: the 422 page with the error state, the error
  text and the values of all controls, the JSON errors of a submission in
  place, the expressions and markers of each control that read the form's
  errors, the ids, and the linked stylesheet.

Read "Shared field components" in `docs/templates.md`. After editing,
regenerate: `go run ./cmd/templstack generate examples/field_component`.
