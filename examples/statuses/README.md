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
`/staff?as=grace` enters. `/gone` fails with 410 in the resource its page reads,
`/notfound` answers 404 with its own words, `/thing/lamp` shows a thing and
`/thing/sofa`, which the data does not hold, the page's own 404, `/broken`
fails with 500 without telling why, `/nowhere` names no page. The browser shows each error page in
place. Write `ada` in the field and press `Join`: the procedure refuses with
409, and `join.Failed()` shows `status 409`; any other name is welcome.

| File | Role |
| --- | --- |
| `app.templ` | `Layout`, `Home` with the procedure's button, the error page `Missing(status int)` |
| `gone.templ`, `gone.go` | a page that reads a resource, which calls `cx.Fail(http.StatusGone)` |
| `notfound.templ` | `@ui.NotFound(...)`: 404 with the page's own HTML |
| `thing/thing.templ`, `thing.go` | `/thing/{name}`: `@ui.NotFound(...)` decided from what a resource returned |
| `broken.go` | a page whose render fails: 500, the detail goes to the log |
| `join.go` | the procedure `statuses.join`, which calls `cx.Fail(http.StatusConflict)` |
| `staff/layout.templ`, `staff.go` | a layout that renders `@ui.Fail(401)` or `@ui.Fail(403)` instead of its page |

`statuses_test.go` requests each page, with and without the runtime's header,
and calls the procedure.

The visitor of `/staff` is named by `?as=`, which anyone can write: a real
application reads a session (`examples/sessions`), and puts the check in a
middleware when procedures, shards and resources need it too
(`examples/middleware`). A layout guards what the server renders, nothing
else: the markup of the page below it is also in the page's view, public code
once views navigate (`ui.ServerNavigation(false)`, `docs/pageviews.md`), which
`TestStaffRoomMarkupIsPublicCode` shows. Put nothing in a page's markup that
only some visitors may read: return it from a resource that checks the
visitor, or guard the directory with a middleware, which guards its code too.

Read `docs/server.md` (Failing with a status) and `docs/routing.md` (The error
page). After editing, regenerate:
`go run ./cmd/templstack generate examples/statuses`.
