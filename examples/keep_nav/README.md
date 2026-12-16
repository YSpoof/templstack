# Kept across navigation

An element marked `{ Keep()... }` stays the same node when a link is
followed in place and the next page renders it too: the panel keeps what was
typed in it, its list's scroll position and its frame's document, and moves
to where the next page puts it. A `details` menu with `{ Keep("open")... }`
keeps only its open state.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/keep_nav
```

Try: type in the panel's text box and in the frame's field, scroll the list,
open the menu, then follow the link to page two. The panel is now below the
content, with your text, the scroll position and the frame's field as you
left them; the menu is still open. Go back: the same panel returns above the
content. In a browser without `moveBefore` (Safari) the frame reloads and its
field is empty; the rest is kept.

- `app.templ`: the layout with the kept menu, `Panel` with the kept panel,
  and `Home`, the page for `/`.
- `two.templ`: `Two`, the page for `/two`, with the panel after its content.
- `keep_nav_test.go`: both pages render both elements with the attribute and
  the same key, the panel holds no binding, it stands on either side of the
  content, and both pages are shown in place (the page list, one head
  digest).

Read `docs/navigation.md` (Kept elements). After editing, regenerate:
`go run ./cmd/templstack generate examples/keep_nav`.
