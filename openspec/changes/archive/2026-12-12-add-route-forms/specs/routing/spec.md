# Spec Delta

## ADDED Requirements

### Requirement: Error page
A templ component marked `//templstack:error` with the signature
`templ Name(status int)` SHALL render for a path that names no page, with
status 404, and for a page whose render fails, with status 500 and no detail
of the failure on the page. Its response SHALL carry the page header, so
in-place navigation shows it, as the requirement "The page header" of
`add-navigation` says; a plain error answer carries none.

#### Scenario: Path that names no page
- **WHEN** an error page exists and `GET /nothing-here` is requested
- **THEN** the response has status 404, the error page rendered with `status` equal to `404`, and the page header

#### Scenario: Failing page
- **WHEN** a page's render returns an error with the message `db down`
- **THEN** the response has status 500, the error page rendered with `status` equal to `500`, and no `db down` in it

#### Scenario: Shown in place
- **WHEN** a visitor follows a link to a listed page whose render fails
- **THEN** the error page is shown in place, since its response carries the page header

### Requirement: The nearest error page
The error page used SHALL be the nearest one going up the tree from the
page's directory, or, for a path that names no page, from the deepest
directory the path reaches. It SHALL be rendered inside the layouts of its
own directory and above. When a layout above it takes a parameter that does
not parse for the requested path, the next error page up the tree SHALL be
used. When the error page or a layout around it fails to render, the next
error page up the tree SHALL be tried.

#### Scenario: Error page of a subdirectory
- **WHEN** `posts` and the root each have an error page and `GET /posts/missing/x` names no page
- **THEN** the error page of `posts` is rendered, inside the `posts` layout and the root layout

#### Scenario: Layout parameter that does not parse
- **WHEN** an item's directory has an error page and a layout with an `int` parameter, and `GET /items/abc/x` names no page
- **THEN** the next error page up the tree is rendered

### Requirement: Without an error page
In a program without any error page, a path that names no page SHALL get the
plain 404 (`http.Error`, text, no page header), and a page that fails SHALL
get the plain 500 without the header. A plain answer SHALL never carry the
page header.

#### Scenario: No error page, unknown path
- **WHEN** no component is marked `//templstack:error` and `GET /nothing-here` is requested
- **THEN** the response is the plain 404 and carries no page header

#### Scenario: No error page, failing page
- **WHEN** no error page exists and a page's render fails
- **THEN** the response is the plain 500 without the page header

### Requirement: Error pages fall back
When the nearest error page, or a layout around it, fails to render, the next
error page up the tree SHALL be tried. The plain answer SHALL be sent only
when none renders, with no detail and without the page header. Error pages
SHALL be tried nearest first, each keeping the status 404 or 500 of the
request, and the plain answer of that status SHALL follow when none renders.

#### Scenario: Failing error page, one above
- **WHEN** a page fails, its nearest error page fails too, and the root has an error page that renders
- **THEN** the root's error page is sent with status 500 and the page header

#### Scenario: Failing layout around the error page
- **WHEN** a layout around the nearest error page fails
- **THEN** the next error page up the tree is tried

#### Scenario: Nothing renders, failed page
- **WHEN** a page fails and no error page renders
- **THEN** the response is the plain 500

#### Scenario: Nothing renders, unknown path
- **WHEN** a path names no page and no error page renders
- **THEN** the plain answer has status 404

### Requirement: Not found inside a page
`ui.NotFound(component)` inside a page SHALL keep giving status 404 with the
component's HTML, independent of the error page.

#### Scenario: Missing post
- **WHEN** a page for `/posts/{id}` renders `ui.NotFound(Missing())` for an unknown id
- **THEN** the response has status 404 and the HTML of `Missing`

### Requirement: Rest parameter
A last page parameter of type `[]string` SHALL take zero or more path
segments, each decoded on its own. It SHALL be the last parameter and appear
only once; anything else SHALL be an error at generation.

#### Scenario: Several segments
- **WHEN** `files.templ` holds `templ Files(path []string)` and `GET /files/a/b%20c` is requested
- **THEN** the page is rendered with `path` equal to `["a", "b c"]`

#### Scenario: No segment
- **WHEN** `GET /files` is requested
- **THEN** the page is rendered with an empty `path`

#### Scenario: Not last
- **WHEN** a page takes `path []string` followed by `id int`
- **THEN** generation fails at `path`

### Requirement: Optional parameter
A last page parameter of pointer type SHALL be optional: nil when its segment
is absent, set when present. It SHALL NOT be combined with a rest parameter.

