# Endpoints

A function marked `//templstack:handler` answers requests at the URL its file
gives, beside the pages of the tree and with no layout: here an image and a
JSON feed.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/endpoints
```

Try: open the feed, `/posts/feed`, and the image, `/swatches/e8590c`: each is
loaded as a document, not shown in place, while `/posts/1` beside the feed is a
page. `/swatches/E8590C` answers as a path that names nothing, since `Hex`
takes lower case only: the error page with 404 in the browser, the plain 404
for `curl`, whose `Accept: */*` names no HTML. `curl -X POST` to either gets
405 with `Allow: GET, HEAD`.

| File | Role | URL |
| --- | --- | --- |
| `app.templ` | layout, `Home` with the image, error page `Missing` | `/` |
| `posts/post.templ` | page `Post(id int)` | `/posts/{id}` |
| `posts/feed.go` | endpoint `Feed`, `//templstack:handler GET` | `/posts/feed` |
| `posts/posts.go` | the data, and the resource `title` the page reads it through (a missing post fails with 404 there) | |
| `swatches/swatch.go`, `hex.go` | endpoint `Swatch(w, r, hex Hex)`: a path parameter after the request | `/swatches/{hex}` |
| `routes_templstack.go` | generated: `Handler()` | |

The feed has a method list, which is what lets it stand beside the page
`/posts/{id}`; the page list the browser reads marks it `!/posts/feed`, never a
page. `endpoints_test.go` checks the answers, that a value the type refuses
answers as an unknown path, the 405 with `Allow`, and that no endpoint answer is marked as a page.

Read `docs/routing.md` (Endpoints). After editing, regenerate:
`go run ./cmd/templstack generate examples/endpoints`.
