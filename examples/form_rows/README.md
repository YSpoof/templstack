# Form rows

A service order whose items are rows of one form: a customer, and rows with
a hidden key, a description, a quantity and a price, named
`Items.0.Description` and so on with `order.Name`. The rows' fields go
through the shared field components of `examples/field_component`, made
generic over the form's input, so each row's error shows next to its field;
the price's error is read with `{ order.Error(order.Name("Items", i,
"Price")) }`.

- Without JavaScript, "Add a row" (at most 50) and "Remove" post the form,
  with `formnovalidate`, and the function shows it again with `ui.Again`: a
  row appended, or the row of the key "Remove" sent removed. A failure is
  the page again with status 422, the values kept.
- With JavaScript, the same buttons act in place through `on.Click` with
  `on.Prevent`: the rows are a shard over a signal of the rows' keys, "Add"
  appends a key, "Remove" removes one and clears the errors
  (`order.Reset()`), and every submit button is disabled while the form or
  the rows' shard is pending.
- Each row's total and the order's total follow typing: the quantity and
  price inputs are bound by key (`BindAt(amounts, key, "Price")`) to a state
  of the shard (`amounts`), which the totals read through package functions
  of `order.go`; there is no handler. The keys are the shard's only
  argument, so typing sends no request and disables nothing: Enter saves at
  once. The live total reads the price with `rx.ParseDecimal(price, 2)`: at
  most two places by value, the exponent form (`1e3`) included; the server
  computes the saved total with the same functions, from a quantity and a
  price of at most 1000000 each, so the total cannot wrap. A write to a key that has
  no amount is dropped, so the shard completes the amounts to its keys each
  time it renders (`amountsFor`), which also drops the amount of a row
  removed. A request with more than 50 keys or amounts, or with a quantity or
  price text over 64 bytes, is refused (400),
  and a save of more than 50 rows fails as any invalid order does.
- The first button of the form is an off-screen submit button without a
  name: Enter in a field saves through it, and it is out of the Tab order.
- A save stays on the page (`cx.Stay()`), renders the last order with its
  total again, and emits `formrows:saved`, whose handler in the shard
  starts over with one empty row.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/form_rows
```

Its tests: `form_rows_test.go` (the server, without a browser), run with
`PKGS=./examples/form_rows/... scripts/test.sh`, and `form_rows_e2e_test.go`
(headless Chrome, with JavaScript and without, through the client of
`cdp_e2e_test.go`), run with
`PKGS=./examples/form_rows scripts/e2e.sh -run TestFormRows`.

See `docs/formrows.md`, "Rows". After editing, regenerate:
`go run ./cmd/templstack generate examples/form_rows`.
