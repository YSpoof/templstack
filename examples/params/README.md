# Parameters

The kinds of path parameter a page can take: a string, a value of a type of
your own, the rest of the path, an optional value, and a directory that is a
parameter. A value that does not parse names no page: the error page answers
404.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/params
```

Try: follow each link, then change the URL by hand. `/tags/a%20b` gives
`a b`; `/colors/E8590C` is a 404, since the type takes lower case only;
`/files` and `/files/a/b/c` are one page; `/docs` and `/docs/pt` are one page
with `lang` nil or set, `/docs/pt/more` is a 404; `/files/a%2Fb` is a 404,
since a segment may not hold a slash.

| File | Page | URL | Parameter |
| --- | --- | --- | --- |
| `tags/tag.templ` | `Tag(name string)` | `/tags/{name}` | string |
| `colors/color.templ`, `colors/hex.go` | `Color(hex Hex)` | `/colors/{hex}` | typed: `Hex` has `UnmarshalText` |
| `files.templ` | `Files(path []string)` | `/files`, `/files/a/b` | rest, last |
| `docs.templ` | `Docs(lang *string)` | `/docs`, `/docs/pt` | optional, last |
| `users/user/user.go`, `index.templ`, `likes.templ` | `Profile(name string)`, `Likes(name string)` | `/users/{name}`, `/users/{name}/likes` | directory: `//templstack:param name string` |

`app.templ` holds the layout, the home page and the error page;
`routes_templstack.go` is generated. `params_test.go` requests each kind with
values it takes and values it does not; `sharedparams_test.go` reads the rows
of `browser/testdata/params.json` with the tree's readers: the browser reads
a view's path parameters alike.

Read `docs/routing.md` (Path parameters). After editing, regenerate:
`go run ./cmd/templstack generate examples/params`.
