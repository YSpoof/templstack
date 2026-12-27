# Typed links

Links to the pages and endpoints of a route tree (`docs/routing.md`) that the build checks; `golden/NAME` below
is a tree of `internal/routes/testdata/golden`.

`golden/linked`. A link written as a string, `"/posts/" + strconv.Itoa(id)`,
breaks silently when the page is renamed, moved or given another parameter.
Ask for typed links instead: one package of the tree that holds no pages
carries `//templstack:links` above its package clause, in a Go file or a
`.templ` file:

```go
// links/links.go
//
//templstack:links
package links
```

`templstack generate` writes `links/links_templstack.go` beside it, with one
function per page and per endpoint that answers `GET` (it lists `GET` or no
method). Each returns the page's URL as `templ.SafeURL`, so a link needs no
sanitising, and a page that changes breaks the build at every link to it:

```templ
<a href={ links.PostsPost(post.ID) }>{ post.Title }</a>
```

The name is the directory path in CamelCase (`release_notes` gives
`ReleaseNotes`; a parameter directory gives its parameter's name, a group
nothing), then the function's name. A page of the root has its name alone,
in upper case:

| Page | Link |
| --- | --- |
| `Home` in the root | `Home()` |
| `Index` in `posts/` | `PostsIndex()` |
| `Post(id int)` in `posts/` | `PostsPost(id int)` |
| `Likes(user string)` in `users/user/`, `//templstack:param user string` | `UsersUserLikes(user string)` |
| `Pricing` in the group `marketing/` | `Pricing()` |
| `Docs(lang *string)` | `Docs(lang *string)`: nil gives `/docs` |
| `Files(path []string)` | `Files(path ...string)`: none gives `/files` |
| endpoint `Ping`, `//templstack:handler GET`, in `api/` | `ApiPing()` |

In a tree with `//templstack:slash` (`docs/routing.md`, Trailing slash) every link ends in `/`,
added after the checks below, but the root's, `/`, and those of file-like
routes: `PostsPost(7)` is `/posts/7/`, `Docs(nil)` `/docs/`, `Files("a")`
`/files/a/`, a `robots.txt.go` endpoint's `/robots.txt`.

Parameters come in URL order, with the page's types; a directory parameter
that the page does not take is a parameter of its link all the same, since
the URL holds it. Every value is escaped (`UsersUserLikes("a b?#%é")` is
`/users/a%20b%3F%23%25%C3%A9/likes`), and the page receives it unchanged. A
link returns only a URL that the tree's handler serves with the page it
names and the same values; otherwise the function panics, naming itself and
the parameter, and its doc comment says when:

- a `string` or rest value that is empty, `.` or `..`, holds `/`, `\` or a
  NUL byte, or is not valid UTF-8 (in the browser: holds a lone surrogate);
  `ui.ValidText` makes text valid;
- a typed value whose `MarshalText` fails or returns an empty text, `.`, `..`
  or `/`, or a text that the type's `UnmarshalText` refuses (a typed text may
  hold `/`, `\` or bytes that are not UTF-8: it is escaped and arrives
  unchanged);
- a value that gives a URL a more specific route serves: `Post(slug)` at
  `/{slug}` beside the page `/docs` panics for `"docs"`, as `Files(path...)`
  beside `files/new` does for `Files("new")`;
- a URL whose path starts with the segment `_templstack`, which the
  framework's browser files serve: `Post("_templstack")` or a root rest link
  `Home("_templstack", "x")`; a typed `"_templstack/x"` is one segment,
  `/_templstack%2Fx`, and reaches the page.

The panic's message names the value escaped, `UsersUserLikes: parameter user
is "a%2Fb" (escaped), which names no page`. A link of `string`, `int`, rest
and `*string` parameters runs in the browser too, with the same URLs and
panics; one of a typed parameter, or an optional one of another type, does
not (`docs/functions.md`, "Functions of other packages").

A link panics because a refused value is a bug in the caller, but a value a
user chose and the application stores (a slug, a file name) reaches every page
that links to it: one refused row would make each of them fail. Every link
with parameters has a companion, the same name with `OK`, that takes the same
values and returns the URL and `true`, or `""` and `false` where the link
panics; it calls the link, so the two check alike. Check a chosen value with
it before storing it:

```go
if _, ok := links.PostOK(linked.Slug(slug)); !ok {
	cx.Fail(422) // the slug names no page of its own: "docs", "..", "a/b"
}
```

A route that a more specific one serves at every URL, such as an endpoint
without methods beside a `GET` endpoint of the same URL, gets no link.

A typed parameter is written with `MarshalText` and read back with
`UnmarshalText`, as the page reads it, so its type needs both. A type of a
package outside the pages, such as `kinds.Color`, is named:
`ColorsShade(c *kinds.Color)`. The links package imports no package that
holds pages, layouts, error pages or endpoints, because those import the
links; a type declared in one of them is taken through type parameters:
`TagsTag[T encoding.TextMarshaler, P templstackPointer[T]](name T)`, where `P`
is `*T` implementing `encoding.TextUnmarshaler`. Callers write neither: both
are inferred from the value, `links.TagsTag(tags.Name("go"))`. Any type with
both methods passes there, so a type that links should check belongs in a
package without pages.

Refused (`testdata/errors/links`, `linknames`, `linkcycle`): a second links
package, a page, layout, error page, endpoint or `//templstack:param` in it,
the directive in the root package (`the root package cannot hold the typed
links, ...: put //templstack:links in a package of its own, such as
links/links.go`), two pages with one link name (`the typed link of page
PostsIndex is named PostsIndex, as the link of page Index at
posts/index.go:6 is: rename one of them`), a name that is no exported Go
name, a declaration in the links package of a link's name, of `encoding`,
`strconv`, `strings` or `url`, or of a name starting with `templstack`, and a
parameter type whose package imports the links package, directly or not.

The file is written and removed like `routes_templstack.go`: with the tree,
whole or not at all, and removed from a directory that is no longer the links
package when it starts with the generator's header. Commit it.
