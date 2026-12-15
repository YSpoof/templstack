# Expressions

A reactive expression runs on the server for the first render and in the
browser for every update; the browser does not run Go, so the framework
translates the expression, and both sides give the same answer. This page
shows the cases where JavaScript alone would give another: 64-bit integers,
the text form of floats, division, and the length of text in bytes. One page,
no layout.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/expressions
```

Try: press `+1` on the first number until it wraps to a negative one, as an
`int64` does; press `+1` on the second, which is above 2^53 and stays exact;
press `-` until the quantity is negative, where `-7 / 2` is `-3`, truncated
toward zero; press `÷ 10` and watch the float change to an exponent below
`0.000001`; press `a = 0.7`; type `ü` or an emoji and count bytes, not
characters. View the page's source: the server wrote the same text.

- `app.templ`: the page `Expressions`; every value is a plain expression that
  reads a signal, `float64(i)` converts an integer, `len` counts bytes, and
  `parity`, a package function with a `switch`, runs in the browser too.
- `expressions_test.go`: the starting values as the server writes them, and
  `a*b - c`, which is `0` and not what a fused multiply-subtract gives.

Read `docs/expressions.md`. After editing `app.templ`, regenerate:
`go run ./cmd/templstack generate examples/expressions`.
