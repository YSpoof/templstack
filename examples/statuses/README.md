# Statuses

A page, a layout or a procedure can answer with a status it chooses, and the
error page shows it. No message travels with a status: the visitor gets the
status and its text, never what the server knew.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/statuses
```

Try: follow each link of the home page and read the status in the network tab:
`/staff` is refused by its layout with 401, `/staff?as=ada` with 403,
`/staff?as=grace` enters. `/gone` fails with 410 in the page itself,
`/notfound` answers 404 with its own words, `/broken` fails with 500 without
telling why, `/nowhere` names no page. The browser shows each error page in
place. Write `ada` in the field and press `Join`: the procedure refuses with
409, and `join.Failed()` shows `status 409`; any other name is welcome.

| File | Role |
| --- | --- |
| `app.templ` | `Layout`, `Home` with the procedure's button, the error page `Missing(status int)` |
| `gone.templ` | `@ui.Fail(http.StatusGone)` in a page |
| `notfound.templ` | `@ui.NotFound(...)`: 404 with the page's own HTML |
| `broken.go` | a page whose render fails: 500, the detail goes to the log |
| `join.go` | the procedure `statuses.join`, which calls `cx.Fail(http.StatusConflict)` |
| `staff/layout.templ` | a layout that renders `@ui.Fail(401)` or `@ui.Fail(403)` instead of its page |

`statuses_test.go` requests each page, with and without the runtime's header,
and calls the procedure.

The visitor of `/staff` is named by `?as=`, which anyone can write: a real
application reads a session (`examples/sessions`), and puts the check in a
middleware when procedures and shards need it too (`examples/middleware`).

Read `docs/server.md` (Failing with a status) and `docs/routing.md` (The error
page). After editing, regenerate:
`go run ./cmd/templstack generate examples/statuses`.
