# Layouts

Layouts nest: a directory's layout wraps its pages inside the layouts of the
directories above. A directory has an error page of its own, a page or a
layout may break out of the layouts above it, and a group gives pages a layout
without a URL segment.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/layouts
```

Try: follow each link and look at the page's source: which layouts wrap it?
`/posts/7` and `/posts/abc` get the error page of the posts, inside the posts
layout; `/nowhere` gets the root's. `/info` is a 404: the group adds no URL
segment.

| File | Role | URL | Layouts |
| --- | --- | --- | --- |
| `app.templ` | root layout, `Home`, error page `Missing` | `/` | root |
| `posts/layout.templ`, `index.templ`, `post.templ` | a nested layout and its pages | `/posts`, `/posts/{id}` | root, posts |
| `posts/oops.templ` | the error page of the posts | below `/posts` | root, posts |
| `posts/summary.templ` | `//templstack:page root` | `/posts/summary` | root |
| `posts/help/` | `//templstack:layout root` | `/posts/help` | root, help |
| `print.templ` | `//templstack:page bare` | `/print` | none |
| `admin/` | `//templstack:layout bare` | `/admin` | admin |
| `info/` | `//templstack:group`: a layout, no segment | `/about`, `/credits` | root, info |

`layouts_test.go` requests each kind of path and checks which layouts wrap it.

Read `docs/routing.md` (Layouts, Breaking out, Groups, The error page). After
editing, regenerate: `go run ./cmd/templstack generate examples/layouts`.
