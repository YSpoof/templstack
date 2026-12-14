# Typed links

A link written as a string, `"/posts/" + strconv.Itoa(id)`, breaks silently
when its page is renamed, moved or given another parameter. A package marked
`//templstack:links` holds one function for each page instead, and the build
breaks at every link that is out of date.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/links
```

Try: follow the links of the home page, then look at its source: each `href`
is the URL of a function of `links`. In `app.templ` rename the argument of
`links.PostsPost(2)` to a string and regenerate: the build fails. The link
`links.TagsTag("new")` would be the URL of another page, `/tags/new`, so it
panics instead of returning it; add it to the home page and load `/`.

| File | Role | Link |
| --- | --- | --- |
| `links/links.go` | the package: `//templstack:links` above its clause | |
| `links/links_templstack.go` | generated: one function for each page | |
| `app.templ` | layout and `Home`: a link of each kind | `Home()` |
| `posts/index.templ`, `post.templ` | pages | `PostsIndex()`, `PostsPost(id int)` |
| `tags/tag.templ`, `new.templ` | a string parameter and the page beside it | `TagsTag(name string)`, `TagsNew()` |
| `colors/` | a typed parameter: `Hex` has `UnmarshalText` and `MarshalText` | `ColorsColor(hex Hex)` |
| `docs.templ` | an optional parameter | `Docs(lang *string)`, nil gives `/docs` |
| `files.templ` | a rest parameter | `Files(path ...string)` |

`links_test.go` follows every rendered link and checks it is served, that a
value is escaped and reaches the page unchanged, and that a link whose value
names another route panics.

Read `docs/routing.md` (Typed links). After editing, regenerate:
`go run ./cmd/templstack generate examples/links`.
