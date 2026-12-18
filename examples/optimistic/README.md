# Optimistic values

`SetOptimistic` shows the expected value at once, while the server works:
each button shows its new state on the click, then the server's answer, or
its old state again when the call fails.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/optimistic
```

Try: press `To do` beside `Buy milk`: it shows `Done` at once, and the count
below changes when the server's answer and the refreshed count arrive, in
one step. Press the button of the bike: it shows `Done`, then `To do` again
with `status 500` under the list. Press one button twice quickly: each click
shows its own guess, and the page ends with the server's state.

- `todos.go`: the list on the server, the procedure `toggle` (slow on
  purpose; it fails for the bike; `ui.Queue`, so quick clicks reach the
  server and come back in order), the resource `todos` (the list) and the
  resource `tally` (the count), which `toggle` refreshes with `cx.Refresh`
  and carries in its answer with `ui.Refreshes`.
- `app.templ`: the click handler, `done.SetOptimistic(!done.Get())` and then
  `done.Set(toggle.Call(item.ID))`.
- `optimistic_test.go`: the page, the call on the wire with its refresh
  header and the tally it carries, and the failing item.
- `differ_e2e_test.go`: the page looks the same rendered by the server and by
  the browser.

Read `docs/reactivity.md` ("Optimistic values"). After editing, regenerate:
`go run ./cmd/templstack generate examples/optimistic`.
