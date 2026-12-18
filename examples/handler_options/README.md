# Handler options

Options follow a handler's function and change how the browser runs it: stop
the default action or the bubbling, run once, filter by target, key or place,
wait before running. A binding takes its own options. One page, one row for
each option, each with a count that shows whether the handler ran.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/handler_options
```

Try:

- `Send` (`on.Prevent`): the form's submit counts and the page does not reload.
- `Inside` (`on.Stop`): only the inner count grows; without it the outer would too.
- `Once`: counts the first click only.
- The gray backdrop (`on.Self`): a click on the backdrop counts, one on the
  button inside does not.
- `Capture`: the outer handler runs before the inner one: the order shows.
- The field with `on.Keys("enter")`: only Enter counts, with no modifier.
- The field with `on.Debounce`: the count grows once you pause for 300 ms.
- `Click fast` (`on.Throttle`): at most one run a second, plus one for the last click.
- `Menu` (`on.Outside`): the list opens and closes with the button; a click
  anywhere else closes it.
- `Bind(..., Debounce(...))`: the text appears 300 ms after you stop typing.
- `Bind(..., Lazy)`: the text appears when you leave the field.
- The picker field (`e.PreventDefault()`): while the list is shown, Enter picks
  and hides it, and the form does not submit; with the list hidden, Enter
  submits the form to `/picked`, which shows the text. `Open the list` shows
  it again. `on.Prevent` could not do this: it prevents every Enter.
- The field and `Choose` (a shared function): both run `choose`, written once
  as `{{ choose := func() { ... } }}` and given by name to
  `on.KeyDown(choose, on.Keys("enter"), on.Prevent)` and `on.Click(choose)`.
  The text you typed shows next to them and the field empties; Enter does not
  submit the form. Each row's button runs the `pick` its row declared, which
  shows the row's number.

- `app.templ`: the page; each option is written in the handler's call.
- `picked.templ`: the page the picker's form submits to; the text is URL state (`Query`), so the browser renders it as the server does.
- `handler_options_test.go`: the marker of each element on the wire, with its
  options, and the starting state.
- `handler_options_e2e_test.go`: the shared function in headless Chrome
  (`scripts/e2e.sh -run '^TestSharedFunction$'`).

Read `docs/handleroptions.md`, `docs/reactivity.md` (Shared handler functions) and
`docs/templates.md` (Form fields). After editing, regenerate:
`go run ./cmd/templstack generate examples/handler_options`.
