# Field component

A sign-up form whose fields are rendered by shared components: a text input,
a textarea, a select and a checkbox, each with its label, the error text, the
`input-error` class, `aria-invalid` and `aria-describedby`, which names the
error element, always there and hidden while empty; `aria-invalid` is written
`"true"` or `"false"`, since a bare one means false. The field's name is a
parameter, `Address.City` a nested one, and so is the element id, `""` for
the name, so a page that renders one name twice keeps its ids unique.
`OptionsField` takes its options in one struct. The page has no inline style:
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
  captures the form and the name. `OptionsField(o FieldOptions)` does the
  same with the form, the name and a bound signal in one struct: each
  expression captures the field paths it reads, `o.Form`, `o.Name`.
- `app.templ`: the page; the values come from `signUp.Values(...)`.
- `signup.go`: the input type and the form.
- `styles/app.css`: the example's two rules; `styles_templstack.css` and
  `styles_templstack.go` are generated from it.
- `field_component_test.go`: the 422 page with the error state, the error
  text and the values of all controls, the JSON errors of a submission in
  place, the expressions and markers of each control that read the form's
  errors, the ids, and the linked stylesheet.

Read "Shared field components" in `docs/templates.md`. After editing,
regenerate: `go run ./cmd/templstack generate examples/field_component`.
