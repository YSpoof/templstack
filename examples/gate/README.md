# Gate

A middleware at the root that decides every request of the tree: a
signed-in visitor passes; an anonymous one reaches only `/login` and
`/welcome`, each with its own form, and nothing else, the code modules
included.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/gate
```

Try: open `/`: the gate sends you to `/login`. Sign in with any name and the
password `secret`: `/` shows your name in the root layout's frame, and the
rename form submits in place. `Sign out` ends the session and goes back to
`/login`, which says so.

Then, signed out, open `/welcome` with the browser's console open: the page
shows, does not reload, and logs one error naming the root's code module,
which the gate refused; its form still posts, as plain HTML (a wrong
address is the page again with status 422). That page is in the default
mode only to show this: `csr=false`, as on `/login`, is the right mode for
a public page of forms.

What to look at:

- `gate.go`: `Gate`, the root's `//templstack:middleware` (not
  `publiccode`: it guards the code). `public` lists the anonymous visitor's
  pages, compared with `r.URL.Path` exactly, each with the forms it may post
  there (`ui.FormName`): a form of the signed-in page posted at
  `/login?_form=gate.rename` would otherwise run. Everything else gets a 303
  to `/login` for a page, a 401 without body for the rest (a call, a
  resource, a code module).
- `login.templ`: `//templstack:page bare csr=false`: no runtime, no code
  module, a plain form (`f.Attrs`, `f.Field`, `f.Error`, a password never
  given back), the flash of the sign-out (`ui.Flashed`). `bare` keeps the
  root layout's frame, and the sign-out in it, off the public pages.
- `welcome.templ`: the same kind of page in the default mode, to show the
  refused module.
- `app.templ`: the root layout (the frame of the signed-in pages) and `/`;
  `forms.go`: the forms, the sign-out procedure and the resource `viewer`;
  `store.go`: the sessions, in memory (`ui.StartSession`, as
  `examples/sessions`).
- `gate_test.go`: anonymous, every other page redirects and every other
  spelling of a public path too; every form posted at each public page is
  refused but that page's own; `/login` has no script; the root's module
  answers a signed-in visitor and refuses an anonymous one; no resource
  answers them. Signed in, `/` and the rename.
- `gate_e2e_test.go`: in Chrome, `/welcome` loads once, logs the refusal and
  posts its form; `/login` asks for no framework file; signing in binds `/`.

Read `docs/middlewarecode.md` ("A page a gate lets through"),
`docs/pageviews.md` (Page modes) and `docs/forms.md` ("Without
JavaScript"). After editing, regenerate:
`go run ./cmd/templstack generate examples/gate`.