#### Scenario: Without the segment
- **WHEN** `docs.templ` holds `templ Docs(lang *string)` and `GET /docs` is requested
- **THEN** the page is rendered with `lang` nil

#### Scenario: With the segment
- **WHEN** `GET /docs/en` is requested
- **THEN** the page is rendered with `*lang` equal to `en`

#### Scenario: Together with a rest parameter
- **WHEN** a page takes `lang *string` and `path []string`
- **THEN** generation fails at the parameter, saying an optional and a rest parameter cannot be combined

### Requirement: Typed parameters
A path parameter MAY have any named type whose pointer implements
`encoding.TextUnmarshaler`. An error from `UnmarshalText` SHALL mean the path
names no page; no other route SHALL be tried. `int` SHALL keep its canonical
form.

#### Scenario: Valid value
- **WHEN** a page takes `slug Slug`, `*Slug` implements `UnmarshalText`, and `GET /posts/hello-world` is requested
- **THEN** the page is rendered with the decoded `Slug`

#### Scenario: Value refused
- **WHEN** `UnmarshalText` returns an error for `GET /posts/Bad!`
- **THEN** the response is the 404 error page and no other route is tried

### Requirement: Typed parameters that do not qualify
A type that does not qualify SHALL be reported at the parameter in the
user's file, naming the type and the missing method `UnmarshalText([]byte)
error` on its pointer. A value receiver SHALL be refused with a message
saying to declare the method on the pointer. A type from a package whose
name differs from the last element of its import path (`.../uuid/v5`,
`gopkg.in/yaml.v3`) SHALL be accepted.

#### Scenario: Type without UnmarshalText
- **WHEN** a page takes `name kinds.Plain` and `kinds.Plain` has no `UnmarshalText` on its pointer
- **THEN** generation fails at the parameter in the user's file, saying the type has no method `UnmarshalText([]byte) error` on its pointer

#### Scenario: Value receiver
- **WHEN** a page takes `name kinds.Value` whose `UnmarshalText` has a value receiver
- **THEN** generation fails at the parameter, saying the value it reads is lost and to declare it on the pointer, `func (v *Value) UnmarshalText(text []byte) error`

#### Scenario: Package name differing from the path
- **WHEN** a page takes `id uuid.ID` where `uuid` is imported from `example.com/uuid/v5`
- **THEN** generation succeeds

### Requirement: Groups
A directory whose package carries `//templstack:group` in a comment above its
package clause, in a Go file or a `.templ` file, SHALL add no URL segment. Its layout and error page SHALL
still apply to the pages inside. Two pages that come to one URL through
groups SHALL be an error at generation. An unknown path SHALL never select a
group directory's own level, whose URL equals its parent's; the group's error
page SHALL serve the directories below it.

#### Scenario: Group declared in a template
- **WHEN** `shop/cart.templ` has `//templstack:group` above `package shop`, with no Go file in `shop`
- **THEN** `GET /cart` renders the page and `shop` adds no segment

#### Scenario: Group with a layout
- **WHEN** directory `marketing` carries `//templstack:group`, has a layout, and holds `pricing.templ` with a page
- **THEN** `GET /pricing` renders that page inside the `marketing` layout

#### Scenario: Unknown path below a group
- **WHEN** group `marketing` has an error page and `GET /marketing-x/y` names no page below it, or a path below a directory inside the group names none
- **THEN** the error page of the group serves the directories below it, and an unknown path never selects the group's own level

#### Scenario: Conflict through a group
- **WHEN** the root and the group `marketing` both hold `pricing.templ` with a page
- **THEN** generation fails and names both files

### Requirement: Breaking out of layouts
`//templstack:page root` SHALL render the page inside the root layout only, and
`//templstack:page bare` inside no layout, so the page writes its own document.
The same words on `//templstack:layout` SHALL apply to every page below that
layout: `root` places the layout directly inside the root layout, `bare`
makes it the outermost one.

#### Scenario: Bare page
- **WHEN** `print.templ` in `posts` marks its page `//templstack:page bare`
- **THEN** `GET /posts/print` renders the page with no layout

#### Scenario: Root only
- **WHEN** a page in `posts` is marked `//templstack:page root`
- **THEN** it is rendered inside the root layout and not inside the `posts` layout

#### Scenario: Bare layout
- **WHEN** the layout of `admin` is marked `//templstack:layout bare`
- **THEN** the pages below `admin` are rendered inside that layout only

