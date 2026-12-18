# Cookies

A preference that needs no server state goes in a plain cookie: a procedure
sets it with `ui.SetCookie`, and a resource the page reads gets it with
`ui.Cookie`. The framework gives the cookie its flags; they are not options.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/cookies
```

Try: press `Dark`, then reload: the page starts from the cookie, so the theme
is there before any script runs. Press `Forget`: the cookie is deleted. In the
browser's storage panel the cookie is `__Host-theme` outside development mode
(`HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/`, no `Domain`), and `theme` under
`templstack dev`; plain `http` on `127.0.0.1` still works, as browsers treat it
as secure.

- `theme.go`: `setTheme`, the procedure that calls `ui.SetCookie(cx, ...)` for
  `light` or `dark`, deletes it for `""` (a negative `maxAge`) and checks what
  it is given; `themeOf` reads `ui.Cookie(ctx, ...)` and treats any other value
  as the default, since the cookie comes from the browser; `preferred`, the
  resource that reads it for the page.
- `app.templ`: `Preference` starts its `theme` signal from the `preferred` resource
  (so the browser can render the page as the server does) and buttons call the procedure; the answer is the theme in force.
- `cookies_test.go`: the page for each cookie, and the `Set-Cookie` header the
  procedure sends.

Set cookies on `GET` only for harmless things: a page fetched ahead on hover
renders on the server. Sign-in is a procedure (`examples/sessions`). Read
`docs/sessions.md` (Cookies). After editing, regenerate:
`go run ./cmd/templstack generate examples/cookies`.
