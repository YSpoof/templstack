# Trailing slash

A route tree chooses whether its page addresses end in `/`. With
`//templstack:slash` above the package clause of `app.templ`, `/about/` is
the page and `/about` answers 308 to it, keeping the method, the body and the
query; without it, the other way round. Typed links follow the tree's form.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/slash
```

Try: follow the links of the navigation and watch the address bar, every page
address ends in `/`. Follow the link written by hand as `/about` on the home
page: the browser fetches it in place, the server redirects it to `/about/`,
and the address bar ends there with no document loaded. Open `/posts/2`: it
becomes `/posts/2/`, and the Posts link stays bold on every page below it.
`/robots.txt` keeps its address; `/api/hello` and `/api/hello/` both answer.

| File | Role |
| --- | --- |
| `app.templ` | `//templstack:slash` above its clause; layout with typed links; `Home` at `/` |
| `about.templ` | `About` at `/about/`, showing its address (the page is the same for every visitor, so it is written out) |
| `posts/index.templ`, `post.templ` | `/posts/` and `/posts/{id}/` |
| `robots.txt.go` | a file-like endpoint: its last segment holds a dot, so it keeps one form |
| `api/hello.go` | an endpoint: answers with and without the final slash |
| `links/links.go` | the typed links package |

`slash_test.go` checks the pages, the 308 of the other form, the redirect
answer of navigation in place, the file-like address and the endpoint.
`views_test.go`: with navigations the browser renders, the tree's views are
named and a view navigation is answered at the address with the slash;
`slashpaths_test.go` reads the rows of `browser/testdata/slashpaths.json`
with the tree's form step: the browser sends a view navigation to the
address the server answers. `slash_e2e_test.go`, with the Chrome client of
`chrome_e2e_test.go`: such navigations in Chrome, one request each, the
address bar keeping the slash.

Read `docs/routing.md` (Trailing slash). After editing, regenerate:
`go run ./cmd/templstack generate examples/slash`.