### Requirement: Endpoints
A function marked `//templstack:handler` with the signature
`func Name(w http.ResponseWriter, r *http.Request, params...)` SHALL serve
the URL a page in its place would have, by the page rule exactly: a path
parameter of the function replaces the file's own segment. It takes
parameters like a page's and no layouts. A parameter that does not parse SHALL answer a plain 404. Endpoints
SHALL NOT be in the page list. A page and a handler on one path SHALL be an
error at generation.

#### Scenario: Endpoint with a parameter
- **WHEN** `api/item.go` holds `//templstack:handler` above `func Item(w http.ResponseWriter, r *http.Request, id int)` and `GET /api/7` is requested
- **THEN** `Item` is called with `id` equal to `7` and its response is sent as written, as `posts/post.templ` with `Post(id int)` serves `/posts/{id}`

#### Scenario: Parameter that does not parse
- **WHEN** `GET /api/x` is requested
- **THEN** the response is a plain 404 and `Item` is not called

#### Scenario: Page and handler on one path
- **WHEN** `about.templ` holds a page and `about.go` a handler
- **THEN** generation fails and names both

### Requirement: Endpoint methods
An endpoint SHALL answer every method unless its directive lists methods, as
`//templstack:handler GET POST`; another method SHALL get 405 with an `Allow`
header naming the listed ones, and also `HEAD` when `GET` is listed, as the
standard mux answers.

#### Scenario: Listed methods
- **WHEN** an endpoint is marked `//templstack:handler GET POST` and receives `DELETE`
- **THEN** the response has status 405 and `Allow: GET, HEAD, POST`

#### Scenario: No list
- **WHEN** an endpoint without a method list receives `PUT`
- **THEN** the endpoint is called

### Requirement: Cross-origin protection of endpoints
A handler that can be reached with a method other than `GET`, `HEAD` or
`OPTIONS` SHALL get the same cross-origin protection as procedures: the
protection wraps handlers that answer such a method. A cross-site browser
request SHALL be refused with 403, requests from clients that are not
browsers SHALL pass, and `ui.TrustOrigin` SHALL apply.

#### Scenario: Cross-site form post
- **WHEN** a browser submits a form from `https://other.example` to a handler that accepts `POST`
- **THEN** the response has status 403 and the handler is not called

#### Scenario: Endpoint marked open
- **WHEN** the same handler is marked `//templstack:handler POST open`
- **THEN** the cross-site post is accepted

#### Scenario: Safe method from another site
- **WHEN** a cross-site browser sends `GET` to a handler without a method list
- **THEN** the handler runs, since the protection lets `GET`, `HEAD` and `OPTIONS` through; a handler that changes state for a safe method is the author's mistake

#### Scenario: Preflight
- **WHEN** a cross-site `OPTIONS` preflight reaches a handler and the browser then sends a `POST`
- **THEN** the `POST` is refused with 403; a preflight never unlocks the real request

#### Scenario: Request from curl
- **WHEN** `curl -X POST` sends a request with no `Sec-Fetch-Site` and no `Origin`
- **THEN** the handler is called

### Requirement: The open word
`open`, the last word of the directive (`//templstack:handler POST open`), SHALL
turn the protection off for an endpoint meant for other sites. It SHALL be
refused on a handler that answers only `GET`, `HEAD` and `OPTIONS`, since
those reach the handler from any site anyway.

#### Scenario: Open on a safe handler
- **WHEN** a handler is marked `//templstack:handler GET open`
- **THEN** generation fails at the directive, saying open lets other sites send requests that change state and to leave it out

#### Scenario: Open not last
- **WHEN** a handler is marked `//templstack:handler open POST`
- **THEN** generation fails at the directive, saying `open` has to be the last word

### Requirement: Handler beside a more general page
A handler without a method list whose path is more specific than the path of
a page that also matches (`/x/new` beside the page `/x/{id}`) SHALL be an
error at generation, since the standard mux cannot tell them apart. Listing
the handler's methods SHALL resolve it.

#### Scenario: Handler under a page's parameter
- **WHEN** `x/new.go` holds a handler without methods and `x/item.templ` a page `templ Item(id int)`
- **THEN** generation fails and names both, saying `http.ServeMux` cannot tell which one serves the requests both match

#### Scenario: Methods listed
- **WHEN** the same handler is marked `//templstack:handler POST`
- **THEN** generation succeeds

### Requirement: Page list for the new parameter forms
An optional parameter SHALL register both of its paths in the page list. A
rest parameter SHALL register `/files/{...}`, standing for `/files` and every
path below it. Error pages and endpoints SHALL NOT be registered as pages.

#### Scenario: Optional parameter
- **WHEN** a tree has `templ Docs(lang *string)` in `docs.templ`
- **THEN** `/_templstack/pages.js` holds `/docs` and `/docs/{}`

