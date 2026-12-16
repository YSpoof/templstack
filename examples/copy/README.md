# Copy

A copy button with no script: `ui.CopyText` writes a command to the
clipboard, and `ui.After` takes the "Copied" check away again after 2.5
seconds.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/copy
```

Try: press `Copy`: it says `Copied`, and the command is on the clipboard;
paste it somewhere. After 2.5 seconds the button says `Copy` again; press it
twice, a second apart, and the check stays 2.5 seconds after the second
press. Open the page by the machine's address from another device on plain
HTTP: the page is no secure context there, the browser has no clipboard for
it, and the page says so.

- `app.templ`: the click handler waits for `ui.CopyText(command)`, sets the
  two signals from its result, and starts `ui.After` with the function that
  takes the check away.
- `copy_test.go`: the page the server renders.

Read `docs/browsercalls.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/copy`.
