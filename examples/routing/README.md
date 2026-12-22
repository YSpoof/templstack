# Routing

A route tree: files give the URLs, a layout wraps every page, a page takes a
path parameter, and an error page answers what names no page.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/routing
```

Try: open `/reports`, a path the tree has no page for: a stand-in for an old
interface answers it. Then follow the links; the browser shows each page in
place, without loading a new document. Open `/books/abc`: not an integer, so no page, and the error page
answers 404. `/books/7` is an integer without a book: the resource that reads it fails with 404 (`cx.Fail`).

| File | Role | URL |
| --- | --- | --- |
| `app.templ` | the root: `Layout`, `Home`, the error page `Missing` | `/` |
| `books/index.templ` | page `Index` | `/books` |
| `books/book.templ` | page `Book(id int)` | `/books/{id}` |
| `books/books.go` | the data and the resources that read it (`bookList`, `bookByID`), no page | |
| `legacy.go` | `app`: the tree's `Serves(r)` and `ui.CanonicalPath(r)` pick between `Handler()` and an old interface | the old interface's paths in any spelling; the tree's error page for a GET of a path neither has |
| `routes_templstack.go` | generated: `Handler()`, `Serves(r)` | |

`routing_test.go` requests each kind of path; `legacy_test.go` sends some to the old interface and an unknown path to the tree's error page.

Read `docs/routing.md` (pages, path parameters, layouts) and `docs/errorpage.md`. After
editing, regenerate: `go run ./cmd/templstack generate examples/routing`.