#### Scenario: Rest parameter
- **WHEN** a tree has `templ Files(path []string)` in `files.templ`
- **THEN** `/_templstack/pages.js` holds `/files/{...}`

### Requirement: Entries for endpoints under page patterns
A handler that answers `GET` and whose path a page pattern covers SHALL be
named as never a page, by an entry starting with `!` in the same pattern
syntax, and `ui.RegisterPages` SHALL accept such entries. A handler that
answers only other methods SHALL get no entry.

#### Scenario: Handler under a rest page
- **WHEN** the page `/files/{...}` and a handler at `/files/export` that answers `GET` exist
- **THEN** `/_templstack/pages.js` also holds `!/files/export`

#### Scenario: Handler of another method
- **WHEN** a handler at `/files/export` answers only `POST`
- **THEN** `/_templstack/pages.js` holds no `!` entry for it

### Requirement: Rules for rest, optional and directory parameters
Only the last parameter of a page MAY be a rest or optional parameter. A
layout SHALL NOT take one. A directory parameter SHALL always be present, so a
page SHALL NOT take it as optional. A parameter type from another package
SHALL be imported by the file and exported.

#### Scenario: Rest parameter not last
- **WHEN** a page takes `path []string` followed by another parameter
- **THEN** generation fails at `path`, saying only the last parameter may be a rest parameter

#### Scenario: Optional parameter on a layout
- **WHEN** a layout takes `lang *string`
- **THEN** generation fails at the parameter, saying a layout takes directory parameters, which are always present

#### Scenario: Optional directory parameter
- **WHEN** a page takes `name *string` where a directory declares `//templstack:param name string`
- **THEN** generation fails at the parameter, saying a directory parameter is always present

#### Scenario: Type of another package
- **WHEN** a page takes `c kinds.Color` and the file does not import a package named `kinds`, or the type is unexported
- **THEN** generation fails at the parameter, naming the type and what is missing

### Requirement: Paths judged as escaped
Unclean paths SHALL be judged on the escaped path, as the standard mux does:
an encoded slash inside a segment is data. A parameter value (single,
optional, typed, each rest element) that decodes to exactly `.` or `..` SHALL
name no page.

#### Scenario: Encoded slash
- **WHEN** `GET /posts/a%2Fb` is requested for a page with a `string` parameter
- **THEN** the page is rendered with the value `a/b`

#### Scenario: Dot segment as a value
- **WHEN** `GET /files/%2E%2E` or `GET /posts/%2E` is requested
- **THEN** the path names no page

### Requirement: Directories with one URL and different chains
Two directories that give the same URL (a group beside a plain directory)
with different error-page chains SHALL be an error at generation. Different
layout chains SHALL be accepted, since each page has its own layouts.

#### Scenario: Group beside a directory
- **WHEN** group `marketing` and directory `site` both give pages under `/pricing`, with different error pages
- **THEN** generation fails and names both directories

#### Scenario: Different layouts only
- **WHEN** the same two directories have different layouts and the same error pages
- **THEN** generation succeeds and each page is rendered inside its own layouts

### Requirement: Other methods on a page URL
A page URL requested with a method other than `GET` or `HEAD` SHALL answer
405, even when a parameter would not parse.

#### Scenario: POST with a bad parameter
- **WHEN** `POST /posts/abc` is requested for a page with an `int` parameter
- **THEN** the response is 405

### Requirement: Shape of rest and optional URLs
A rest page SHALL NOT match a URL with an empty last segment (`/files/`), and
an optional page SHALL NOT match a URL with more segments than its
parameters (`/docs/en/more`).

#### Scenario: Empty last segment
- **WHEN** `GET /files/` is requested for the rest page `/files`
- **THEN** the path names no page

#### Scenario: Too many segments
- **WHEN** `GET /docs/en/more` is requested for `templ Docs(lang *string)`
- **THEN** the path names no page

### Requirement: Static beats rest
A static page SHALL win over a rest page that also matches.

#### Scenario: Static page under a rest page
- **WHEN** the rest page `/files/{path...}` and the static page `/files/new` exist and `GET /files/new` is requested
- **THEN** the static page is rendered

### Requirement: Optional page beside an index page
An optional page beside an index page of the same URL SHALL be an error at
generation, naming both.

#### Scenario: Docs twice
- **WHEN** `docs.templ` holds `templ Docs(lang *string)` and `docs/index.templ` holds a page
- **THEN** generation fails and names both, since both serve `/docs`

### Requirement: Decoded before UnmarshalText
A path value SHALL be decoded before `UnmarshalText` reads it.

