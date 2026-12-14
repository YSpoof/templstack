# Routing

A route tree: files give the URLs, a layout wraps every page, a page takes a
path parameter, and an error page answers what names no page.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/routing
```

Try: follow the links; the browser shows each page in place, without loading a
new document. Open `/books/abc`: not an integer, so no page, and the error page
answers 404. `/books/7` is an integer without a book: the page fails with 404.

| File | Role | URL |
| --- | --- | --- |
| `app.templ` | the root: `Layout`, `Home`, the error page `Missing` | `/` |
| `books/index.templ` | page `Index` | `/books` |
| `books/book.templ` | page `Book(id int)` | `/books/{id}` |
| `books/books.go` | the data, no page | |
| `routes_templstack.go` | generated: `Handler()` | |

`routing_test.go` requests each kind of path.

Read `docs/routing.md` (pages, path parameters, layouts, the error page). After
editing, regenerate: `go run ./cmd/templstack generate examples/routing`.
