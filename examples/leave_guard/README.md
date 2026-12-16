# Leave guard

`ConfirmLeave` keeps unsaved input from being lost: while its condition is
true, leaving the page asks first. The message is the author's, rendered once
on the server.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/leave_guard
```

Try: type in the note ("Not saved"), then click "Another page": the browser
asks with "Discard your unsaved note?"; Cancel keeps the page, its address and
the note. Save, and the same link goes without a question. With unsaved text,
reload, close the tab or follow "Another page, as a document" (it carries
`data-templstack-reload`): the browser asks with its own dialog
(`beforeunload`), whose text it chooses.

Where the guard cannot ask:

- Back and forward in a browser without the Navigation API (the runtime's
  History driver): the address has already changed when the runtime hears of
  it.
- A back or forward the browser does not let be cancelled: browsers allow it
  at most once per user activation (a click or a key on the page), and never
  for some traversals.
- A document unload in a browser that shows no dialog: without a user
  activation since the page loaded, and in many mobile browsers; and a page the
  browser discards.
- A redirect answered by the server (a procedure, a shard, a form): the server
  decided, nothing is asked.

- `app.templ`: the layout with the links and `Home`, the guarded form.
- `other.templ`: `Other`, a page without a guard.
- `leave_guard_test.go`: the guard's marker and message on the note's page,
  none on the other page.

No browser test: the guard shows only with input (typing, a click, the
browser's dialog).

Read `docs/navigation.md` (the section "Leave guard"). After editing,
regenerate: `go run ./cmd/templstack generate examples/leave_guard`.
