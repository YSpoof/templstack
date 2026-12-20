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
| `posts/layout.templ`, `index.templ`, `post.templ` | a nested layout and its pages, reading the resources of `posts/titles.go` (`post.templ` fails with 404 in its resource) | `/posts`, `/posts/{id}` | root, posts |
| `posts/oops.templ` | the error page of the posts | below `/posts` | root, posts |
| `posts/summary.templ` | `//templstack:page root` | `/posts/summary` | root |
| `posts/help/` | `//templstack:layout root` | `/posts/help` | root, help |
| `print.templ` | `//templstack:page bare` | `/print` | none |
| `admin/` | `//templstack:layout bare` | `/admin` | admin |
| `info/` | `//templstack:group`: a layout, no segment | `/about`, `/credits` | root, info |

The root layout's sidebar has state of its own: a click count, an open group,
a search box and a clock. Follow a link between pages of the same layouts
(`/` and `/posts/summary`, or `/about` and `/credits`): only the page is
replaced, and the sidebar keeps its count, open group, typed text, focus and
running clock. Follow one to `/posts`, inside the posts layout too: the body is
replaced, and the sidebar starts again (`docs/layouts.md`).

`layouts_test.go` requests each kind of path and checks which layouts wrap it,
and which pages share a frame; `layouts_e2e_test.go` navigates in Chrome,
under both drivers, and checks what the sidebar keeps.

Read `docs/routing.md` (Layouts, Breaking out, Groups) and `docs/errorpage.md`. After
editing, regenerate: `go run ./cmd/templstack generate examples/layouts`.
