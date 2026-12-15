# Fields

`Bind(signal)` ties a form field to a signal in both directions: what the
visitor types changes the signal, and a change of the signal changes the field.
This page binds one field of each kind (text, textarea, checkbox, number,
range, select), with `BindGroup` a group of radio buttons, and with
`BindField` two fields to the fields of one struct signal. A summary reads the
signals. One page, no layout.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/fields
```

Try: change each field and watch the summary follow; type text that is not a
number into the number field and see the signal stay. View the page's source:
every field starts from its signal's value, and the textarea's content and the
selected option are written too, so the page is right before the script runs.

- `app.templ`: the page `Fields`. `Bind` on a text, number, range, checkbox,
  textarea and select field; `BindGroup(size, s)` on each radio button;
  `BindField(car, "Model")` and `BindField(car, "Year")` on two fields of one
  `Car` signal.
- `fields_test.go`: the server writes each field from its initial value, and
  each field and radio button carries a binding.

Read `docs/templates.md` (Form fields). After editing `app.templ`,
regenerate: `go run ./cmd/templstack generate examples/fields`.
