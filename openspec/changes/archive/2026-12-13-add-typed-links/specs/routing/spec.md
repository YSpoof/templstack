# Spec Delta

## ADDED Requirements

### Requirement: Typed links package
A package of a route tree that carries `//templstack:links` in a comment
above its package clause, in a Go file or a `.templ` file, SHALL receive the
generated file `links_templstack.go`, which declares the tree's link
functions. The directive SHALL take no arguments.

#### Scenario: Links asked for
- **WHEN** `links/links.go` holds `//templstack:links` above `package links` and the tree has pages
- **THEN** generation writes `links/links_templstack.go` with a function for each page

#### Scenario: Directive in a template
- **WHEN** `links/links.templ` holds `//templstack:links` above `package links`, with no Go file in `links`
- **THEN** generation writes `links/links_templstack.go`

### Requirement: Rules of the links package
The links package SHALL hold no page, layout, error page or endpoint and
declare no directory parameter, so it adds no route of its own. A tree SHALL
have at most one links package, and the root package SHALL NOT be it. Each
violation SHALL be an error at generation, at the directive or the function.

#### Scenario: Two links packages
- **WHEN** `a/a.go` and `b/b.go` both carry `//templstack:links`
- **THEN** generation fails at the second directive and names the first

#### Scenario: Page in the links package
- **WHEN** the links package holds a page
- **THEN** generation fails at that page

#### Scenario: Links in the root package
- **WHEN** `app.go` carries `//templstack:links`
- **THEN** generation fails at the directive

### Requirement: No links without the directive
A tree without `//templstack:links` SHALL generate exactly what it generated
before typed links existed, and no links file.

#### Scenario: No directive
- **WHEN** a tree has no `//templstack:links`
- **THEN** the generated route handler is byte-identical to the one before this change and no links file is written

### Requirement: Link function names
A link function's name SHALL be the page's directory path in CamelCase
followed by the page function's name: each directory element split at
characters other than letters and digits, each part starting with an
upper-case letter, a parameter directory by its parameter's name and a group
by nothing. A page of the root directory SHALL have its function's name
alone, with its first letter in upper case.

#### Scenario: Root page
- **WHEN** the root holds page `Home`
- **THEN** its link is `Home()`

#### Scenario: Page in a directory
- **WHEN** `posts/` holds pages `Index` and `Post(id int)`
- **THEN** their links are `PostsIndex()` and `PostsPost(id int)`

#### Scenario: Parameter directory
- **WHEN** directory `users/user` declares `//templstack:param user string` and holds page `Likes(user string)`
- **THEN** its link is `UsersUserLikes(user string)`

#### Scenario: Group
- **WHEN** group `marketing` holds page `Pricing`
- **THEN** its link is `Pricing()`

### Requirement: Links to endpoints
An endpoint SHALL have a link, named like a page's, when it answers `GET`:
when its method list holds `GET` or it has none. A page or endpoint whose
every URL a more specific route serves for `GET` SHALL have no link.

#### Scenario: Endpoint
- **WHEN** `api/ping.go` holds `//templstack:handler GET` above `Ping`, and `api/hook.go` holds `//templstack:handler POST` above `Hook`
- **THEN** `ApiPing()` is a link and there is no link for `Hook`

#### Scenario: Endpoint that GET never reaches
- **WHEN** an endpoint without methods and a `GET` endpoint have the same URL
- **THEN** the endpoint without methods has no link

### Requirement: Link name errors
Two pages or endpoints with one link name, and a name that is not an
exported Go identifier, SHALL be errors at generation that name the page,
and for a collision both pages.

#### Scenario: Two pages with one name
- **WHEN** the root holds page `PostsIndex` and `posts/` holds page `Index`
- **THEN** generation fails and names both pages

### Requirement: Link parameters
A link function SHALL take the URL's parameters in URL order: directory
parameters, the file's parameter, then the optional or rest parameter, each
under its name in the page and with the page's type. An optional parameter
SHALL be a pointer, nil leaving its segment out; a rest parameter SHALL be
`...string`, none leaving it out. A named type SHALL need `MarshalText`.

#### Scenario: Optional parameter
- **WHEN** page `Docs(lang *string)` is at `/docs`
- **THEN** `Docs(nil)` is `/docs` and `Docs(&en)` with `en` equal to `"en"` is `/docs/en`

#### Scenario: Rest parameter
- **WHEN** page `Files(path []string)` is at `/files`
- **THEN** `Files()` is `/files` and `Files("a", "b")` is `/files/a/b`

#### Scenario: Type from another package
- **WHEN** page `Shade(c *kinds.Color)` takes a type of a package outside the tree
- **THEN** its link takes `*kinds.Color` and the links file imports that package

### Requirement: Link parameter types from route packages
A named type declared in the root package or in a package of the tree that
holds a page, layout, error page or endpoint SHALL be taken through a type
parameter constrained to `encoding.TextMarshaler`, followed by one for its
pointer constrained to `*T` and `encoding.TextUnmarshaler`, so the links
package imports none of those packages. A caller SHALL NOT need to write
either: both are inferred from the value.

#### Scenario: Type from a page package
- **WHEN** page `Tag(name Name)` in `tags/` takes `Name`, declared in `tags`
- **THEN** its link is `TagsTag[T encoding.TextMarshaler, P templstackPointer[T]](name T)`, called as `TagsTag(tags.Name("go"))`, and the links file does not import `tags`