#### Scenario: Encoded value
- **WHEN** `GET /posts/hello%20world` is requested for a typed parameter
- **THEN** `UnmarshalText` receives `hello world`

## MODIFIED Requirements

### Requirement: Page URLs
The page of `app.templ` and of a file named `index.templ` SHALL have its
directory's URL. The page of any other file SHALL have the directory's URL
plus the file name without its last extension. Underscores in file and
directory names SHALL become hyphens in the URL.

#### Scenario: Index page
- **WHEN** `posts/index.templ` holds a page
- **THEN** `GET /posts` renders it

#### Scenario: Underscore
- **WHEN** `release_notes.templ` in the root holds a page
- **THEN** its URL is `/release-notes`

#### Scenario: Name with a dot
- **WHEN** `report.v2.templ` in the root holds a page
- **THEN** its URL is `/report.v2`

### Requirement: Directives attach to the declaration
A `//templstack:page`, `//templstack:layout`, `//templstack:error` or `//templstack:handler`
directive SHALL sit directly above the function declaration, with no blank
line between. `//templstack:group` SHALL stand in a comment above the package
clause, and `//templstack:param` on a line of its own in a file of the directory.
A detached directive SHALL be an error at the directive.

#### Scenario: Blank line in a Go file
- **WHEN** `about.go` holds `//templstack:page`, a blank line, then `func About() templ.Component`
- **THEN** generation fails with an error at the directive

#### Scenario: Group above the package clause
- **WHEN** `marketing/a.go` holds `//templstack:group` in the comment above `package marketing`
- **THEN** `marketing` is a group

### Requirement: Path parameters
A parameter of a page SHALL be a path parameter, of type `string`, `int`, a
named type whose pointer implements `encoding.TextUnmarshaler`, a pointer to
one of these as the last parameter, or `[]string` as the last parameter.
When no enclosing directory declares a parameter of that name, the file's own
segment SHALL become that parameter. A directory SHALL become a parameter
through a directive `//templstack:param name type` in one of its files. A layout
MAY take parameters declared by its own or an enclosing directory. Values
SHALL be read from the request's path.

#### Scenario: File parameter
- **WHEN** `posts/post.templ` holds a page `templ Post(id int)` and `GET /posts/42` is requested
- **THEN** the page is rendered with `id` equal to `42`

#### Scenario: Value of the wrong type
- **WHEN** the same page is requested as `/posts/abc`
- **THEN** the response is 404

#### Scenario: Directory parameter
- **WHEN** directory `users/user` declares `//templstack:param name string` and holds `settings.templ` with a page taking `name string`
- **THEN** `GET /users/ana/settings` renders it with `name` equal to `ana`

#### Scenario: Static beats parameter
- **WHEN** `posts` holds both `new.templ` and a page with a file parameter
- **THEN** `GET /posts/new` renders the page of `new.templ`

#### Scenario: Unknown parameter
- **WHEN** a page takes two parameters and no enclosing directory declares either
- **THEN** generation fails with an error at the component

#### Scenario: Unsupported type
- **WHEN** a page takes a parameter of type `float64`
- **THEN** generation fails with an error at the parameter

## REMOVED Requirements

### Requirement: Not-found page
**Reason**: The error page (`//templstack:error`) covers paths that name no page
and failed renders with one component, nearest in the tree.
**Migration**: Replace `//templstack:notfound` above `templ Missing()` with
`//templstack:error` above `templ Missing(status int)`. Generation reports
`//templstack:notfound` as an error that names `//templstack:error`.

### Requirement: File names and URL segments
The URL segment of a file SHALL be its name without its last extension, so
`todos.json.go` serves `/todos.json` and `feed.xml.go` serves `/feed.xml`.
Underscores SHALL still become hyphens.

#### Scenario: Handler named todos.json.go
- **WHEN** `todos.json.go` holds a handler and `todos.templ` a page
- **THEN** the handler serves `/todos.json` and the page serves `/todos`

#### Scenario: Handler named feed.xml.go
- **WHEN** `feed.xml.go` holds a handler
- **THEN** it serves `/feed.xml`

#### Scenario: Index with a dot
- **WHEN** `index.v2.templ` holds a page
- **THEN** it is the page `/index.v2`, not the index

#### Scenario: Name made only of extensions
- **WHEN** a file is named `.json.go`
- **THEN** it is left out, as the Go tool leaves it out

#### Scenario: Same URL from a handler and a page
- **WHEN** `a.b.go` holds a handler and `a.b.templ` a page
- **THEN** generation fails and names both, since both serve `/a.b`
