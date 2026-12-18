# Language

A page refreshed in place: the language switch keeps the choice in a cookie
and refreshes the page. The server renders it afresh in the new language,
its `<html lang>`, title and texts included, while what the visitor typed
stays in the browser.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/language
```

Try: type a name, edit the greeting, open `More options`, tick the box and
the second task, put the cursor in the name, then press `Português`. The page
speaks Portuguese; the name, the open details, the ticked boxes and the cursor
are where they were, and the greeting is the server's `Olá`: the server
rendered another value for it, so its value wins. The address did not change.
Press `Remover a primeira tarefa`: the server drops the first task and the
page refreshes; the tick stays on its own task, found by its id, not on the
row that moved up. Reload: the page starts from the cookies, with the
server's values.

- `language.go`: `setLanguage` and `removeFirst`, the procedures that set a
  cookie with `ui.SetCookie` and call `cx.RefreshPage()`; `langOf`, `tr` and
  `tasksOf`, which read the cookies; and the resource `profile`, which reads
  them for the page and returns the texts, the tasks and the saved note, so
  the browser renders the page as the server does.
- `app.templ`: `Layout` sets `lang`, the title and the switch from the cookie;
  `Profile` reads `profile.Get(ctx)` and gives every bound control an `id` (a task's box takes its key):
  a refresh carries what the visitor entered by those ids. `NoteDialog` is a
  modal dialog with a bound field.
- `language_test.go`: the page in each language and the procedures' answers
  (`Answer.RefreshesPage`); `language_e2e_test.go`: the switch and the removal
  in Chrome, and the scroll position a refresh keeps, also with the focus in
  the open dialog.

Read `docs/refresh.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/language`.