### Requirement: Link values escaped and checked
A link function SHALL return the component package's `SafeURL` holding a
path that starts with `/`, every segment escaped as a URL path segment. It
SHALL panic, with a message naming the function and the parameter, for a
value the page's handler refuses: a `string` or rest value that is empty,
`.` or `..`, or holds `/`, `\` or a NUL byte; a named type whose
`MarshalText` fails or gives an empty text, `.` or `..`, or a text that the
type's `UnmarshalText` refuses. Its doc comment SHALL say so.

#### Scenario: Escaped value
- **WHEN** `UsersUserLikes("a b?#%é")` is called
- **THEN** it returns `/users/a%20b%3F%23%25%C3%A9/likes`

#### Scenario: Refused value
- **WHEN** `UsersUserLikes("a/b")` is called
- **THEN** it panics with a message naming `UsersUserLikes` and `user`

#### Scenario: Text the type does not read back
- **WHEN** `TagsTag(tags.Name(s))` is called with a 21-byte `s`, which `Name`'s `UnmarshalText` refuses
- **THEN** it panics with a message naming `TagsTag` and `name`

### Requirement: Link companions that do not panic
Every link function with parameters SHALL have a companion named with the
suffix `OK`, taking the same parameters and returning the `SafeURL` and
`true`, or `""` and `false` for values the link refuses, by calling the link;
any other panic SHALL go on. A page or a name of the links package that takes
a companion's name SHALL be an error at generation.

#### Scenario: Checking a stored value
- **WHEN** `PostOK(linked.Slug("docs"))` is called beside the page `/docs`
- **THEN** it returns `""` and `false` without a panic

#### Scenario: Companion name taken
- **WHEN** `tags/` holds page `Tag(name string)` and page `TagOK()`
- **THEN** generation fails and names both pages

### Requirement: Links reach the page they name
A link function SHALL panic, with a message naming the function and the
parameter, for a value that gives a URL which a more specific route serves,
or a path whose decoded form starts with the segment `_templstack`, which
the framework's browser files serve. Its doc comment SHALL say so.

#### Scenario: More specific sibling
- **WHEN** page `Post(slug Slug)` is at `/{slug}` and page `Docs` at `/docs`, and `Post(Slug("docs"))` is called
- **THEN** it panics with a message naming `Post` and `slug`

#### Scenario: Browser files
- **WHEN** `Post(Slug("_templstack"))` or the root rest link `Home("_templstack")` is called
- **THEN** it panics with a message naming the function and its parameter

### Requirement: Links served by the handler
Every link SHALL be served by the generated handler of its tree, reaching
the page or endpoint it was generated for, with each parameter arriving
unchanged, including values with spaces, `%`, `?`, `#` and non-ASCII
letters.

#### Scenario: Round trip
- **WHEN** a link is built with sample values and requested from the tree's `Handler()`
- **THEN** the page it names renders with those values

#### Scenario: Reserved characters
- **WHEN** links are built with values holding `+`, `;` and `,`, and typed texts holding `/` and `\`
- **THEN** the pages render with those values unchanged

### Requirement: Import cycles through link parameters
When the package of a named parameter type that the links file would
import imports the links package, directly or through other packages of the
module, generation SHALL fail with an error at the parameter that names the
path of imports, instead of writing a links file that does not build. The
root package SHALL count as importing every route package, as its generated
handler does.

#### Scenario: Shared package imports the links
- **WHEN** page `Shade(c shared.Color)` takes a type of package `shared`, which imports the links package
- **THEN** generation fails at the parameter and names `shared` and the links package

#### Scenario: Shared package imports the root
- **WHEN** page `Code(c *shared.Code)` takes a type of package `shared`, which imports the root, and a page package imports the links package
- **THEN** generation fails at the parameter and names `shared`, the root, that page package and the links package

### Requirement: Reserved names in the links package
The links package SHALL NOT declare at package level a name the generated
links file declares, the names `encoding`, `strconv`, `strings` and `url`,
which it imports, or a name starting with `templstack`. Such a declaration
SHALL be an error at its name.

#### Scenario: Own function named like a link
- **WHEN** the links package declares `func PostsPost()` and `posts/` holds page `Post`
- **THEN** generation fails at that declaration

### Requirement: Links file written with the tree
The command SHALL write `links_templstack.go` with the tree's handler, both
or neither, check the packages that import the links package against the
new file, and leave the previous file unchanged when the tree has an error.
It SHALL remove a `links_templstack.go` that starts with the generator's
header from a directory of the run that is no longer the tree's links
package, and SHALL keep a file of that name without the header.

#### Scenario: Fresh clone
- **WHEN** a page imports the links package and calls a link, and no generated file exists yet
- **THEN** one run of `templstack generate` succeeds and writes `links_templstack.go`

#### Scenario: Directive removed
- **WHEN** the directive is removed from `links/links.go` and generation runs
- **THEN** `links/links_templstack.go` is removed

#### Scenario: Hand-written file of that name
- **WHEN** a directory without the directive holds a `links_templstack.go` without the header
- **THEN** generation keeps it

### Requirement: Links package found as discovery finds it
Whether a directory is the links package, also for the checks that decide
whether its generated links file takes part, SHALL follow the rule of route
discovery: the directive as a line comment above the package clause, not
text inside a block comment.

#### Scenario: Directive inside a block comment
- **WHEN** the only `//templstack:links` of a directory is a line inside a `/* */` comment
- **THEN** the directory is not the links package, and its generated links file takes no part in the checks

### Requirement: Interrupted write of the links
A run interrupted between writing the route handler and the links file
SHALL leave a tree that the next run completes.

#### Scenario: Interrupted between the files
- **WHEN** a run is interrupted after writing the new route handler and before the new links file
- **THEN** the next run succeeds and writes the links file
