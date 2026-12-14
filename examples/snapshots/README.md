# Snapshots

`Snapshot` declares a signal whose value is kept with the history entry: a
draft survives a link and back, also a visit to another site and back. A fresh
visit or a reload starts from the server's value.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/snapshots
```

Try: write in the box, follow "Another page", then go back: the page is fetched
again and the box shows what you wrote. Go forward and back again: the same.
Follow "Comment" instead of going back: a fresh visit, the box is empty.
Reload: empty, and back to that entry later stays empty. In the developer
tools, Application, Session storage: one record per entry,
`templstack:snapshot:...`.

- `app.templ`: the layout with the links, and `Home` with the box bound to the
  snapshot `draft`.
- `other.templ`: `Other`, the page to leave for.
- `snapshots_test.go`: the server's value and the binding the draft's entries
  carry.

No browser test here: the draft shows only with input (`browser/` holds the
browser test of snapshots).

Never keep a password or a secret in a snapshot: the tab's storage is readable
by any script of the origin. Read `docs/reactivity.md` (the section
"Snapshots") and `docs/navigation.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/snapshots`.
