# Shared functions

Functions of another package of the module, called from the handlers of
pages in two packages: the input masks of `internal/masks`, `CPF` and
`Phone`, are written once and run in the browser as the visitor types, and on
the server when it renders the profile's starting values.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/shared_funcs
```

Try: on `/signup`, type `12345678909` into the CPF: it shows
`123.456.789-09`; into the phone: `(12) 34567-8909`. Letters are dropped and
digits past the eleventh are ignored. `/profile` masks the same way, and
starts with values the server masked with the same functions.

- `internal/masks/masks.go`: `CPF` and `Phone`, plain Go, which share the
  unexported `digits`; `masks_test.go` beside it tests them as Go.
- `signup/index.templ` and `profile/index.templ`: two page packages whose
  input handlers call `masks.CPF` and `masks.Phone`. Each handler carries its
  own translated copy of the functions it reaches, named `masks$CPF`,
  `masks$Phone` and `masks$digits`.
- `app.templ`: the layout and the home page.
- `shared_funcs_test.go`: both pages as the server renders them.
- `shared_funcs_e2e_test.go`: types digits into both pages in headless Chrome;
  the fields show the masked values. `masks_test.go` covers the Go side only:
  the browser runs a translation, so a page that uses the masks is tested in
  a browser too.

The masks' whole source, `digits` included, is in the pages' JavaScript, as
any function a handler calls: nothing secret belongs in it.

Read `docs/functions.md`, "Functions of other packages".
After editing, regenerate: `go run ./cmd/templstack generate examples/shared_funcs`.
