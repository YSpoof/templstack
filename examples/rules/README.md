# Rules

Old paths and headers for parts of the site are a list of rules around the
generated handler, in `main.go`: a redirect with a wildcard, a redirect over a
page that the browser follows in place, and a header for every page.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/rules
```

Try: follow "The old path of that post": `/blog/1` is no page, so the browser
loads it as a document and follows the 308 to `/posts/1`. Follow "The newest
post": `/posts/latest` is covered by the page `/posts/{id}`, so the browser asks
for it in place and shows `/posts/3` without loading a new document. Look at
the headers of any page: `X-Frame-Options: DENY`; the browser files under
`/_templstack/` have none. By hand:

```sh
curl -si 'http://127.0.0.1:8080/blog/1/x?page=2'   # 308, Location: /posts/1/x?page=2
```

- `main.go`: `app()` is `ui.Rules(Handler(), ...)`, three rules, each a `Path`
  and a `Redirect` with a `Status`, or a `Header`.
- `app.templ`: the layout, `Home` with the links.
- `posts/post.templ`: the page `Post(id int)` at `/posts/{id}`.
- `rules_test.go`: each rule on the wire, for a document load and for the
  runtime's fetch (the 204 it follows), and a rule that panics at start-up.

Read `docs/routing.md` (Redirects and headers by path). After editing,
regenerate: `go run ./cmd/templstack generate examples/rules`.
