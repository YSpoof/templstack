# Redirects

A request can be sent elsewhere from a page, a Go page function or a
procedure, and the framework answers each kind of request in the form it
needs. A destination is checked: a path of this site, or an origin the
program admitted.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/redirects
```

Try: follow `/profile`: it answers 308 and the browser lands on `/account`.
Follow `/checkout`: 303 to `https://pay.example/checkout`, a site that does
not exist, so the browser fails there. Write `/account` in the field and press
`Go`: the procedure redirects and the page changes in place. Write
`//evil.example` or `https://evil.example`: the procedure sends you to `/`.
Watch the answers in the network tab, or from a shell:

```sh
curl -i http://127.0.0.1:8080/profile
curl -i http://127.0.0.1:8080/checkout
```

- `app.templ`: `Home`, with the field and the button that calls `visit`.
- `account.templ`: `Account`, where `/profile` moved to.
- `checkout.templ`: `Checkout` reads the resource `checkout`, which calls `cx.Redirect(...)`: 303, to an
  absolute URL.
- `profile.go`: a Go page function that returns `ui.Moved("/account")`, 308.
- `visit.go`: the resource `checkout`; `ui.AllowRedirect` with its error checked, where the program
  starts; the procedure `visit`, which tests a value from the visitor with
  `ui.LocalPath` before `cx.Redirect`.
- `redirects_test.go`: the answers on the wire: 303 and 308 for a document,
  204 with `X-Templstack-Redirect` for the runtime, and the values `visit`
  refuses.

Read `docs/serveranswers.md` (Redirects) and `docs/securityanswers.md` (Redirect
destinations). After editing, regenerate:
`go run ./cmd/templstack generate examples/redirects`.
