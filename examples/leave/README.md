# Leave hook

`on.Leave` runs before the page is left in place, while its signals and
elements still exist: here it keeps the note as a draft, without asking
anything, and the note starts from the draft when the visitor comes back.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/leave
```

Try: type in the note, click "Another page", then "Note" (or go back): the
text is there. The navigation waits for the save, at most 2 seconds; the
loading mark (`data-templstack-pending`) covers the wait.

Publish sends the note and redirects to the other page, which leaves the
note's page too. The leave handler skips the draft while `publishing` shows
`true`: the click handler layers it with `SetOptimistic` for as long as the
call is under way, redirect included, and the layer is gone if the call
fails, so a later leave keeps the draft again.

What it does not cover: a reload, closing the tab, or a link that loads a
document. The document goes away, and that is the browser's `pagehide`,
where a hand-written script sends the form with `navigator.sendBeacon`
(`docs/navigation.md`, "Leaving a page", shows both listeners together).

The destination is fetched while the leave handler runs: a destination that
shows what the handler saves may render before the save. Show the draft on
the page the visitor comes back to, as here.

- `app.templ`: the layout with the links and `Home`, the note with its leave
  handler.
- `other.templ`: `Other`, a page without one, showing the published note.
- `draft.go`: the procedures that keep the draft and publish the note, in
  memory.
- `leave_test.go`: the leave handler's marker, the procedures as the page
  calls them, the note starting from the draft, and the guard in the
  translated leave handler.

The browser side is tested in `browser/e2e/leave_e2e_test.go`.

Read `docs/navigation.md` (the section "Leaving a page"). After editing,
regenerate: `go run ./cmd/templstack generate examples/leave`.
