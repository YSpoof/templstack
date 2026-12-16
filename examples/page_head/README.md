# Page head

Each page sets its own title and description with `ui.Head`. The layout writes
the defaults; a page that has its own replaces them, and the browser updates
the title when a link is followed in place. A route tree of a layout and three
pages.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/page_head
```

Try: follow the links and watch the tab's title change without a new document.
View the source of each page: at the end of the head, between two
`<!--ts^ ...-->` comments, stand its title and its description. `/team` sets a
title only and keeps the layout's description.

| File | Role | URL |
| --- | --- | --- |
| `app.templ` | the root: `Layout` with the defaults in `ui.Head`, `Home` | `/` |
| `about.templ` | page `About`: its own title and description | `/about` |
| `team.templ` | page `Team`: its own title | `/team` |
| `routes_templstack.go` | generated: `Handler()` | |

`page_head_test.go` reads the head region of each page and the head digest,
which is the same for all three: that is what lets the browser show one page in
place of another.

Read `docs/templates.md` (Title and description) and `docs/navigation.md`.
After editing, regenerate: `go run ./cmd/templstack generate examples/page_head`.
