# Money

Package functions called from reactive expressions: an amount typed as
`1.234,56` is read into integer cents, a line total is computed from a price
in cents and a quantity in thousandths, rounded half up, and written as
`R$ 1.851,84`. The server and the browser run the same Go functions.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/money
```

Try: type a price such as `19,99` and a quantity such as `3`: the total
follows each key. Type `0,01` and `0,5`: half a cent rounds up; `-0,01` and
`0,5`: a negative half rounds away from zero. Type `1.5`: groups of thousands
have three digits, so it is no amount. Press `Ask the server`: the procedure
answers with the same text, from the same functions.

- `money.go`: `parseDecimal`, `roundDiv`, `lineTotal`, `formatCents` and the
  texts the page shows, plain Go; `confirm`, the procedure that calls them on
  the server.
- `app.templ`: the page `Order`; the total and the cents are two reactive
  expressions that call the functions of `money.go`.
- `money_test.go`: one table of orders through the functions, the page's
  starting total and the procedure's answers. The table's functions are
  checked on both sides by `internal/coherence`, whose `cases/money.go` holds
  a copy that `TestMoneyCopy` keeps equal to `money.go`.
- `money_e2e_test.go`: types every order of the table in headless Chrome; the
  browser's total and cents and the server's answer are the table's.

Read `docs/functions.md`, "Package functions" and "Strings and parsing".
After editing, regenerate: `go run ./cmd/templstack generate examples/money`.
