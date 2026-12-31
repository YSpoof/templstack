# routing Specification

## Purpose

Derives an application's URLs from its files and directories, and generates
the HTTP handler that serves its pages inside their layouts.

## Requirements

### Requirement: Route tree
A route tree SHALL start at the directory that holds a file `app.templ`. Each
directory in the tree SHALL be an ordinary Go package. The root directory's
URL SHALL be `/`. A subdirectory SHALL add its name as one URL segment.
Directories named `testdata` or starting with `.` or `_` SHALL be ignored.

#### Scenario: Subdirectory
- **WHEN** the root holds a directory `posts` with a page
- **THEN** that page's URL starts with `/posts`

#### Scenario: Ignored directory
- **WHEN** the root holds a directory `_drafts` with a page
- **THEN** that page has no URL

#### Scenario: Directory without Go files
- **WHEN** the root holds a directory `docs` with no Go or `.templ` files and a subdirectory `guide` with a page in `index.templ`
- **THEN** that page's URL is `/docs/guide`

### Requirement: Pages
A templ component marked with the directive comment `//templstack:page` on the
line directly above `templ Name(params)` SHALL be the page of its file; its
name is free. A function in a plain `.go` file returning `templ.Component`
and marked the same way SHALL also be a page. A file SHALL hold at most one
page. A page SHALL take no context parameter.

#### Scenario: Templ page
- **WHEN** `about.templ` in the root holds `//templstack:page` above `templ About()`
- **THEN** `GET /about` renders `About`

#### Scenario: Page in plain Go
- **WHEN** `about.go` in the root holds `//templstack:page` above `func About() templ.Component`
- **THEN** `GET /about` renders it

#### Scenario: File without a page
- **WHEN** a `.templ` file in the tree has no component marked as a page
- **THEN** it adds no URL

#### Scenario: Two pages in one file
- **WHEN** a file marks two components as pages
- **THEN** generation fails with an error at the second one, in the `.templ` file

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

### Requirement: Exported names below the root
A page, layout or not-found component in a directory below the root SHALL
have an exported name, because the generated handler calls it from the root
package. An unexported one SHALL be an error at its declaration.

#### Scenario: Unexported page in a subdirectory
- **WHEN** `posts/post.templ` marks `templ post(id int)` as a page
- **THEN** generation fails with an error at `post` saying it must be exported

### Requirement: Layouts
A templ component marked `//templstack:layout` SHALL wrap every page of its
directory and of all directories below, with the root's layout outermost.
The page SHALL be rendered where the layout writes `{ children... }`. A
directory SHALL hold at most one layout.

#### Scenario: Nested layouts
- **WHEN** the root and the directory `posts` each have a layout and `GET /posts` is requested
- **THEN** the page is rendered inside the `posts` layout, which is rendered inside the root layout

#### Scenario: Page outside the directory
- **WHEN** `GET /about` is requested and only `posts` has its own layout
- **THEN** the page is rendered inside the root layout only

#### Scenario: Two layouts in one directory
- **WHEN** a directory marks two components as layouts
- **THEN** generation fails with an error at the second one

### Requirement: Path parameters
A parameter of a page SHALL be a path parameter read from the request's path,
of type `string`, `int`, a named type whose pointer implements
`encoding.TextUnmarshaler`, or, as the last parameter, a pointer to one of
these or `[]string`. A directory SHALL become a parameter through
`//templstack:param name type` in one of its files; a name no enclosing directory
declares SHALL be the file's own segment. A layout MAY take parameters
declared by its own or an enclosing directory.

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

### Requirement: Integer values in canonical form
An `int` path value SHALL match only in canonical decimal form: no leading
zeros, no plus sign, no negative zero. A value in any other form SHALL match
no page, so each page has one URL per value.

#### Scenario: Leading zero
- **WHEN** a page `templ Post(id int)` serves `/posts/{id}` and `GET /posts/042` is requested
- **THEN** the response is 404

#### Scenario: Plus sign and negative zero
- **WHEN** `GET /posts/+42` or `GET /posts/-0` is requested
- **THEN** the response is 404

#### Scenario: Negative value
- **WHEN** `GET /posts/-3` is requested
- **THEN** the page is rendered with `id` equal to `-3`

### Requirement: Generated handler
The generator SHALL write a function `Handler() http.Handler` into the root
package. It SHALL serve every page for `GET` and `HEAD`, and for `POST` when
the query's `_form` names a form of the tree, behind the cross-origin
protection of protected endpoints. It SHALL answer other methods on a page's
URL, and `POST` without `_form`, with 405, serve the browser files, redirect
a page's other address form, and answer other paths with 404. Two pages
with one URL SHALL be an error at generation.

#### Scenario: Whole application
- **WHEN** a program serves `Handler()`
- **THEN** every page of the tree and the browser runtime are reachable without further setup

#### Scenario: Wrong method
- **WHEN** `POST /about` is requested without `_form` and `/about` is a page
- **THEN** the response is 405

#### Scenario: Wrong method and wrong value type
- **WHEN** `POST /posts/abc` is requested without `_form` and `/posts/{id}` is a page with an `int` parameter
- **THEN** the response is 405

#### Scenario: Form submission on a page URL
- **WHEN** `POST /about?_form=signup` is requested, `/about` is a page and `signup` a form of the tree
- **THEN** the form's submission is served

#### Scenario: Wrong method on no page
- **WHEN** `POST /nothing-here` is requested and no page has that URL
- **THEN** the response is 404

#### Scenario: Endpoint meeting a page's POST
- **WHEN** a page `/users/{name}` and an endpoint `//templstack:handler POST` at `/{section}/admin` are in one tree
- **THEN** generation fails, naming both, as http.ServeMux could not tell which serves `POST /users/admin`

#### Scenario: Conflict
- **WHEN** `posts.templ` in the root and `posts/index.templ` both hold a page
- **THEN** generation fails and names both files

#### Scenario: Other form of a page
- **WHEN** `/about` is a page of a tree without `//templstack:slash` and `GET /about/` is requested
- **THEN** the response is a 308 redirect to `/about`

### Requirement: Clean paths first
A request whose path is not in its canonical spelling SHALL be redirected
with status 307, once, before anything else reads it, whatever the method. The canonical spelling SHALL be the RFC 3986
normal form of each segment (escapes upper case, escapes of unreserved
characters decoded, all else as written; an escaped `.` or `..` segment
kept escaped), then the path cleaned: no dot elements or repeated slashes. The target SHALL be that
path plus the query only: never another scheme or host.

#### Scenario: Dot element
- **WHEN** `GET /posts/../about` is requested
- **THEN** the response is a 307 redirect to `/about`

#### Scenario: Repeated slash with a query
- **WHEN** `POST //about?x=1` is requested
- **THEN** the response is a 307 redirect to `/about?x=1`

#### Scenario: Path that looks like a host
- **WHEN** `GET //evil.example/x` is requested
- **THEN** the response is a 307 redirect to `/evil.example/x`, on the same host

#### Scenario: Absolute request line
- **WHEN** the request line is `GET http://other.example/a/../b HTTP/1.1`
- **THEN** the `Location` of the 307 redirect is `/b`

#### Scenario: Encoded letter
- **WHEN** `GET /%61bout?x=1` or `POST /%61bout` is requested
- **THEN** the response is a 307 redirect to `/about?x=1` or `/about`, and `Serves` is true

#### Scenario: Unclean and another spelling
- **WHEN** `GET /posts/../%61bout` is requested
- **THEN** the response is one 307 redirect to `/about`

#### Scenario: Lower-case escapes
- **WHEN** `GET /users/caf%c3%a9/settings` is requested
- **THEN** the response is a 307 redirect to `/users/caf%C3%A9/settings`

#### Scenario: Escaped tilde
- **WHEN** `GET /users/a%7Eb/settings` is requested
- **THEN** the response is a 307 redirect to `/users/a~b/settings`

#### Scenario: Reserved character raw or escaped
- **WHEN** `GET /users/a$b/settings` or `GET /users/a%24b/settings` is requested
- **THEN** each is answered 200 without a redirect, the page receiving the value `a$b`

#### Scenario: Malformed escape
- **WHEN** the request line is `GET /%zz HTTP/1.1`
- **THEN** the response is 400

#### Scenario: Encoded slash alone
- **WHEN** `GET /%2F` is requested
- **THEN** the tree's not-found page answers 404, and `Serves` is false

### Requirement: Browser files outside the page routes
The framework's path prefix (`/_templstack/`) SHALL be served by the browser files
handler before page routes are considered, and so SHALL the prefix without
its trailing slash. No page SHALL receive a path under that prefix, also not
a page whose first segment is a parameter. The prefix SHALL be matched on the
canonical path's segments: a segment holding an encoded slash is not the
prefix.

#### Scenario: Prefix beside a root parameter page
- **WHEN** the root holds a page with a file parameter and `GET /_templstack` is requested
- **THEN** the browser files handler answers and the page is not rendered

#### Scenario: Prefix in another spelling
- **WHEN** `GET /%5Ftemplstack/exprs.js` or `GET /_templstack/%65xprs.js` is requested
- **THEN** the response is a 307 redirect to `/_templstack/exprs.js`

#### Scenario: Encoded slash after the prefix name
- **WHEN** `GET /_templstack%2Fexprs.js` is requested
- **THEN** the browser files do not answer, the tree's not-found page answers 404, and `Serves` is false

#### Scenario: Service worker files in another spelling
- **WHEN** the tree's `ServiceWorker` wrapper gets `GET /%5Ftemplstack/serviceWorker.js` or `GET /_templstack/%73erviceWorkerBuild.js`
- **THEN** the wrapper does not answer it: the tree redirects it to the plain spelling, and `Serves` agrees

#### Scenario: Assets mounted alone
- **WHEN** `ui.Assets()` serves `GET /_templstack/%72untime.js` without a generated handler around it
- **THEN** it answers 404 with `Cache-Control: no-store`

### Requirement: Route packages do not import the root
A route package below the root SHALL NOT import the root package, because the
root package imports every route package for its handler. Such an import
SHALL be an error at the import.

#### Scenario: Import of the root
- **WHEN** `posts/post.templ` imports the root package
- **THEN** generation fails with an error at that import

### Requirement: Reserved names in the root package
The root package SHALL NOT declare at package level the names `Handler`,
`ServiceWorker`, `http`, `strconv`, `strings`, `path`, `url`, or a name
starting with `templstack`, since the generated handler file declares or
imports them. Such a declaration SHALL be an error at its name.

#### Scenario: Own helper named like generated code
- **WHEN** the root package declares `func templstackHelper()`
- **THEN** generation fails with an error at `templstackHelper`

#### Scenario: Own Handler
- **WHEN** the root package declares `var Handler http.Handler`
- **THEN** generation fails with an error at `Handler`

#### Scenario: Own ServiceWorker
- **WHEN** the root package declares `func ServiceWorker()`
- **THEN** generation fails with an error at `ServiceWorker`

#### Scenario: Own url
- **WHEN** the root package declares `const url = "/home"`
- **THEN** generation fails with an error at `url`

### Requirement: Characters of file and directory names
A file or directory name in a route tree SHALL use only letters of any
script, digits, `-`, `_` (written as `-` in the URL), `.` and `~`. Any other
character SHALL be an error at generation that names the page and the
segment.

#### Scenario: Letters of another script
- **WHEN** the root holds `über_uns.templ` with a page
- **THEN** its URL is `/über-uns`

#### Scenario: Forbidden character
- **WHEN** the root holds `a+b.templ` with a page
- **THEN** generation fails with an error naming that page and the segment `a+b`

### Requirement: Directives attach to the declaration
A `//templstack:page`, `//templstack:layout`, `//templstack:error`,
`//templstack:handler` or `//templstack:middleware` directive SHALL sit directly
above the function declaration, with no blank line between.
`//templstack:group` SHALL stand in a comment above the package clause, and
`//templstack:param` on a line of its own in a file of the directory. A
detached directive SHALL be an error at the directive.

#### Scenario: Blank line in a Go file
- **WHEN** `about.go` holds `//templstack:page`, a blank line, then `func About() templ.Component`
- **THEN** generation fails with an error at the directive

#### Scenario: Group above the package clause
- **WHEN** `marketing/a.go` holds `//templstack:group` in the comment above `package marketing`
- **THEN** `marketing` is a group

#### Scenario: Detached middleware
- **WHEN** `admin/auth.go` holds `//templstack:middleware`, a blank line, then `func RequireAdmin(next http.Handler) http.Handler`
- **THEN** generation fails with an error at the directive

### Requirement: Route tree written whole or not at all
When any error is found in a route tree, the command SHALL write no route
handler for it and leave the previous one unchanged; otherwise it SHALL write
the handler for the whole tree. Each error SHALL be printed once.

#### Scenario: One bad page
- **WHEN** one page of a tree with ten pages has an unsupported parameter type
- **THEN** the previous handler file is unchanged and that error is printed once

### Requirement: A route tree not written holds back its importers
When a route tree is not written because of an error, packages outside the
tree that import it SHALL NOT be written either, and the report SHALL name
them once.

#### Scenario: Importer of a failed tree
- **WHEN** the tree rooted at `site` has a route error and the package `cmd/tool` outside it imports `site`
- **THEN** neither the handler of `site` nor the generated files of `cmd/tool` are written

### Requirement: Generating from a subdirectory
Running `templstack generate` on a directory inside a route tree SHALL also
regenerate the route handler of that tree.

#### Scenario: Subdirectory given
- **WHEN** a page is added in `posts/` and `templstack generate ./posts` runs
- **THEN** the root's handler serves the new page

### Requirement: Nested modules and build constraints
A directory below the root that holds its own `go.mod` SHALL NOT be part of
the route tree, nor anything below it. A Go file excluded by its build
constraints for the current platform SHALL NOT be routed.

#### Scenario: Nested module
- **WHEN** `tools/` below the root has its own `go.mod` and a page
- **THEN** that page has no URL

#### Scenario: Excluded file
- **WHEN** `debug.go` with `//go:build ignore` marks a page
- **THEN** that page has no URL

### Requirement: Route errors point into the source
Every route error SHALL be reported as `file:line:column: message`, with the
position in the `.templ` file for a component written in templ and in the
`.go` file otherwise.

#### Scenario: Directive in a templ file
- **WHEN** `about.templ` marks a component `//templstack:page` that takes a parameter of type `bool`
- **THEN** the error names `about.templ` and the line of the component

### Requirement: Page list for client navigation
The generated route handler SHALL register the tree's page patterns at
program start, once however often `Handler()` is called: literal segments,
`{}` for a parameter segment, `/` for the root, never the not-found page. It
SHALL serve as `/_templstack/pages.js` its own tree's patterns only. A
program without route trees SHALL serve the patterns of its
`ui.RegisterPages` calls, or `null` without any. What the browser does with
it: `client-navigation`.

#### Scenario: Patterns of a tree
- **WHEN** a tree has the pages `/`, `/about` and `/posts/{id}` and a not-found page
- **THEN** `/_templstack/pages.js` exports `/`, `/about` and `/posts/{}`, and nothing for the not-found page

#### Scenario: Handler called twice
- **WHEN** a program calls `Handler()` twice
- **THEN** each pattern is in the list once

#### Scenario: Handler never called
- **WHEN** a program links a route package but never calls `Handler()`
- **THEN** the tree's patterns are still registered at program start, and its build value counts them

#### Scenario: Two trees
- **WHEN** a program serves the handlers of two route trees
- **THEN** each handler's list holds the patterns of its own tree only

### Requirement: Index pages take no file parameter
The page of `app.templ` or of a file named `index.templ` SHALL NOT take a
parameter that stands for the file's segment, since it has none; that SHALL be
an error at the component.

#### Scenario: Index page with a parameter
- **WHEN** `posts/index.templ` holds a page `templ Index(id int)` and no directory declares `id`
- **THEN** generation fails at the component

### Requirement: Parameter names along a path
Parameter names along one path SHALL differ, and two routes that differ only
in the names of their parameters SHALL conflict.

#### Scenario: Same name twice
- **WHEN** a path has a directory parameter `id` and a page whose file parameter is also `id`
- **THEN** generation fails with an error naming both

#### Scenario: Routes differing only in names
- **WHEN** `posts/{id}` and `posts/{slug}` both have pages
- **THEN** generation fails and names both files

### Requirement: One app.templ per tree
An `app.templ` below the root of a route tree SHALL be an error, since a tree
has one root.

#### Scenario: Second root
- **WHEN** `admin/app.templ` exists below a root that holds `app.templ`
- **THEN** generation fails at `admin`

### Requirement: Directives and imports that are errors
A dot import of templ, an unknown directive (`//templstack:` followed by an
unknown word), a directive with arguments where none are taken, and a second
directive on one function SHALL be errors at generation, at the directive or
the import.

#### Scenario: Unknown directive
- **WHEN** a component has `//templstack:pgae` above it
- **THEN** generation fails at the directive

#### Scenario: Directive with arguments
- **WHEN** a component has `//templstack:page now` above it
- **THEN** generation fails at the directive

#### Scenario: Two directives on one function
- **WHEN** a component has `//templstack:page` and `//templstack:layout` above it
- **THEN** generation fails at the second directive

#### Scenario: Dot import of templ
- **WHEN** a route package has `import . "github.com/a-h/templ"`
- **THEN** generation fails at the import

### Requirement: Directory parameters are validated
A directory parameter declared with `//templstack:param` SHALL be validated (name
and type) even when no page below it takes it.

#### Scenario: Unused bad declaration
- **WHEN** a directory declares `//templstack:param id float64` and no page takes `id`
- **THEN** generation fails at the directive

### Requirement: OPTIONS on a page
`OPTIONS` on a page's URL SHALL answer 405.

#### Scenario: OPTIONS request
- **WHEN** `OPTIONS /about` is requested and `/about` is a page
- **THEN** the response is 405

### Requirement: Error page
A templ component marked `//templstack:error` with the signature
`templ Name(status int)` SHALL render for a path that names no page, with
status 404, for a page whose render fails, with status 500 and no detail
of the failure on the page, and for a page that failed with `ui.Fail`, with
the status it chose, for the requests that ask for a page ("An error answer
follows Accept"): one that names `text/html` or `application/xhtml+xml` in its
`Accept`, as every browser navigation, the runtime's navigation in place and
`uitest`'s `Get` send. A request without `Accept` does not ask for a page: it
gets the plain answer. Its response SHALL carry the page header, so
in-place navigation shows it, as the requirement "The page header" of
`client-navigation` says; a plain error answer carries none.

#### Scenario: Path that names no page
- **WHEN** an error page exists and `GET /admin/nothing` is requested with `Accept: text/html`
- **THEN** the response has status 404, the error page rendered with `status` equal to `404` (`ui` `TestErrorAnswerFollowsAccept`)

#### Scenario: Path that names no page, without Accept
- **WHEN** an error page exists and `GET /admin/nothing` is requested without an `Accept` header
- **THEN** the response has status 404, the plain `404 page not found` with `Cache-Control: no-store` and no error page (`ui` `TestErrorAnswerFollowsAccept`)

#### Scenario: Failing page
- **WHEN** a page's render returns an error with the message `db down`
- **THEN** the response has status 500, the error page rendered with `status` equal to `500`, and no `db down` in it

#### Scenario: Shown in place
- **WHEN** a visitor follows a link to a listed page whose render fails
- **THEN** the error page is shown in place, since its response carries the page header

#### Scenario: Chosen status
- **WHEN** an error page exists and a page renders `@ui.Fail(410)`
- **THEN** the response has status 410, the error page rendered with `status` equal to `410`, and the page header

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
plain 404 (`http.Error`, text, no page header), a page that fails SHALL
get the plain 500 without the header, and a page that failed with `ui.Fail`
SHALL get the plain answer of its status without the header. A plain answer
SHALL never carry the page header.

#### Scenario: No error page, unknown path
- **WHEN** no component is marked `//templstack:error` and `GET /nothing-here` is requested
- **THEN** the response is the plain 404 and carries no page header

#### Scenario: No error page, failing page
- **WHEN** no error page exists and a page's render fails
- **THEN** the response is the plain 500 without the page header

#### Scenario: No error page, chosen status
- **WHEN** no error page exists and a page renders `@ui.Fail(403)`
- **THEN** the response is the plain 403 without the page header

### Requirement: Error pages fall back
When the nearest error page, or a layout around it, fails to render, or
fails with `ui.Fail`, the next error page up the tree SHALL be tried. The
plain answer SHALL be sent only when none renders, with no detail and
without the page header. Error pages SHALL be tried nearest first, each
keeping the status of the request (404, 500 or the status `ui.Fail` chose
for the page), and the plain answer of that status SHALL follow when none
renders.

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

#### Scenario: Error page that fails with a status
- **WHEN** a page renders `@ui.Fail(403)` and its nearest error page renders `@ui.Fail(500)`
- **THEN** the next error page up the tree is rendered with `status` equal to `403`, and the response has status 403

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
`//templstack:page bare` inside no application layout, in the framework's
default document (`page-rendering`). The same words on `//templstack:layout`
SHALL apply to every page below that layout: `root` places the layout directly
inside the root layout, `bare` makes it the outermost one. A tree without a
root layout, a route with no layout and an error page without layouts SHALL
render in the default document, every one of them a page with a page region
(`Page.Region`) and, when views are on, a view listed in `TreeSpec.Views`. A
support package of its own SHALL provide `Document(children C) C` beside
`Wrap` and `PageRegion`.

#### Scenario: Bare page
- **WHEN** `print.templ` in `posts` marks its page `//templstack:page bare`
- **THEN** `GET /posts/print` renders the page with no application layout, in the default document, and the generated handler writes `Document(PageRegion(Print()))`

#### Scenario: Root only
- **WHEN** a page in `posts` is marked `//templstack:page root`
- **THEN** it is rendered inside the root layout and not inside the `posts` layout

#### Scenario: Bare layout
- **WHEN** the layout of `admin` is marked `//templstack:layout bare`
- **THEN** the pages below `admin` are rendered inside that layout only

#### Scenario: A tree without a root layout
- **WHEN** a tree has no root layout
- **THEN** each page and the error page are written `Document(PageRegion(...))`, every page has a region and the bare page is in `TreeSpec.Views`

#### Scenario: Error page without layouts
- **WHEN** a tree has an error page and no layout
- **THEN** the handler writes `Document(PageRegion(Oops(status)))` for it

### Requirement: Endpoints
A function marked `//templstack:handler` with the signature `func Name(w
http.ResponseWriter, r *http.Request, params...)` SHALL serve the URL a page
in its place would have, by the page rule exactly: a path parameter of the
function replaces the file's own segment. It takes parameters like a page's
and no layouts. A path value that does not decode (an `int` that does not
parse, a segment that is empty, `.` or `..`, malformed, holding `/`, `\` or
NUL once decoded, or, for a `string` or rest value, not valid UTF-8 once
decoded) SHALL NOT reach the handler: it SHALL answer exactly as a path that
names nothing under the same directory (status, body and every header but
`Date`), written behind the middleware that already ran, for every method and
every `Accept`, so that a handler a guard hides and a name nothing declares
answer alike. A segment exactly `%2F` under a catch-all SHALL name nothing.
The generated handler writes it with `RouteNotFound(templstackNotFound)`.
Endpoints SHALL NOT be in the page list. A page and a handler on one path
SHALL be an error at generation.

#### Scenario: Endpoint with a parameter
- **WHEN** `api/item.go` holds `//templstack:handler` above `func Item(w http.ResponseWriter, r *http.Request, id int)` and `GET /api/7` is requested
- **THEN** `Item` is called with `id` equal to `7` and its response is sent as written, as `posts/post.templ` with `Post(id int)` serves `/posts/{id}`

#### Scenario: Parameter that does not parse
- **WHEN** `GET /api/x` is requested
- **THEN** the response is that of a path that names nothing under the same directory and `Item` is not called

#### Scenario: A value that does not decode
- **WHEN** a handler of a directory with an error page and middleware (`admin`) and one of a directory with neither (`open`) take a catch-all `path []string` and an `int`, and `GET`, `HEAD`, `POST`, a navigation in place and a page data request ask `/admin/files/%2E`, `/admin/files/a%2Fb`, `/admin/files/a%00`, `/admin/files/a/%2F` and `/admin/users/x1`, and the same under `/open`, each with no `Accept`, `text/html` and `*/*`, with and without a guard that refuses
- **THEN** each answer is 404 and equals, in status, body and every header but `Date`, that of `/admin/nothing` or `/admin/users/1/nothing` (`/open/…` for the other), and the values that decode (`/admin/files/a/b`, `/admin/users/7`, `/open/files/a%20b`, `/open/users/7`) reach the handlers (`internal/routes/handlertest` `TestBadHandlerValueAnswersAsUnknown`)

#### Scenario: A segment that is exactly %2F
- **WHEN** `GET /admin/files/a/%2F` is requested with `Accept: text/html` behind a middleware of `admin` that refuses with 403, and then past it with `Accept: text/html` and with `Accept: */*`
- **THEN** the first answers 403 with `admin`'s error page for 403, the second 404 with `admin`'s error page, the third the plain `404 page not found` with `Cache-Control: no-store` (`internal/routes/handlertest` `TestEscapedSlashSegmentNamesNothing`)

#### Scenario: The generated handler
- **WHEN** the handler of a tree with a handler that takes path values is generated
- **THEN** each conversion that fails calls `RouteNotFound(templstackNotFound)` and returns, as the golden file shows (`internal/routes` `TestGolden`, `golden/realhandler`)

#### Scenario: Page and handler on one path
- **WHEN** `about.templ` holds a page and `about.go` a handler
- **THEN** generation fails and names both

#### Scenario: A value that is not UTF-8
- **WHEN** `/admin/files/%FF`, `/admin/files/a/%C0%AF/b` and the same under `/open` are asked, by `GET`, `HEAD` and `POST`, with and without a refusing guard
- **THEN** each answers as the unknown path under the same directory (`internal/routes/handlertest` `TestMoreBadHandlerValuesAnswerAsUnknown`)

### Requirement: Endpoint methods
An endpoint SHALL answer every method unless its directive lists methods, as
`//templstack:handler GET POST`; another method SHALL get 405 with an `Allow`
header naming the listed ones, and also `HEAD` when `GET` is listed, as the
standard mux answers, and `Cache-Control: no-store`, whatever the route's
chain set. A handler that lists methods SHALL answer another
method with that 405 whatever the path value, a value that does not decode
included, where a path that names nothing answers 404: its pattern is shown,
a documented difference. With a listed method such a value answers as a path
that names nothing.

#### Scenario: Listed methods
- **WHEN** an endpoint is marked `//templstack:handler GET POST` and receives `DELETE`
- **THEN** the response has status 405 and `Allow: GET, HEAD, POST`

#### Scenario: No list
- **WHEN** an endpoint without a method list receives `PUT`
- **THEN** the endpoint is called

#### Scenario: The 405 is not stored
- **WHEN** `POST` and `PUT` ask a handler that lists `GET`, and `PUT` and `DELETE` ask a page, with no `Accept`
- **THEN** each answer is 405 with an `Allow` and `Cache-Control: no-store` (`internal/routes/handlertest` `TestMethodNotAllowedIsNotStored`)

#### Scenario: A listed handler shows its pattern
- **WHEN** `PUT /open/items/x1` and `PUT /open/items/1/nothing` ask a handler that lists `GET`, and `GET /open/items/x1` asks it with `Accept: */*`
- **THEN** the first answers 405 with `Allow: GET, HEAD` and `no-store`, the second 404, and the third equals `GET /open/items/1/nothing` with `Accept: */*` in status, body and every header but `Date` (`internal/routes/handlertest` `TestListedMethodsShowThePattern`)

#### Scenario: The 405 behind a public chain
- **WHEN** a chain sets `Cache-Control: public, max-age=60` and `CDN-Cache-Control`, with and without a cookie, and the route handler then answers the mux's 405
- **THEN** it is `no-store` without the CDN field (`ui` `TestRouteAnswerCache`)

### Requirement: Cross-origin protection of endpoints
A handler that can be reached with a method other than `GET`, `HEAD` or
`OPTIONS` SHALL get the same cross-origin protection as procedures: the
protection wraps handlers that answer such a method. A cross-site browser
request SHALL be refused with 403, requests from clients that are not
browsers SHALL pass, and `ui.TrustOrigin` SHALL apply to endpoints. The
check SHALL run before any middleware at every address of a route tree, a
page and a path that names no page included, with one answer, so a
cross-site request with an unsafe method reaches application code only at
an endpoint that admits it, for a method it lists: an open one, or a
protected one for a trusted origin. Every refusal SHALL be one answer, at
every address of a route tree, another spelling of a path included, before
its 307, and another spelling of a path before the 307 `ui.Rules` answers
it with, at the framework's own endpoints and at the files it serves (the
runtime's modules, views, code modules, `pages.js`, `exprs.js`, the service
worker's files, a `ui.Files` set), for every unsafe method, before the
method or the name is read:
`403`, `403 forbidden: cross-site request`, `Content-Type: text/plain;
charset=utf-8`, `X-Content-Type-Options: nosniff`, `Cache-Control:
no-store`. A present but empty `Sec-Fetch-Site` SHALL count as none at every
address. A same-origin request SHALL keep its own answer there, and every
error answer of the framework, the 405 of a method an address does not
take included, SHALL carry `Cache-Control: no-store`. A redirect rule of
`ui.Rules` is the application's own and SHALL answer every request, a
cross-site one included; its destination runs its own check.

#### Scenario: Cross-site form post
- **WHEN** a browser submits a form from `https://other.example` to a handler that accepts `POST`
- **THEN** the response has status 403 and the handler is not called

#### Scenario: Endpoint marked open
- **WHEN** the same handler is marked `//templstack:handler POST open`
- **THEN** the cross-site post is accepted, through the handler's middleware (`ui/uitest` `TestOpenEndpointTakesOtherSites`)

#### Scenario: No application code for a cross-site request
- **WHEN** a browser sends `POST`, `PUT`, `DELETE` or `PATCH` from another site, or with a foreign `Origin` and no `Sec-Fetch-Site`, to a page, a path that names no page, an endpoint or a form post address, behind a root middleware that refreshes a session token, under a guard or not
- **THEN** each answers the same 403, the middleware does not run and no `Set-Cookie` is sent; a same-origin request reaches the middleware (`ui/uitest` `TestCrossSiteReachesNoChain`, `TestSameOriginReachesTheChain`)

#### Scenario: One refusal everywhere
- **WHEN** a browser sends `POST`, `PUT`, `DELETE`, `PATCH` or a custom method marked cross-site or same-site, with a foreign or `null` `Origin` and no `Sec-Fetch-Site`, or from a trusted origin marked cross-site, to a page, a parameter page, the other slash form, another spelling of a path, that address behind `ui.Rules`, a path that names nothing, a form post, an upload hook, a page data request, a protected endpoint, an open endpoint for a method it does not list, with a chain above or none, to a procedure, shard, resource, stream, the live connection, live names or detach, with `X-Templstack-Request` or without, or to a runtime module, the recover script, `pages.js`, `exprs.js`, a view or code module, the stylesheet's name, the service worker or its build module, a file set's file or a name of no file
- **THEN** every refused request gets the same status, headers but `Date` and body (`ui/uitest` `TestCrossSiteRefusalIsOneAnswer`)

#### Scenario: Same origin keeps its answer
- **WHEN** the same methods reach the framework's endpoints and files from the same origin
- **THEN** an endpoint answers 405 with `Allow: POST` to another method than `POST`, a file 405 with `Allow: GET, HEAD`, a name of no file 404, an escaped name its 307, none of them the cross-site refusal, each error with `Cache-Control: no-store` (`ui/uitest` `TestSameOriginKeepsItsAnswer`)

#### Scenario: An empty Sec-Fetch-Site
- **WHEN** an unsafe request carries `Sec-Fetch-Site` with an empty value, with an `Origin` equal to the Host, none, or a foreign one, to a page, a path that names nothing, a protected or open endpoint, a form post, an upload hook or a procedure
- **THEN** it gets exactly the answer of the same request without the header: served without a foreign `Origin`, the one 403 with one but at the open endpoint (`ui/uitest` `TestEmptyFetchSiteIsNone`)

#### Scenario: A trusted origin
- **WHEN** a browser marks a `POST` from an origin `ui.TrustOrigin` names cross-site, to a protected endpoint, an open one, a page, a path that names no page, a form post address or a procedure
- **THEN** both endpoints serve it through their middleware; every other address answers 403 before any middleware, a guarded page as a path that names none; without `Sec-Fetch-Site` its `Origin` passes everywhere, as behind a proxy that rewrites `Host` (`ui/uitest` `TestTrustedOriginReachesOnlyEndpoints`)

#### Scenario: An endpoint's cache headers
- **WHEN** a form post or page data request reaches an endpoint whose middleware or function sets `Cache-Control`, or neither does
- **THEN** the answer carries exactly that, or none; a guard's refusal there carries the `no-store` of a path that names no page (`ui/uitest` `TestEndpointKeepsTheCacheItsChainSets`, `TestGuardedPageAnswersAsNoPage`)

#### Scenario: A redirect rule answers every request
- **WHEN** a browser sends a `POST` marked cross-site, with a foreign `Origin` and no `Sec-Fetch-Site`, or from a trusted origin marked cross-site, to a path a `ui.Rules` redirect rule with status 308 matches, whose destination is an open endpoint or a protected one, and follows the redirect
- **THEN** the rule answers 308 with its `Location`; the open endpoint serves the post; the protected one gives the one 403, but serves the trusted origin (`ui/uitest` `TestRulesRedirectAnswersEveryRequest`)

#### Scenario: Handler generated before the rule
- **WHEN** a program upgrades `ui` without generating its handler again
- **THEN** `Behind` knows a protected endpoint by the `RouteProtect` wrapper around it or outside it, so every address is protected and an open endpoint keeps taking other sites' requests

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
an encoded slash or dot inside a segment is data. A parameter value (single,
optional, typed, each rest element) that decodes to exactly `.` or `..` SHALL
name no page. So SHALL a `string`, optional or rest value whose decoded bytes
are not valid UTF-8, answered as any unknown path (404, the tree's error
page); a typed parameter's `UnmarshalText` decides for its own type.

#### Scenario: Encoded slash
- **WHEN** `GET /posts/a%2Fb` is requested for a page with a `string` parameter
- **THEN** the page is rendered with the value `a/b`

#### Scenario: Dot segment as a value
- **WHEN** `GET /files/%2E%2E` or `GET /posts/%2E` is requested
- **THEN** the path names no page

#### Scenario: Encoded dot in another spelling
- **WHEN** `GET /users/%2e./settings` is requested
- **THEN** the response is a 307 redirect to `/users/%2E%2E/settings`, which names no page

#### Scenario: Encoded slash is not a literal route
- **WHEN** `GET /posts%2Fmembers` is requested beside the page `/posts/members` and a root page `/{name}`
- **THEN** the root page receives the one segment `posts/members`, not the page `/posts/members`

#### Scenario: Bytes that are not UTF-8
- **WHEN** `GET` asks an optional `string`, a rest, a directory or a page parameter with `%FF`, `%C0%AF`, `%ED%A0%80`, `%E2%82` or `a%C3`
- **THEN** each path names no page, and `caf%C3%A9` and `%EF%BF%BD` are values (`internal/routes/handlertest` `TestInvalidUTF8NamesNoPage`)

### Requirement: Directories with one URL and different chains
Two directories that give the same URL (a group beside a plain directory, two
directories whose names differ only where names are made one, as `my_admin` and
`my-admin`, or two parameter directories) with different error-page chains or
with different middleware SHALL be an error at generation, naming both. The
generated handler would otherwise answer an unknown path below the URL with the
middleware of the directory whose name sorts first. Different layout chains
SHALL be accepted, since each page has its own layouts.

#### Scenario: Group beside a directory
- **WHEN** group `marketing` and directory `site` both give pages under `/pricing`, with different error pages
- **THEN** generation fails and names both directories

#### Scenario: Different layouts only
- **WHEN** the same two directories have different layouts and the same error pages
- **THEN** generation succeeds and each page is rendered inside its own layouts

#### Scenario: Other middleware
- **WHEN** `my_admin` holds a middleware and a page and `my-admin` holds a page and no middleware, both at the URL `/my-admin`
- **THEN** generation fails with `directory my_admin has the URL /my-admin, as directory my-admin has, but other middleware serves it` (`internal/routes` `TestSharedURLOtherMiddleware`)

#### Scenario: One middleware above both
- **WHEN** the middleware is in the root and the two directories hold none
- **THEN** generation succeeds (`internal/routes` `TestSharedURLOtherMiddleware`)

### Requirement: Other methods on a page URL
A page URL requested with a method other than `GET` or `HEAD` SHALL answer
405, even when a parameter would not parse, but for a `POST` whose `_form`
names a registered form, which "Generated handler" serves. The 405 SHALL keep
its `Allow` and carry `Cache-Control: no-store`, whatever the route's chain
set.

#### Scenario: POST with a bad parameter
- **WHEN** `POST /posts/abc` is requested for a page with an `int` parameter
- **THEN** the response is 405

#### Scenario: The 405 of a page is not stored
- **WHEN** `PUT /` and `DELETE /` are requested
- **THEN** each answer is 405 with an `Allow` and `Cache-Control: no-store` (`internal/routes/handlertest` `TestMethodNotAllowedIsNotStored`)

#### Scenario: A page's 405 behind a public chain
- **WHEN** a chain sets `Cache-Control: public, max-age=60` and `CDN-Cache-Control`, with and without a cookie, before a `POST` to a page
- **THEN** the 405 is `no-store` without the CDN field (`ui` `TestRouteAnswerCache`)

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
A link function SHALL return the component package's `SafeURL` holding a path
that starts with `/`, every segment escaped as a URL path segment. It SHALL
panic, naming the function and the parameter, for a value the page's handler
refuses: a `string`, optional or rest value that is empty, `.` or `..`, holds
`/`, `\` or a NUL byte, or is not valid UTF-8, or in the browser holds a lone
surrogate; a named type whose `MarshalText` fails or gives an empty
text, `.`, `..` or `/`, or a text its `UnmarshalText` refuses. A named type's
text SHALL NOT be refused for its bytes: the link escapes them and the page
hands them to `UnmarshalText` unchanged. Its doc comment SHALL say so. A link
SHALL check and escape its values in time linear in their length, in Go and in
the browser. The
message of a panic for a `string` or rest value SHALL show the value escaped
as a path segment and say so, `UsersUserLikes: parameter user is "a%2Fb"
(escaped), which names no page: a value may not be empty, . or .., hold /, \
or a NUL byte, or be text that is not valid UTF-8`, and that of a path a more specific route or the framework's
files serve SHALL show the escaped path, so that the browser, which runs the
links of `string`, `int` and rest parameters, writes the same message.

#### Scenario: Escaped value
- **WHEN** `UsersUserLikes("a b?#%é")` is called
- **THEN** it returns `/users/a%20b%3F%23%25%C3%A9/likes`

#### Scenario: Refused value
- **WHEN** `UsersUserLikes("a/b")` is called
- **THEN** it panics with a message naming `UsersUserLikes` and `user`

#### Scenario: The value escaped in the message
- **WHEN** `UsersUserLikes` is called with `""`, `.`, `..`, `a/b`, `a\b` and `a` with a NUL byte inside, and `Files("a", "")` and `ApiItemsItem("a", "x/y")` with a rest value the page refuses
- **THEN** the messages read `UsersUserLikes: parameter user is "a%2Fb" (escaped), which names no page`, `... "a%5Cb" (escaped) ...`, `... "a%00b" (escaped) ...`, `Files: parameter path is "" (escaped) ...` and `ApiItemsItem: parameter rest is "x%2Fy" (escaped) ...` (`internal/routes/handlertest` `TestLinkPanics`, `TestLinkOKs`)

#### Scenario: Text the type does not read back
- **WHEN** `TagsTag(tags.Name(s))` is called with a 21-byte `s`, which `Name`'s `UnmarshalText` refuses
- **THEN** it panics with a message naming `TagsTag` and `name`

#### Scenario: Slash alone
- **WHEN** `TagsTag(tags.Name("/"))` is called
- **THEN** it panics with a message naming `TagsTag` and `name`

#### Scenario: A value that is not UTF-8
- **WHEN** a link of a `string`, an optional `string` or a rest parameter is given `"a\xffb"`, and then `"é\uFFFD"`
- **THEN** the first panics with a message that shows `"a%FFb" (escaped)` and its `OK` companion reports `false`, and the second is linked as `%C3%A9%EF%BF%BD` (`internal/routes/handlertest` `TestLinkOfInvalidUTF8`)

#### Scenario: A lone surrogate in the browser
- **WHEN** the translated links of a `string`, an optional `string` and a rest parameter are given a string with a lone surrogate
- **THEN** each throws the panic of the Go link for bytes that are not UTF-8, the value escaped as `%EF%BF%BD` (`internal/transpile` `TestLinksRunNotUTF8`)

#### Scenario: A long value
- **WHEN** a link of a `string` parameter is given 1 MiB of text, text full of U+FFFD and text whose last byte is not valid UTF-8, in Go, and in the browser the same with a lone surrogate at the end and one beside U+FFFD
- **THEN** each is checked within the test's time bound, the valid ones are linked alike on both sides and the others are refused (`internal/routes/handlertest` `TestLinkOfLongText`; `internal/transpile` `TestLinksRunLong`)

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
or a path whose first segment is `_templstack`, which the framework's browser
files serve. Its doc comment SHALL say so.

#### Scenario: More specific sibling
- **WHEN** page `Post(slug Slug)` is at `/{slug}` and page `Docs` at `/docs`, and `Post(Slug("docs"))` is called
- **THEN** it panics with a message naming `Post` and `slug`

#### Scenario: Browser files
- **WHEN** `Post(Slug("_templstack"))` or the root rest link `Home("_templstack")` is called
- **THEN** it panics with a message naming the function and its parameter

#### Scenario: Encoded slash after the prefix name
- **WHEN** `Post(Slug("_templstack/x"))` is called
- **THEN** it returns `/_templstack%2Fx`, which the page serves with the value `_templstack/x`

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
The command SHALL write `links_templstack.go` with the tree's handler, both or
neither, check the packages that import the links package against the new
file, and leave the previous file unchanged when the tree has an error. It
SHALL remove a `links_templstack.go` that starts with the generator's header,
or is empty, from a directory of the run that is no longer the tree's links
package, and SHALL keep a file of that name that is not empty and has no
header.

#### Scenario: Fresh clone
- **WHEN** a page imports the links package and calls a link, and no generated file exists yet
- **THEN** one run of `templstack generate` succeeds and writes `links_templstack.go`

#### Scenario: Directive removed
- **WHEN** the directive is removed from `links/links.go` and generation runs
- **THEN** `links/links_templstack.go` is removed

#### Scenario: Hand-written file of that name
- **WHEN** a directory without the directive holds a `links_templstack.go` without the header
- **THEN** generation keeps it

#### Scenario: An empty file of that name
- **WHEN** an empty `links_templstack.go` stands in a directory of the run that is not the links package
- **THEN** generation removes it (`cmd/templstack` `TestEmptyFilesStopNoRun`)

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

### Requirement: Error page for a chosen status
A page, layout or Go page function that fails with `ui.Fail(status)` SHALL get
the nearest error page from the page's directory, rendered with that status,
selected and falling back as for a failed page. The response SHALL carry the
page header. Generated route code SHALL be the same as without `ui.Fail`.

#### Scenario: Forbidden below posts
- **WHEN** `posts` and the root each have an error page and the page `/posts/7` renders `@ui.Fail(403)`
- **THEN** the response has status 403 and the error page of `posts` rendered with `status` equal to `403`, inside the `posts` layout and the root layout

#### Scenario: Guard in a layout
- **WHEN** the `admin` layout renders `@ui.Fail(401)` for a visitor who is not signed in, `admin` has an error page and the root has one
- **THEN** the error page of `admin` fails inside the same layout, and the root's error page is sent with status 401

### Requirement: Middleware directive
A function marked `//templstack:middleware` with the form
`func Name(next http.Handler) http.Handler`, in a package of the route tree,
SHALL be the middleware of that directory. A directory SHALL hold at most
one; a second SHALL be an error at generation that names the first.

#### Scenario: Middleware of a directory
- **WHEN** `admin/auth.go` holds `//templstack:middleware` above `func RequireAdmin(next http.Handler) http.Handler`
- **THEN** generation succeeds and `RequireAdmin` is the middleware of `admin`

#### Scenario: Second middleware in a directory
- **WHEN** `admin/a.go` and `admin/b.go` each hold a function marked `//templstack:middleware`
- **THEN** generation fails at the second, naming the first

### Requirement: Middleware of the wrong form
The middleware directive SHALL take no word or the word `publiccode`. Any
other word, a function of another form, a method, a function with type
parameters, and an unexported function below the root SHALL be errors at
generation, at the function, saying the expected form.

#### Scenario: Wrong form
- **WHEN** `//templstack:middleware` marks `func RequireAdmin(w http.ResponseWriter, r *http.Request)`
- **THEN** generation fails at the function, saying it must be `func(next http.Handler) http.Handler`

#### Scenario: Directive with arguments
- **WHEN** a function has `//templstack:middleware admin` above it
- **THEN** generation fails at the directive

### Requirement: Order of middleware
The middleware of a request SHALL be that of the root down to the directory
that serves it, the outermost directory's first, each calling the next. A
directory without its own SHALL use the chain of the directory above it.

#### Scenario: Nested directories
- **WHEN** the root has middleware `Log`, `admin` has `RequireAdmin`, and `GET /admin/users` is requested
- **THEN** `Log` runs, then `RequireAdmin`, then the page renders

#### Scenario: Refused before the page
- **WHEN** `RequireAdmin` answers 303 to `/signin` without calling `next`
- **THEN** the page function, its layouts and its components do not run

### Requirement: What middleware covers
A directory's chain SHALL cover the directory and every directory below it:
the pages with their layouts and error pages, the endpoints, and a path that
names no page whose deepest matching directory, not a group, is one of them.
A path parameter SHALL be converted after the chain, so the chain runs before
a 404 for a value that does not parse.

#### Scenario: Unknown path below a guarded directory
- **WHEN** `admin` has middleware and `GET /admin/nothing` names no page
- **THEN** the middleware of `admin` runs before the error page renders

#### Scenario: Page that fails
- **WHEN** a page below `admin` panics after the middleware passed
- **THEN** the error page renders inside the same request, behind the same middleware, once

#### Scenario: Value that does not parse
- **WHEN** `admin/posts/{id}` takes an `int` and `GET /admin/posts/x` is requested by a signed-out visitor
- **THEN** the middleware answers, and the 404 is not reached

### Requirement: What middleware does not cover
The clean-path redirect, the browser files under `/_templstack/` and the 405
that the mux answers for another method on a page URL SHALL NOT be behind
middleware, except the code module of a directory with middleware, which is
served behind that directory's whole chain (guarded-code).
`//templstack:page root` and `bare`, and the same words on a layout, SHALL
leave layouts out, never middleware.

#### Scenario: Browser files
- **WHEN** `GET /_templstack/runtime.js` is requested and the root has middleware
- **THEN** the file is served without running it

#### Scenario: Bare page
- **WHEN** a page below `admin` is marked `//templstack:page bare`
- **THEN** it renders without layouts and behind the middleware of `admin`

#### Scenario: Code module of a guarded directory
- **WHEN** `admin` has middleware and its code module is requested
- **THEN** the middleware of the root and of `admin` runs before the file is served

### Requirement: Middleware of endpoints
An endpoint below a directory with middleware SHALL be served behind it. For
an endpoint with cross-origin protection, the protection SHALL run before
the middleware, so a refused request reaches neither the middleware nor the
function; only an open endpoint takes another site's request to its chain. Every
address of a route tree, an endpoint's with or without middleware, open or
not, SHALL reserve the query words `_form` and `_upload` and the header
`X-Templstack-Data`: a request that carries one SHALL be checked as a form
post, upload hook or page data request before any middleware.

#### Scenario: Endpoint behind middleware
- **WHEN** `admin/export.go` holds `//templstack:handler POST` and a signed-out visitor posts to `/admin/export`
- **THEN** the middleware of `admin` answers and `Export` is not called

#### Scenario: Cross-site request
- **WHEN** a browser posts to `/admin/export` from another site
- **THEN** the answer is 403 before the middleware, signed in or not, and `Export` is not called (`internal/routes/handlertest` `TestMiddlewareHandler`, `ui/uitest` `TestGuardedPageForAVisitor`)

#### Scenario: The reserved words at an endpoint
- **WHEN** a cross-site `POST` with `?_form=` reaches an open endpoint and a protected one, each with and without middleware, a page and a path that names no page
- **THEN** each answers the form post's 403 before any middleware and no function runs; without `_form` another site's request reaches the open endpoints; a well-formed one reaches an endpoint whose answer carries no `Cache-Control` the endpoint did not set (`ui/uitest` `TestTreeReservesTheFrameworkWords`)

#### Scenario: A wrong method at an endpoint without middleware
- **WHEN** `GET`, `HEAD`, `PUT` or `get` reaches a `POST` endpoint behind no middleware, open or not
- **THEN** the answer is 405 with `Allow: POST` and its function does not run (`ui/uitest` `TestWrongMethodAtAnEndpointWithoutAChain`)

### Requirement: Middleware of groups
The middleware of a group SHALL cover the pages, endpoints, procedures and
shards of the group and the directories below it. A path that names no page
SHALL never select a group's own level, so it SHALL get the chain of the
directory above the group.

#### Scenario: Group guarding pages without a segment
- **WHEN** group `staff` has middleware and holds `dashboard.templ` with a page
- **THEN** `GET /dashboard` runs the middleware of `staff`

#### Scenario: Unknown path beside a group
- **WHEN** `GET /nothing` names no page and the root has no middleware
- **THEN** no middleware of `staff` runs

### Requirement: Packages below middleware are part of the handler
The generated handler SHALL register a chain, by its import path, for every
package of the tree with Go files at or below a directory with middleware,
also one that holds no marked function. It SHALL import each such package
that the root package can import, so the procedures and shards its code
creates exist before the first request. A package the root cannot import
(scenarios below) is registered without an import.

#### Scenario: Package without a marked function
- **WHEN** `admin/jobs/jobs.go` declares procedures and no marked function, and `admin` has middleware
- **THEN** the generated handler imports `admin/jobs` and registers its chain, which is that of `admin`

#### Scenario: Package that imports the root
- **WHEN** `admin/jobs/jobs.go` holds no marked function and imports the root package
- **THEN** the generated handler registers the chain of `admin/jobs` without importing it, and generation succeeds

#### Scenario: Packages the root cannot import
- **WHEN** `admin` has middleware and holds `admin/internal/store`, a command `admin/tool` (package `main`) and `admin/tagged`, whose only file starts with `//go:build ignore`
- **THEN** the generated handler registers a chain for each and imports none of them, and the root package builds

#### Scenario: File names that constrain the build
- **WHEN** every file of a package below middleware has a build constraint, as a `//go:build` line or a system or architecture in its name
- **THEN** the package is registered without an import when the generating machine's build includes one of its files, and its code is behind its chain once whatever imports it creates procedures and shards

### Requirement: Packages the generator does not see
At run time, a package without a chain of its own SHALL be served behind the
chain of the nearest registered package above it by import path segments, so
a package the generator did not see is behind its directory's guard.

#### Scenario: Package the generator does not see
- **WHEN** `admin` has middleware, the only file of `admin/audit` is `audit_linux.go` or carries `//go:build enterprise`, generation runs on another system or without the tag, and the production build compiles `admin/audit`, whose code creates procedure `audit.purge`
- **THEN** no chain is registered for `admin/audit`, and a call of `audit.purge` runs the middleware of `admin`, the nearest registered package above it; the same holds for a package in a directory the walk skips and for a nested module

#### Scenario: Package beside a guarded one
- **WHEN** `administrators`, beside `admin` and without a chain, creates a procedure
- **THEN** the call runs no middleware of `admin`: packages are compared by path segments, not string prefixes

### Requirement: Attribution is proven at start
The generated handler of every tree SHALL call, at start, from its root
package, a check that panics unless the framework's own functions and the
root package's carry their import paths (the root's `main` for a package
`main`). A chain registered as `main` SHALL also be the chain of the root's
import path.

#### Scenario: Build that rewrites function names
- **WHEN** a build rewrites the function names of the framework or of the root package, whether or not the tree has middleware
- **THEN** the program panics at start with a message saying function names are rewritten

#### Scenario: Root package main in a test binary
- **WHEN** a test of a root package `main` with middleware calls a procedure of that package or of a package below it
- **THEN** the root's middleware runs, though the test binary names the package by its import path

### Requirement: Middleware does not change trees without it
The generated handler of a tree in which no function is marked
`//templstack:middleware` and no directory attaches a package SHALL register
no chain and SHALL put no page or endpoint behind one.

#### Scenario: Golden tree without middleware
- **WHEN** an existing golden tree without middleware is generated again
- **THEN** its output calls no `Chain` and no `Behind`

### Requirement: Values from middleware reach the page
A value that middleware puts in the context of the request it hands on SHALL
be in the context of the page function's request, of every layout, error page
and component the page renders, and of `ui.Request(ctx)`.

#### Scenario: Signed-in user in a layout
- **WHEN** the middleware of `admin` hands on `r.WithContext(context.WithValue(r.Context(), userKey, u))` and the layout of `admin` reads `ctx.Value(userKey)`
- **THEN** the layout receives `u`

#### Scenario: Error page sees the value
- **WHEN** a page below `admin` fails and its error page reads the same key
- **THEN** the error page receives `u`

### Requirement: Redirects from middleware to a page fetched in place
A redirect (a 3xx status with `Location`) that middleware answers to a page
request carrying `X-Templstack-Navigate: 1` SHALL become the redirect answer for
navigation in place: 204 with `X-Templstack-Redirect` holding the location,
`X-Templstack-Page` and `Vary: X-Templstack-Navigate`. The destination rule SHALL
apply; a refused destination SHALL give a 500 without detail, logged. A
document load SHALL receive the middleware's answer unchanged.

#### Scenario: Link to a guarded page
- **WHEN** a signed-out visitor follows a link in place to `/admin` and the middleware answers `http.Redirect(w, r, "/signin", http.StatusSeeOther)`
- **THEN** the fetch receives 204 with `X-Templstack-Redirect: /signin` and the sign-in page is shown in place

#### Scenario: Document load
- **WHEN** a signed-out visitor loads `/admin` as a document
- **THEN** the response is the middleware's 303 to `/signin`

#### Scenario: Refused destination
- **WHEN** the middleware redirects a page fetch to `//evil.example`
- **THEN** the response is a 500 without the destination in its body and the log names it

### Requirement: Declaring path rules
`ui.Rules(h, rules...)` SHALL return a handler that applies the rules around
`h`. A rule SHALL have a `Path`, a path pattern of `http.ServeMux` without
method or host, and either a `Redirect` destination with a `Status` of 301,
302, 303, 307 or 308, or a `Header`. Any other rule SHALL make `Rules` panic,
naming the rule, and so SHALL a `Path` under the framework prefix and two
redirect patterns the mux finds conflicting.

#### Scenario: Redirect and header rules
- **WHEN** a program serves `ui.Rules(Handler(), ui.Rule{Path: "/blog/{rest...}", Redirect: "/posts/{rest...}", Status: 308}, ui.Rule{Path: "/docs/", Header: http.Header{"X-Robots-Tag": {"noindex"}}})`
- **THEN** `GET /blog/a/b` answers 308 to `/posts/a/b` and `GET /docs/intro` carries `X-Robots-Tag: noindex`

#### Scenario: Status missing
- **WHEN** a program calls `ui.Rules(h, ui.Rule{Path: "/old", Redirect: "/new"})`
- **THEN** the call panics and the message names the rule `/old` and the statuses it accepts

#### Scenario: Both kinds in one rule
- **WHEN** a rule has a `Redirect` and a `Header`
- **THEN** `Rules` panics naming the rule

#### Scenario: Framework prefix
- **WHEN** a rule's `Path` is `/_templstack/old`
- **THEN** `Rules` panics naming the rule

#### Scenario: Conflicting redirects
- **WHEN** two redirect rules have the paths `/a/{x}` and `/{y}/b`
- **THEN** `Rules` panics naming both

### Requirement: Order of path rules
A path not in its canonical spelling SHALL get the handler's 307 from the
rules themselves. The rules SHALL pass the request target `*` and a path
under the framework prefix to `h` untouched. Otherwise every matching header rule
SHALL set its headers in the order given, then the most specific matching
redirect rule SHALL answer, and without one `h` SHALL serve the request. A
redirect rule SHALL win over a page of `h` with the same path.

#### Scenario: Unclean path
- **WHEN** `POST //blog/a` is requested and a redirect rule matches `/blog/{rest...}`
- **THEN** the answer is the framework's 307 to `/blog/a`, not the rule's redirect

#### Scenario: Framework paths
- **WHEN** a header rule has the path `/` and `/_templstack/runtime.js` or `/%5Ftemplstack/runtime.js` is requested
- **THEN** the answer is the framework's (its file, or its 307 to the canonical spelling) without the rule's header

#### Scenario: Most specific redirect
- **WHEN** redirect rules have the paths `/blog/` and `/blog/feed` and `/blog/feed` is requested
- **THEN** the rule of `/blog/feed` answers

#### Scenario: Rule over a page
- **WHEN** `/about` is a page and a redirect rule has the path `/about`
- **THEN** `GET /about` answers with the rule's redirect

#### Scenario: Rule before a guard
- **WHEN** the directory `admin` has middleware that redirects a visitor without a session to `/signin` and sets a cookie, a redirect rule maps `/admin/old` to `/admin`, and a header rule sets `X-Robots-Tag` for `/admin`
- **THEN** `GET /admin/old` answers the rule's 308 without the middleware running and without a cookie, and `GET /admin` answers the middleware's 303 carrying `X-Robots-Tag`

#### Scenario: Later header rule wins
- **WHEN** two header rules match `/admin/users`, the first setting `X-Frame-Options: SAMEORIGIN` and the second `X-Frame-Options: DENY`
- **THEN** the answer carries `X-Frame-Options: DENY` only

#### Scenario: Another spelling
- **WHEN** a redirect rule has the path `/about` and `GET /%61bout` is requested
- **THEN** the answer is the framework's 307 to `/about`, not the rule's redirect

#### Scenario: Another spelling of a route beside the tree
- **WHEN** a mux holds `GET /healthz` beside the tree, wrapped in `ui.Rules` with a header rule on `/`, and `GET /%68ealthz` is requested
- **THEN** the answer is a 307 to `/healthz`, and `GET /healthz` carries the rule's header

### Requirement: Matching path rules
A rule SHALL match the paths its pattern matches in `http.ServeMux`. A path
that only the mux's trailing-slash redirect would reach SHALL NOT match. A
path holding an encoded slash, backslash or NUL (`%2F`, `%5C`, `%00`), or a
segment that decodes to `.` or `..`, SHALL match no redirect rule; header
rules SHALL match it on its segments.

#### Scenario: Subtree root without its slash
- **WHEN** a redirect rule has the path `/docs/` and `GET /docs` is requested
- **THEN** `h` serves the request and no redirect to `/docs/` is answered

#### Scenario: Encoded slash
- **WHEN** a redirect rule maps `/old/{rest...}` to `/{rest...}` and `GET /old/%2Fevil.example` is requested
- **THEN** no rule answers and `h` serves the request

#### Scenario: Header rule on an encoded slash
- **WHEN** a header rule has the path `/admin/`, a redirect rule maps `/docs/` to `/manual/`, and `GET /admin/a%2Fb` and `GET /docs/a%2Fb` are requested
- **THEN** `h` serves both, the first with the header rule's headers, the second without a redirect

#### Scenario: Encoded slash alone beside a file server
- **WHEN** a file server at `/static/` sits beside the tree in a mux wrapped in `ui.Rules` with a header rule on `/`, and `GET /static/%2F/x.html` is requested
- **THEN** the file server answers with the header rule's headers

#### Scenario: Request without a path
- **WHEN** `CONNECT example.com:443` reaches `ui.Rules`
- **THEN** `h` serves it untouched, without a redirect or a rule's header

### Requirement: Redirect destinations of path rules
A redirect rule SHALL build its destination by replacing each `{name}` with
the wildcard's value escaped as one path segment, and `{name...}` with its
value's segments, each escaped, joined with `/`. The request's query SHALL be
kept when the destination has none; a destination with its own query SHALL
keep only its own. A destination so built that is longer than 4096 bytes
SHALL be answered with 414 URI Too Long, without a redirect and without an
error in the log.

#### Scenario: Escaped values
- **WHEN** a rule maps `/blog/{rest...}` to `/posts/{rest...}` and `GET /blog/a%20b/c%3Fd` is requested
- **THEN** the destination is `/posts/a%20b/c%3Fd`, with no query

#### Scenario: Query kept
- **WHEN** a rule maps `/old` to `/new` and `GET /old?page=2` is requested
- **THEN** the destination is `/new?page=2`

#### Scenario: Destination with its own query
- **WHEN** a rule maps `/old` to `/new?from=old` and `GET /old?page=2` is requested
- **THEN** the destination is `/new?from=old`

#### Scenario: Destination too long
- **WHEN** a rule maps `/old` to `/new` and `GET /old?q=` is requested with a query of 4092 bytes
- **THEN** the answer is 414 with no `Location` and nothing is logged as an error

### Requirement: Destinations are checked when the rules are made
Wildcards SHALL stand only in the path part of a destination, a rest
wildcard only at its end, and each SHALL name a wildcard of the rule's
pattern. Every destination, built with sample values, SHALL pass the
redirect destination rule, an absolute one only for an origin
`ui.AllowRedirect` admitted before `Rules` is called. Otherwise `Rules` SHALL
panic, naming the rule.

#### Scenario: Unknown wildcard
- **WHEN** a rule maps `/blog/{rest...}` to `/posts/{slug}`
- **THEN** `Rules` panics naming the rule and `slug`

#### Scenario: Destination that leaves the site
- **WHEN** a rule's destination is `//evil.example/{x}` or `javascript:{x}`
- **THEN** `Rules` panics naming the rule

#### Scenario: Origin not admitted
- **WHEN** a rule's destination is `https://pay.example/{x}` and `ui.AllowRedirect("https://pay.example")` was not called before `Rules`
- **THEN** `Rules` panics and the message names `ui.AllowRedirect`

### Requirement: Redirect loops among path rules
`Rules` SHALL follow each rule's sample destination, when it is a path,
through the redirect rules in its canonical spelling, at most one hop per rule
and one more, and SHALL panic, naming the rules of the loop, when a rule is
met twice or a rule matches its own destination. A destination path of the
site not in its canonical spelling, or with a malformed escape, SHALL make
`Rules` panic, naming the rule and the spelling to write.

#### Scenario: Redirect loop
- **WHEN** rules map `/a` to `/b` and `/b` to `/a`, or `/{rest...}` to `/new/{rest...}`, or `/old` to `/old?x=1`
- **THEN** `Rules` panics with `redirect loop:` and the rules met, such as `rule 1 (Path "/a") -> rule 2 (Path "/b") -> rule 1`

#### Scenario: Destination in another spelling
- **WHEN** a rule maps `/a` to `/%61`, or `/a/` to `/a//`
- **THEN** `Rules` panics naming the rule and the canonical spelling to write, `/a` or `/a/`

### Requirement: Answers of redirect rules
A redirect rule SHALL answer as a page that redirects: a document load with
the rule's status and `Location`; a `GET` or `HEAD` with
`X-Templstack-Navigate: 1` with 204, the destination in
`X-Templstack-Redirect` and the program's build in `X-Templstack-Page`; any
other method with the status and `Location`; each with `Vary:
X-Templstack-Navigate` and a private cache. `ui.Rules` SHALL NOT add to the
page list: the runtime follows a rule in place only for a path a page
pattern covers.

#### Scenario: Document load
- **WHEN** a browser loads `/blog/a` and a 308 rule maps it to `/posts/a`
- **THEN** the answer is 308 with `Location: /posts/a`

#### Scenario: Link followed in place
- **WHEN** the runtime fetches `/blog/a` with `X-Templstack-Navigate: 1`
- **THEN** the answer is 204 with `X-Templstack-Redirect: /posts/a` and `X-Templstack-Page` naming the build, and the runtime shows `/posts/a` in place

#### Scenario: Rule over a page pattern in the browser
- **WHEN** a 307 rule maps `/posts/latest` to `/posts/3`, `/posts/{id}` is a page, and a visitor clicks a link to `/posts/latest`
- **THEN** the runtime shows `/posts/3` in place, without a document load

#### Scenario: Link to a path no page covers
- **WHEN** a 308 rule maps `/blog/{rest...}` to `/posts/{rest...}`, no page pattern covers `/blog/1`, and a visitor clicks a link to `/blog/1`
- **THEN** the browser loads `/blog/1` as a document and follows the 308 to `/posts/1`

#### Scenario: Form post to an old path
- **WHEN** `POST /blog/a` is requested with `X-Templstack-Navigate: 1`
- **THEN** the answer is 308 with `Location: /posts/a` and without `X-Templstack-Page`

### Requirement: Headers by path
A header rule SHALL set its headers on the response before `h` serves the
request, and on a redirect rule's answer for the same path; `h` MAY replace
them. A rule's `Content-Security-Policy` and `X-Frame-Options` SHALL count
in the page's head digest as headers set around the page do.

#### Scenario: Policy in the head digest
- **WHEN** a header rule sets `Content-Security-Policy` for `/admin/` only, and a visitor on `/` follows a link to `/admin/users`
- **THEN** the head digests of the two pages differ and `/admin/users` loads as a document

#### Scenario: Header on a redirect
- **WHEN** a header rule sets `Strict-Transport-Security` for `/` and a redirect rule answers `/blog/a`
- **THEN** the redirect answer carries `Strict-Transport-Security`

### Requirement: Cache headers a rule may not set
`Rules` SHALL panic, naming the rule and the header, for `Cache-Control`,
`Surrogate-Control`, `Edge-Control` and any name ending in `-Cache-Control`
(the targeted cache fields of RFC 9213, such as `CDN-Cache-Control`).

#### Scenario: Shared cache refused
- **WHEN** a header rule sets `Cache-Control: public, max-age=600`
- **THEN** `Rules` panics naming the rule and `Cache-Control`

#### Scenario: CDN cache refused
- **WHEN** a header rule sets `CDN-Cache-Control: public, max-age=600`, `Cloudflare-CDN-Cache-Control`, `Surrogate-Control` or `Edge-Control`
- **THEN** `Rules` panics naming the rule and the header

### Requirement: Headers a rule may not set
`Rules` SHALL panic, naming the rule and the header, for `Content-Type`,
`Content-Length`, `Content-Encoding`, `Content-Range`, `Content-Location`,
`Location`, `Vary`, `ETag`, `Last-Modified`, `Accept-Ranges`, `Allow`,
`Set-Cookie`, any name starting with `X-Templstack-`, a hop-by-hop header, an
empty name, and a value holding CR, LF or NUL.

#### Scenario: Content-Location refused
- **WHEN** a header rule sets `Content-Location: /docs/`
- **THEN** `Rules` panics naming the rule and `Content-Location`

#### Scenario: Framework header refused
- **WHEN** a header rule sets `X-Templstack-Page`
- **THEN** `Rules` panics naming the rule and the header

#### Scenario: Line break in a value
- **WHEN** a header rule's value holds `\r\n`
- **THEN** `Rules` panics naming the rule and the header

### Requirement: Middleware and rule failures reach the error hook
The error hook SHALL be told of a middleware that hands a request on twice
or with a context not derived from its own (kind `middleware`, status 500),
and of a refused redirect destination that a middleware or a path rule
answered with (the kind of the request by its path, status 500). It SHALL
NOT be told of a panic in a middleware, which net/http recovers and logs.

#### Scenario: Handed on twice
- **WHEN** a middleware of a page's directory calls the next handler twice
- **THEN** the hook is told of the second time with kind `middleware` and status 500

#### Scenario: Refused middleware redirect
- **WHEN** a middleware answers a procedure call with a redirect to `//evil.example`
- **THEN** the answer is 500 and the hook is told with kind `procedure`, the procedure's name and an error that names the destination

#### Scenario: Panicking middleware
- **WHEN** a middleware panics
- **THEN** the hook is not told

### Requirement: Attach directive
`//templstack:attach` with one or more import paths, in a comment above the
package clause of a route package, SHALL attach each named package, and every
package below it, to that directory: what their code creates SHALL be served
behind the directory's middleware, if any, and belong to its tree. The
generated handler SHALL import each attached package, so its declarations
exist before the first request.

#### Scenario: Feature package behind admin
- **WHEN** `web/admin/attach.go` holds `//templstack:attach example.com/app/features/ban` above `package admin`, `admin` has middleware `RequireAdmin`, and `features/ban` declares procedure `ban.user`
- **THEN** a signed-out call of `ban.user` gets the answer of `RequireAdmin`, and `ban.user` belongs to the tree of `web`

#### Scenario: Package below an attached one
- **WHEN** `features/ban/audit`, below the attached `features/ban`, declares a shard
- **THEN** the shard is served behind the middleware of `admin`

#### Scenario: Directory without middleware
- **WHEN** the root of `lan`, which has no middleware, attaches `features/share`
- **THEN** the declarations of `features/share` are served without middleware by `lan.Handler()`

### Requirement: Attach directive errors
An attach directive SHALL be an error at generation, at the directive, naming
the path, when it has no path, is not above the package clause, stands in a
file with a build constraint, or names a path that is no package of the
module, a package `main`, one the root package cannot import, one at or above
the root or inside the tree, one given twice in the tree, or one below
another the tree attaches.

#### Scenario: Typo in a path
- **WHEN** a directory holds `//templstack:attach example.com/app/featres/ban` and no such package exists
- **THEN** generation fails at the directive, naming `example.com/app/featres/ban`

#### Scenario: Package inside the tree
- **WHEN** the root `web` attaches `example.com/app/web/admin`
- **THEN** generation fails at the directive: the package is already in the tree

#### Scenario: Package above the root
- **WHEN** `web/admin` attaches `example.com/app`, a package above the root `example.com/app/web`
- **THEN** generation fails at the directive: the attachment would cover the tree itself

#### Scenario: Package the root cannot import
- **WHEN** an attached package imports the root package
- **THEN** generation fails at the directive, naming the import chain

#### Scenario: Nested attachments in one tree
- **WHEN** `admin` attaches `features` and `staff` attaches `features/rota`
- **THEN** generation fails at the second directive, naming the first

#### Scenario: Directive above a declaration
- **WHEN** `//templstack:attach example.com/app/features/ban` stands above a function
- **THEN** generation fails at the directive: it must be above the package clause

#### Scenario: Directive in a constrained file
- **WHEN** `admin/attach_linux.go`, or a file starting with `//go:build enterprise` that the generating build includes, holds an attach directive
- **THEN** generation fails at the directive: attachments may not depend on the build

### Requirement: Address form directive
The directive `//templstack:slash`, with no words, above the package clause
of a file in a route tree's root package SHALL make the addresses of the
tree's pages end in `/`. Without it they SHALL NOT. In a package other than
the root, with words, below the package clause, or given twice in one tree
it SHALL be an error at generation, at the directive. Each tree SHALL have
its own form; trees of one program MAY differ.

#### Scenario: Slash tree
- **WHEN** `app.templ` carries `//templstack:slash` above its package clause and `about.templ` holds a page
- **THEN** `GET /about/` renders the page

#### Scenario: Outside the root
- **WHEN** `posts/index.templ` carries `//templstack:slash`
- **THEN** generation fails at the directive, saying it belongs in the root package

#### Scenario: With words
- **WHEN** the root carries `//templstack:slash always`
- **THEN** generation fails at the directive, saying it takes no arguments

#### Scenario: Twice
- **WHEN** two files of the root package carry `//templstack:slash`
- **THEN** generation fails at the second, naming where the first is

### Requirement: File-like routes
A route SHALL be file-like when the last segment of its address is a literal,
not a parameter, that holds a `.`, as `robots.txt.go` or `feed.xml.templ`
give; a route with a rest or optional parameter is not. A file-like route
SHALL keep the address without a trailing slash in both forms of tree.

#### Scenario: File-like endpoint in a slash tree
- **WHEN** a slash tree has the endpoint `robots.txt.go`
- **THEN** `GET /robots.txt` is served and `GET /robots.txt/` is a 404 with the error page

#### Scenario: File-like page in a default tree
- **WHEN** a tree without the directive has the page `feed.xml.templ` and `GET /feed.xml/` is requested
- **THEN** the response is a 308 redirect to `/feed.xml`

### Requirement: The other form of a page address
The handler SHALL answer the other form of a page's address, for every
method, with a 308 redirect to the tree's form, keeping the query: in a
default tree a path ending in `/` (not the root) whose form without the slash
is a page; in a slash tree a path without the final `/` that is a page that
is not file-like. The root `/` and unknown paths SHALL NOT be redirected.
The redirect SHALL come behind the page's own middleware.

#### Scenario: Slash tree, page without the slash
- **WHEN** a slash tree has the page `/about` and `GET /about?x=1` is requested
- **THEN** the response is a 308 redirect to `/about/?x=1`

#### Scenario: Every method
- **WHEN** `HEAD /about`, `POST /about?_form=signup` or `PUT /about` is sent to a slash tree
- **THEN** each answer is a 308 redirect to `/about/` with the query kept

#### Scenario: Unknown path
- **WHEN** `GET /nothing/` or `GET /nothing` is requested in either form of tree
- **THEN** the error page answers 404 without a redirect

#### Scenario: Root
- **WHEN** `GET /` is requested of a slash tree
- **THEN** the root page renders without a redirect

#### Scenario: Under a guard
- **WHEN** the guard of `admin` answers a visitor with `ui.ErrorPage(w, r, 404)` and that visitor asks `/admin` of a slash tree whose page is `/admin/`
- **THEN** the answer is the one of `/admin/nothing`, not the 308; a visitor the guard admits gets the 308 (`ui/uitest` `TestErrorPageSlashRedirectBehindTheGuard`)

#### Scenario: The other form behind the chain of every page
- **WHEN** a slash tree has the guarded page `/members/`, its sign-in page `/members/login/` (which the guard exempts by the address as sent, the slash form only), and the unguarded pages `/pub/`, `/items/7/` and `/files/a/b/`, and an anonymous visitor, a member and a visitor of another role each send `GET /members?q=1&r=%2F`, `/members/login?q=1&r=%2F` and the same query to the other three pages without their slash
- **THEN** the two visitors the guard refuses get, for the first two addresses, exactly the answer (status, headers but `Date`, body) of `/members/nothing` with the same query, not the 308 that would tell the page exists; the member gets a 308 to the page's form with the query as sent (`/members/?q=1&r=%2F`, `/members/login/?q=1&r=%2F`), and every visitor gets that 308 for the unguarded pages (`ui/uitest` `TestSlashOtherFormComesBehindTheChain`)

#### Scenario: The other form behind a guard that answers with the error page
- **WHEN** a slash tree whose guard of `admin` answers `ui.ErrorPage(w, r, 404)` for a visitor it refuses is asked `/admin?q=1&r=%2F` by that visitor and by one it admits, as a document load and as the runtime's navigation in place
- **THEN** the refused visitor gets the 404 answer of `/admin/nothing` with the same query, alike in both loads; the admitted visitor gets the 308 to `/admin/?q=1&r=%2F` as a document load, and as a navigation in place `204` with the redirect answer naming `/admin/?q=1&r=%2F` (`ui/uitest` `TestSlashOtherFormComesBehindTheErrorPageGuard`)

#### Scenario: A group's page
- **WHEN** `GET /dashboard/` is sent to a default tree whose page `/dashboard` is in group `staff`, beside a parameter directory `/{team}` with middleware
- **THEN** the middleware of `staff` runs, not that of `{team}` (`internal/routes/handlertest` `TestMiddlewareHandler`)

### Requirement: The spelling's redirect before the form's
The handler SHALL redirect another spelling of any path to its canonical
spelling with 307 before any middleware, whatever the path names, and apply
the form step to the canonical spelling only: a path in another spelling and
the other form takes a 307, then a 308. A path holding an encoded slash or an
encoded dot segment SHALL never be redirected by the form step. A `GET` or
`HEAD` of the runtime's navigation in place SHALL get the framework's
redirect answer to the same address.

#### Scenario: Wrong spelling and wrong form
- **WHEN** `GET /%61bout` is sent to a slash tree with the page `/about`
- **THEN** the response is a 307 redirect to `/about`, whose answer is the 308 to `/about/` (`internal/routes/handlertest` `TestSlashForm`)

#### Scenario: Navigation in place
- **WHEN** the runtime fetches `/about` for navigation in place from a slash tree
- **THEN** the answer is 204 with `X-Templstack-Redirect: /about/`

#### Scenario: Encoded slash
- **WHEN** `GET /tags/a%2Fb` is sent to a slash tree whose page `/tags/{tag}` takes a typed value
- **THEN** the page renders without a redirect

### Requirement: Endpoints in a slash tree
In a slash tree an endpoint that is not file-like SHALL answer its address
with and without the final `/`, without a redirect, behind the same
middleware and cross-origin protection. In a default tree an endpoint SHALL
answer only its address as declared.

#### Scenario: Both forms
- **WHEN** a slash tree has the endpoint `//templstack:handler POST` at `/api/x`
- **THEN** `POST /api/x` and `POST /api/x/` both reach it, and a cross-site `POST` to either gets 403

#### Scenario: Default tree
- **WHEN** a tree without the directive has the endpoint `/api/x` and `GET /api/x/` is requested
- **THEN** the response is a 404

### Requirement: The address as sent
In a slash tree, middleware, the form action, pages and endpoints SHALL see
the request's address as sent, with the final `/`, and the path values of
the match. A form rendered on a page SHALL post to the page's slash address
and its answer SHALL redirect there without another redirect of the form
step. A rest value SHALL NOT hold the final `/`.

#### Scenario: Middleware and form action
- **WHEN** a slash tree serves `GET /posts/7/`
- **THEN** middleware sees `/posts/7/` in `r.URL.Path`, the page gets `7`, and its forms post to `/posts/7/?_form=...`

#### Scenario: Rest page
- **WHEN** a slash tree has the page `/files/{path...}` and `GET /files/a/b/` is requested
- **THEN** the page gets `["a", "b"]`; `GET /files/` renders it with no value and `GET /files/a/b` is a 308 redirect to `/files/a/b/`

### Requirement: Typed links in a slash tree
In a slash tree the typed link of a page or of a `GET` endpoint that is not
file-like SHALL end in `/`, after the checks of its values; the root link
SHALL stay `/`. A link's companion SHALL return the same URL. In a default
tree links SHALL end without a slash.

#### Scenario: Links
- **WHEN** a slash tree has the pages `/`, `/about`, `/posts/{id}` and `/files/{path...}` and the endpoint `robots.txt.go`
- **THEN** the links return `/`, `/about/`, `/posts/7/`, `/files/` and `/files/a/b/`, and `/robots.txt`

### Requirement: Serves and the address form
`Serves` SHALL be true for both forms of a page's address, the other form
being answered by a redirect, and for both forms of an endpoint that a slash
tree answers in both. It SHALL be false for an unknown path in either form
and for a file-like route's address with a final `/` in a slash tree.

#### Scenario: Serves
- **WHEN** a slash tree has the page `/about` and the endpoint `robots.txt.go`
- **THEN** `Serves` is true for `/about` and `/about/`, true for `/robots.txt`, false for `/robots.txt/` and `/nothing/`

### Requirement: Public-code middleware
A middleware marked `//templstack:middleware publiccode` SHALL run as one
without the word, and its directory SHALL be registered with
`gen.PublicCodeChain`. The word SHALL be refused below a middleware that
guards code.

#### Scenario: Public-code root
- **WHEN** the root holds `//templstack:middleware publiccode` above `func resolveVisitor(next http.Handler) http.Handler`
- **THEN** generation succeeds, and the root's chain is `gen.PublicCodeChain(nil, PKG, resolveVisitor)`

#### Scenario: Below a guard
- **WHEN** `guard` has middleware and `guard/inner` holds `//templstack:middleware publiccode`
- **THEN** generation fails at the function of `guard/inner`, naming the middleware of `guard`

#### Scenario: Below a public-code middleware
- **WHEN** the root's and `news`'s middleware are both marked `publiccode`
- **THEN** generation succeeds

### Requirement: Server-only pages
`//templstack:server` in a page's doc comment, beside `//templstack:page`,
SHALL keep that page server-only; above a package clause it SHALL cover
the pages of that directory, not those below. It SHALL take free words after it
on the same line, its reason. The route tree's page SHALL carry whether the
page is kept on the server (`Server`), the reason as written (`Reason`) and the
place of its function's name (`File`, `Line`, `Col`). A `//templstack:server`
in the doc comment of any function declaration SHALL be accepted (in a
component's it keeps the component out of the browser's renders, which the
template generator reads); one that stands in neither a function's doc comment
nor above a package clause SHALL be refused.

#### Scenario: On a page
- **WHEN** a qualifying page carries `//templstack:server`
- **THEN** its verdict is `SSR: //templstack:server`

#### Scenario: Words after it
- **WHEN** `//templstack:server reads the session` is written in a page's doc comment, and `//templstack:server todo: goPage` above a package clause
- **THEN** the page carries the reason `reads the session`, the pages of the package `todo: goPage`, and a page marked with no words an empty reason (`internal/routes` `TestPagesServerMarks`)

#### Scenario: Misplaced
- **WHEN** it stands neither in the doc comment of a function nor above a package clause
- **THEN** generation fails with `//templstack:server marks a page or a component: put it in the doc comment of one, or above the package clause` (`internal/routes` `TestErrors`, `testdata/errors/server`)

### Requirement: The browser reads a slash tree's addresses as the server does
For the pages of a slash tree whose views the browser renders, the address
the browser sends a navigation to SHALL be the one the route handler's form
step answers without a redirect, and the path parameters the browser reads at
it SHALL be those the handler's mux gives the page: a `{...}` value joined
by slashes, never holding the final `/`. `browser/testdata/slashpaths.json`
SHALL hold the cases, read by the browser's tests and by the Go tests of the
examples, so that neither side changes alone.

#### Scenario: The shared table
- **WHEN** every row of the table with an address is run through the browser's address and parameter reading, and through the form step and a mux of the rows' pages
- **THEN** the browser's address is the form step's, and the parameters agree, for the root, a page, one and two parameters, an escaped value, a name with a dot in an earlier segment, a rest with a tail and without

#### Scenario: A file's address
- **WHEN** a row's page is `/feed.xml`
- **THEN** the table has no address for it, in either form, and the server decides

#### Scenario: Outside a slash tree
- **WHEN** the same rows are read for a tree whose addresses end without a slash
- **THEN** the address is the path without its final slash, the root's aside, and the parameters read are the same

### Requirement: An unknown path belongs to one directory
A path that names no page SHALL get its error pages, its layouts and its
middleware from one directory: the one the mux prefers for that path, the
literal segment before a parameter at the first segment where two directories
differ, else the deeper directory. The generated handler SHALL choose the
directory for the error page and for the middleware by that one rule, so a
directory beside a parameter directory never gives its middleware to the error
page of another. A package SHALL be below a directory, and guarded by its
middleware, by whole path segments: `administrator` is neither below `admin`
nor guarded by it, and a package outside the route tree is not the tree's.

#### Scenario: A guarded directory beside a parameter directory
- **WHEN** `admin` has middleware, a layout and an error page and holds the directory `{user}`, `{team}/reports` has middleware that refuses no one, and `GET /admin/reports/nothing` names no page
- **THEN** a visitor the middleware of `admin` refuses gets its answer (303), and one it admits gets the error page of `admin` inside the layout of `admin`, behind the middleware of `admin` and no other (`internal/routes/handlertest` `TestGuardBeside`)

#### Scenario: Unknown paths of the directories beside it
- **WHEN** `GET /acme/reports/nothing` and `GET /acme/nothing` name no page in the same tree
- **THEN** the root's error page is rendered, behind the middleware of `{team}/reports` for the first and none for the second (`internal/routes/handlertest` `TestGuardBeside`)

#### Scenario: A name that starts like another
- **WHEN** `admin` has middleware and `administrator` and `admin-x/users` are packages of the tree
- **THEN** none of them is below `admin`, `administrator` has no guard of its own, and a package outside the tree is no package of it (`internal/routes` `TestUnderBySegments`, `TestCodeGuardBySegments`)

### Requirement: The whole name of a route file is checked
The name of a page's or an endpoint's file SHALL be checked whole, also when no
URL segment comes of it (a parameter stands for it, or the name is `index`
followed by something after its last dot). A name outside letters, digits, `-`,
`_`, `.` and `~` SHALL be the error that names get, so a name never reaches the
comments or the Go of the generated links file.

#### Scenario: A name with a line break or a space
- **WHEN** a page file is named `post\nfunc init() { panic(1) }\n//x.go`, `post.go\nvar Injected = 1`, `index.go\nvar Injected = 1` or `a b.go`, or an endpoint file `feed\nvar Injected = 1\n//x.go`
- **THEN** generation fails with `file and directory names in a route tree may use letters, digits, '-', '_', '.' and '~'` (`internal/routes` `TestFileNamesWithoutSegment`)

### Requirement: A directory parameter's type is the expression parsed
The type of `//templstack:param NAME TYPE` SHALL be the expression the
generator parsed, not the words as written: `int/**/` and `int//x` are `int`,
and `string/**/` is `string`. The generated handler SHALL read the value with
the reader of that type, the links SHALL write it as that type, and a page
that takes the parameter with the same type SHALL be accepted.

#### Scenario: A type followed by a comment
- **WHEN** `//templstack:param id int/**/` (or `int//x`) stands above a directory's package clause, or `string/**/`
- **THEN** the handler reads the value with the `int` (or `string`) reader, the link writes it as an `int` (or `string`), and a page `Post(id int)` below is accepted (`internal/routes` `TestDirectoryParameterTypeAsParsed`)

### Requirement: A middleware answers with the error page
A directory's middleware SHALL be able to answer with `ui.ErrorPage(w, r,
status)`, a status from 400 to 599, instead of handing the request on: the
answer of a page of its directory failing with the status, the error page of
that directory or the nearest above it inside the layouts above it, never a
layout or error page of a directory whose middleware has not run. The status
SHALL be neither logged nor told to the error hook. The call SHALL be the
middleware's whole answer, made once before anything is written: a second
call for the same request SHALL write nothing and SHALL log one warning at
WARN (`ui.ErrorPage: called again for a request it already answered`, with
the request's path), so the first one's status and page stay, and what the
middleware wrote before SHALL stay, the error page following it under the
status already written. The answer is a failure of the framework,
`no-store` whatever was set ("Every failure answer is no-store").
Called by the stand-in of a test client past the guards (`test-helpers`),
which replaces the directory's chain, it SHALL answer with the error page of
the innermost directory with middleware at or above the page's directory, and
a real guard's call SHALL NOT be reached there.

#### Scenario: A guard above the page's directory refuses
- **WHEN** the root's middleware calls `ui.ErrorPage(w, r, 404)` for a page of `admin`, whose directory has its own middleware, layout and error page
- **THEN** the answer is 404 with the root's error page in the root's layout, without the admin layout or error page, on a document load, a navigation in place and a view navigation (`ui` `TestErrorPageFromMiddleware`, `internal/routes/handlertest` `TestErrorPageOfTheGuard`)

#### Scenario: The page's own guard refuses
- **WHEN** admin's middleware calls `ui.ErrorPage(w, r, 404)` for a page of `admin/reports`, which has a layout and an error page and no middleware
- **THEN** the answer is admin's error page inside the root's and admin's layouts, without that of reports, the same as a page of admin failing with 404

#### Scenario: A view navigation
- **WHEN** a view navigation's page chain answers with `ui.ErrorPage`
- **THEN** no read of the page runs, and the runtime shows the error page in place with no further request and keeps the route's view (`browser` `navigate.viewErrorPage.test.mjs`)

#### Scenario: A request that reads no page
- **WHEN** the middleware calls it for a page data request without navigation, a form submission or a request of an endpoint's chain
- **THEN** the answer is the plain status, as `http.Error` writes it (`ui` `TestErrorPageWhereNoPageIsRead`)

#### Scenario: A cookie the guard set
- **WHEN** the middleware sets a cookie, then calls `ui.ErrorPage`
- **THEN** the answer carries the cookie (`ui` `TestErrorPageFromMiddleware`)

#### Scenario: A handler generated before
- **WHEN** a chain carries no error pages
- **THEN** the answer is the plain status and the process logs once, at WARN, that the tree is to be generated again (`ui` `TestErrorPageOldChain`)

#### Scenario: A tree whose addresses end in a slash
- **WHEN** the root's guard, and admin's, answer with `ui.ErrorPage(w, r, 404)` in a tree whose addresses end in a slash, for `/`, `/admin/` and the path `/admin/nothing/` that names no page
- **THEN** the answer is 404 with the page marker and the error page of the guard's own directory inside the layouts at and above it (root's error page without the admin layout for the root's guard; admin's error page in both layouts, without root's error page, for admin's), on a document load, a navigation in place and a view navigation, and the page's view is not shown (`ui/uitest` `TestErrorPageInASlashTree`)

#### Scenario: A view navigation to no page in a slash tree
- **WHEN** either guard of that tree answers a view navigation to `/admin/nothing/`, which names no page and so has no view
- **THEN** the answer is the one to a view navigation to the page `/admin/`: 404 with the guard's error page in place, not viewed (`ui/uitest` `TestErrorPageViewNavigationToNoPageInASlashTree`)

#### Scenario: The slash redirect behind the guard
- **WHEN** admin's guard answers with `ui.ErrorPage` and the address `/admin` is asked without the slash
- **THEN** the answer is the guard's, the one of `/admin/nothing`, on a document load and a navigation in place (`ui/uitest` `TestErrorPageSlashRedirectBehindTheGuard`)

#### Scenario: The slash redirect comes first
- **WHEN** admin's guard hands the request on and the address `/admin` is asked without the slash
- **THEN** the answer is the redirect to `/admin/` (308 for a document load; 204 with the redirect to `/admin/` for a navigation in place), before any page renders (`ui/uitest` `TestErrorPageSlashRedirectBehindTheGuard`)

#### Scenario: A request built by hand
- **WHEN** `ui.ErrorPage` is called with a request the framework does not serve, as `httptest.NewRequest` builds it
- **THEN** the answer is the plain status, as `http.Error` writes it, with `Cache-Control: no-store`, and nothing panics (`ui` `TestErrorPageBehindNoChain`)

#### Scenario: A HEAD request
- **WHEN** admin's middleware answers a `HEAD` request of a page of its directory with `ui.ErrorPage(w, r, 404)`
- **THEN** the answer has the status, the headers and the body of the answer to the `GET`, whose page header is the current build's (`ui` `TestErrorPageHead`)

#### Scenario: A 503
- **WHEN** a middleware answers with `ui.ErrorPage(w, r, 503)` on a document load, a navigation in place and a view navigation
- **THEN** the answer is 503 with the error page, no `Retry-After`, and `Cache-Control: no-store` on each, and the error hook is told nothing (`ui` `TestErrorPage503Headers`)

#### Scenario: After an outer AnswerWithPage
- **WHEN** an outer middleware of the same chain called `ui.AnswerWithPage` and an inner one answers a view navigation with `ui.ErrorPage(w, r, 404)`
- **THEN** the answer is the one it is without the outer call, 404 with the error page of the inner middleware's directory, and no read runs (`ui` `TestErrorPageAfterAnswerWithPage`)

#### Scenario: Called twice
- **WHEN** a middleware calls `ui.ErrorPage` with 404 and then with 503
- **THEN** the status is 404 with the error page of its directory, shown once and not doubled, on a document load, a navigation in place and a view navigation, nothing panics, and one warning at WARN `ui.ErrorPage: called again for a request it already answered` is logged for each request (`ui` `TestErrorPageCalledTwice`)

#### Scenario: Called after the middleware wrote
- **WHEN** a middleware wrote the header with status 418, or wrote the body `early`, and then calls `ui.ErrorPage(w, r, 404)`
- **THEN** the answer is the error page under 418 in the first case, and `early` followed by the error page under 200 in the second, on each kind of page request, and nothing panics (`ui` `TestErrorPageAfterTheMiddlewareWrote`)

#### Scenario: A stand-in past the guards
- **WHEN** a test client's stand-in, written to answer every request with `ui.ErrorPage(w, r, 404)`, serves a document load and a navigation in place of `/`, `/admin`, `/admin/reports`, `/admin/stats`, and of a path that names no page
- **THEN** each is 404 with the error page of the innermost directory with middleware at or above the page's directory: the root's for `/` and the unknown path under it, admin's for `/admin`, `/admin/reports` and `/admin/nothing`, and that of the directory `tools` for `/admin/stats` (`ui/uitest` `TestPastGuardsStandInErrorPageOfItsDirectory`, `TestPastGuardsStandInErrorPage`)

#### Scenario: A stand-in behind an endpoint's chain
- **WHEN** the same stand-in answers a procedure call and a resource's endpoint
- **THEN** each is the plain `404` `Not Found` with `Content-Type: text/plain; charset=utf-8`, no HTML (`ui/uitest` `TestPastGuardsStandInErrorPage`)

#### Scenario: A real guard past the guards
- **WHEN** a real guard of the root, of admin or of the directory `tools` (`/admin/stats`) refuses with `ui.ErrorPage`, and the page is asked by a plain client and by a client past the guards
- **THEN** the plain client gets 404 with the guard's error page, and the client past the guards gets 200 with the page itself, the guard's call never reached (`ui/uitest` `TestPastGuardsSkipsTheGuardsErrorPage`)

#### Scenario: Two middleware of one chain
- **WHEN** the inner middleware of a chain answers with `ui.ErrorPage(w, r, 404)` and the outer one calls `ui.ErrorPage(w, r, 503)` after `next` returned
- **THEN** on a document load, a navigation in place and a view navigation the answer is 404 with the inner one's page shown once and no `503`, one `<html`, and one warning at WARN for the request, again for a second request of each kind, and for 24 requests at once, each answered and warned of alone (`ui` `TestErrorPageCalledByTwoMiddleware`)

### Requirement: A middleware names the request it serves
`ui.IsDataRequest(r)` SHALL be true for a page data request, a `POST` to a
page's URL with `X-Templstack-Data: 1`, and `ui.IsViewNavigation(r)` for such a
request that is a view navigation, with `X-Templstack-Navigate: 1` and the
frame digest of the page on screen, to a page whose view the browser renders.
Both SHALL be false for a document load, a `GET` navigation, a form submission
and a procedure call, and `IsViewNavigation` false for a page data request
that carries no frame digest. In the chain of a resource run for one of its
reads both SHALL be false: that request is the endpoint's. They read headers,
which any client can send, so they SHALL NOT decide access.

#### Scenario: Each kind of request
- **WHEN** a middleware of the page's chain and one of a resource's record what the two functions say for a document load, a `GET` navigation, a page data request, a view navigation and a page data request with `X-Templstack-Navigate` and no frame
- **THEN** the page's chain sees neither, neither, the first only, both, and the first only; the resource's chain sees neither in each (`ui` `TestIsDataRequestAndViewNavigation`)

#### Scenario: A form submission and a procedure call
- **WHEN** a form submission with `X-Templstack-Navigate: 1` and a procedure call are asked
- **THEN** neither is a data request or a view navigation (`ui` `TestIsDataRequestAndViewNavigation`)

#### Scenario: Wrapped around the handler, views by the server off
- **WHEN** a middleware wrapped around a tree's `Handler()` records what the two functions say before the framework routes the request, with `ui.ServerNavigation(false)` set, for a `GET` of a page, a `GET` navigation, a page data request, a view navigation, a form submission and a page data request from another site
- **THEN** it sees neither for the `GET`s and the form submission, `IsDataRequest` alone for each of the three POSTs with the data header, and `IsViewNavigation` never: the route's view is not known there (`ui/uitest` `TestPredicatesWrappedAroundTheHandler`)

#### Scenario: Wrapped around the handler, the default
- **WHEN** the same middleware records the same requests with the default setting
- **THEN** it sees neither for any request (`ui/uitest` `TestPredicatesWrappedAroundTheHandler`)

#### Scenario: A cross-site request carrying the headers
- **WHEN** a page data request with the data header comes from another site
- **THEN** the framework refuses it with 403 where it serves a page data request (`ui.ServerNavigation(false)`), and with 405 for the POST without a form where it does not (the default), whatever the predicate said to the wrapper (`ui/uitest` `TestPredicatesWrappedAroundTheHandler`)

#### Scenario: In the chains of a batch
- **WHEN** a stand-in of a test client records, for a page data request and a view navigation of a page and for a resource's endpoint, which chain ran and what the two functions say
- **THEN** a `GET` of the page and a `GET` navigation show the page's chain with neither; the page data request the page's chain with `IsDataRequest` alone and then the resource's chain with neither; the view navigation the page's chain with both and then the resource's chain with neither; the resource's endpoint the resource's chain with neither (`ui/uitest` `TestPredicatesInTheChainsOfABatch`)

### Requirement: A middleware has a view navigation answered with the page
`ui.AnswerWithPage(ctx)`, called by a middleware of a page's chain with the
request's context before it hands the request on, SHALL have the view
navigation it serves answered with the whole page: the bytes of the page's
`GET` navigation answer, with the headers and status the answer has when no
frame is on screen, so that no read runs behind its resource's chain, the
page function and each read run once, and the page's render reads with the
context the page's chain handed on. On any other request it SHALL do nothing:
a `GET` navigation, a page data request without navigation, a resource's
endpoint, and a call from a resource's chain, which runs once the page's chain
ran, SHALL be answered as without it.

#### Scenario: The whole page
- **WHEN** a page chain's middleware that stores a viewer `rotated` in the context calls `AnswerWithPage` for a view navigation whose resource's chain stores `arrived`
- **THEN** the answer equals the `GET` navigation's, shows `rotated`, carries the build header and the fallback's `Content-Type` and `Cache-Control`, and the page function and the read run once each; without the call the answer is the frame document with `arrived` and no `rotated` (`ui` `TestAnswerWithPage`)

#### Scenario: Any other request
- **WHEN** the same middleware calls it on a `GET` navigation, a page data request, the resource's endpoint, and (as a resource's chain's middleware) on a view navigation
- **THEN** the first shows `rotated` as always, the page data request and the endpoint answer as without the call, and the view navigation is answered with its frame document (`ui` `TestAnswerWithPageElsewhere`)

### Requirement: A refused name answers as an unknown name
A plain 404 the framework answers SHALL be `http.NotFound`'s, status, body
(`404 page not found`) and headers, with `Cache-Control: no-store` beside them: for a name nothing declares, a name a
guard refuses with `ui.ErrorPage(w, r, 404)` where no page is read, a
procedure, shard, stream or form that fails with `cx.Fail(404)` or
`@ui.Fail(404)` at its endpoint, and a page data request or form post refused
on a path that names no page. A resource is excepted. A code module and a
page's view module (`runtime-HASH/code-ID.js`, `view-X.js`) are such names
too: the 404 of a name this build lacks and the refusal of an existing module
by its guard's `ui.ErrorPage(w, r, 404)` or bare `http.NotFound` SHALL have
the same status, body and headers, for every method and with or without a
revalidation or gzip request (no `ETag`, `Vary` or `Content-Encoding` on
either). A code module's name is a hash of its directory's import path,
computable by anyone, so a difference would reveal that a guarded directory
exists. For that reason the framework's 404 carries no `X-Templstack-Page`
build, but for the runtime's reserved probe name (page-rendering, "Missing
hashed names are never cached").

#### Scenario: A guard hides a directory's names
- **WHEN** the guard of a directory answers `ui.ErrorPage(w, r, 404)` to a procedure call, resource, shard or stream request, form post or upload hook of a declaration of that directory
- **THEN** the answer has the status, body and every header of the same request to a name nothing declares (`ui` `TestRefusedNameAnswersAsUnknown`)

#### Scenario: A function fails with 404
- **WHEN** a procedure fails with `cx.Fail(404)` or a shard renders `@ui.Fail(404)`
- **THEN** the answer is byte for byte the unknown name's, `http.NotFound`'s status, body and headers with `Cache-Control: no-store` (`ui` `TestRefusedNameAnswersAsUnknown`, `TestAnswerFailureNotFound`)

#### Scenario: A resource fails with 404
- **WHEN** a resource's function fails with `cx.Fail(404)` for one set
- **THEN** the request answers 200 with `[404]` for that set, which only a visitor its guard let through sees (`docs/security.md`)

#### Scenario: A guard hides a module
- **WHEN** a code module, a view module, and a view module in development mode are refused by their guard with `ui.ErrorPage(w, r, 404)`, and a name no module has is requested, with `GET`, `HEAD`, `POST`, `PUT`, `DELETE`, `OPTIONS` and `PATCH`
- **THEN** the two answers have the same 404 status, body and headers for each method, none carries `X-Templstack-Page`, `ETag`, `Vary` or `Content-Encoding`, and for a method other than `GET` and `HEAD` so does the module its guard would hand on (`ui` `TestAlikePairsCarryTheBuildHeaderAlike`)

#### Scenario: A guard that answers a bare 404
- **WHEN** a guard refuses a code module with `http.NotFound`
- **THEN** its answer has the unknown name's status, body and headers, `Cache-Control: no-store` included, for `GET` and `HEAD`, and so it is for a view module (`ui` `TestModuleRefusedWithHTTPNotFoundAnswersAsUnknown`)

### Requirement: A malformed request tells no name
Every endpoint that addresses a declaration by name SHALL check, in order:
what reads no declaration, for any name; then the name, the plain 404, also
for a form posted at a page whose chain does not include the form's; then the
chain, the body bounded before it; last what depends on the declaration.
Nothing that reads the declaration SHALL answer before the chain.

#### Scenario: A cross-site request to an unknown name
- **WHEN** a cross-site `POST` reaches `/_templstack/call/nothing.here`
- **THEN** the answer is 403, as for a declared procedure (`ui` `TestDeclaredNameAnswersBadRequestsAsUnknown`)

#### Scenario: A malformed body to a guarded name
- **WHEN** a visitor the guard refuses with `ui.ErrorPage(w, r, 404)` sends a malformed or oversized body, a body of a type the form does not take, or an upload hook a bad token, to a declaration of that directory
- **THEN** the answer is byte for byte that of a name nothing declares; a guard that answers 401 answers 401; a visitor the guard lets through gets 400, 413 or 415 (`ui` `TestDeclaredNameAnswersBadRequestsAsUnknown`)

#### Scenario: A hidden form posted at another page
- **WHEN** a form of a directory whose guard answers 404 is posted at a page whose chain does not include that guard, such as a page behind a sign-in redirect
- **THEN** the answer is byte for byte that of a name nothing declares, and no middleware of that page runs (`ui` `TestFormNameBehindAnotherPage`)

#### Scenario: A middleware reads the body
- **WHEN** a middleware of a procedure, shard, stream or resource reads an oversized body
- **THEN** its read ends at 1 MiB with `*http.MaxBytesError` and the answer is 413 (`ui` `TestEndpointBodyBoundedBeforeTheChain`)

#### Scenario: A page mounted by hand
- **WHEN** a cross-site form post reaches a page mounted with `ui.Page` outside a route tree
- **THEN** the answer is 403 and the page function does not run (`ui` `TestHandMountedFormChecksFirst`)

### Requirement: A form's own body type after its middleware
A form's own body type, multipart for a form with a file field and URL-encoded
for another, SHALL be answered 415 after the page's chain, for a request the
chain handed on. Before the chain a body of a type the form does not take
SHALL be bounded at `FormBodyBytes`, whatever the form's upload limit, and
not consumed by the framework, so the page's middleware may see it.

#### Scenario: A form in the other encoding
- **WHEN** a URL-encoded body is posted to a guarded form with a file field, or a multipart body to a guarded form without one
- **THEN** the guard answers, as for a name nothing declares; a visitor it lets through gets 415, with and without JavaScript (`ui` `TestDeclaredNameAnswersBadRequestsAsUnknown`)

#### Scenario: The middleware reads the body
- **WHEN** the page's middleware reads a body over `FormBodyBytes` of a type the form does not take
- **THEN** the read ends at `FormBodyBytes` with `*http.MaxBytesError`, and the submission is answered 415 (`ui` `TestFormWrongBodyTypeAfterTheChain`)

### Requirement: A middleware tells a navigation in place
`ui.IsNavigation(r)` SHALL be true for the runtime's navigation in place, a
`GET` or `HEAD` with `X-Templstack-Navigate: 1`, its prefetch included, and
false for a document load, a page data request, a view navigation, a form
submission and a procedure call. It reads the method and a header, which any
client sends, so it SHALL NOT decide access.

#### Scenario: Each kind of page request
- **WHEN** a middleware of the page's chain records it for a document load, a `GET` and a `HEAD` navigation, a page data request and a view navigation
- **THEN** it is true for the two navigations alone (`ui` `TestIsDataRequestAndViewNavigation`)

#### Scenario: A prefetch of a navigation
- **WHEN** a middleware records it for the runtime's prefetch, a `GET` or `HEAD` with `X-Templstack-Navigate: 1` and `X-Templstack-Prefetch: 1`, and for a `GET` with `X-Templstack-Prefetch: 1` alone
- **THEN** it is true for the first two and false for the last (`ui` `TestIsPrefetch`)

### Requirement: A guarded page answers as a path that names no page
Under a directory whose middleware answers a visitor with
`ui.ErrorPage(w, r, 404)`, a redirect or another status it writes itself, a
page's or an endpoint's address SHALL answer that
visitor as an address below it that names no page: the same status, body and headers
but `Date`, for every kind of request, well formed or not. Checks that read no
application code SHALL run before any middleware; answers of the route
handler SHALL come behind the route's own chain.

#### Scenario: Every kind of request, every flaw
- **WHEN** an anonymous visitor sends a document load, `HEAD`, a navigation in place, a page data request, a view navigation, a form post, an upload hook, or `POST`, `PUT`, `DELETE`, `PATCH`, `OPTIONS` without a marker, well formed or with a wrong body type, an empty or oversized body, a foreign `Origin`, `Sec-Fetch-Site: cross-site`, no `X-Templstack-Request` or another build, to `/admin/posts/new` and to `/admin/nothing`, to `/admin/posts/123` and to `/admin/posts/123/x`, to the other form or another spelling of each
- **THEN** both answers are the same, with `ui.ServerNavigation` on and off, in a tree with and without the final slash (`ui/uitest` `TestGuardedPageAnswersAsNoPage`)

#### Scenario: A guard that redirects or answers 401
- **WHEN** the guard answers `http.Redirect(w, r, "/login", 303)` or `http.Error` with 401 to the same requests, a view navigation included
- **THEN** each pair but a group's page beside unguarded paths answers alike; a view navigation gets the redirect answer with `X-Templstack-Page` at both, which the runtime follows in place (`ui/uitest` `TestGuardedPageAnswersAsNoPage`, `TestRedirectingGuardAnswersAViewNavigation`)

#### Scenario: A group, nested guards, a parameter directory, an endpoint
- **WHEN** the same requests reach a page of a guarded group and a path beside it, a page under an outer middleware that passes and an inner guard and a path below it, a page of a guarded parameter directory and a path below it, and an endpoint of a guarded directory and a path beside it
- **THEN** each pair answers alike (`ui/uitest` `TestGuardedPageAnswersAsNoPage`)

#### Scenario: A visitor the guard admits
- **WHEN** a signed-in visitor asks the same addresses
- **THEN** the page answers 200, another method 405 with `Allow`, the other form 308 (as written to a submission of the runtime), another spelling 307, a form post with a wrong body type 415, a well-formed form post to a path that names no page the plain 404, and the middleware of the page's own directory saw the request's method, the page's pattern and its path values for the 405 and the 308 (`ui/uitest` `TestGuardedPageForAVisitor`)

#### Scenario: A body read by the chain
- **WHEN** a middleware reads the whole body of any request to a page's address or to a path that names no page
- **THEN** its read ends at 1 MiB; an endpoint's body is its own (`ui` `TestPageBodyBoundedBeforeTheChain`)

### Requirement: A middleware tells a request sent ahead of a navigation
`ui.IsPrefetch(r)` SHALL be true for a `GET` or `HEAD` the runtime sent ahead
of a navigation no visitor has asked to follow yet, with `X-Templstack-Prefetch:
1`, with `X-Templstack-Navigate: 1` (then also `IsNavigation`, as the runtime
sends it) or without; for the page data request the runtime sent ahead with
`X-Templstack-Prefetch: 1`, a view navigation's included (then also
`IsDataRequest`), for a page the browser renders; in the chain of each
resource such a data request reads, where `IsDataRequest` is false; and for
the browser's own prefetch or prerender of a link, a `GET` or `HEAD` with
`Sec-Purpose: prefetch`, possibly followed by `;prerender`, which is a
document load. It SHALL be false for a view navigation a click sends, for a
`POST` that is no page data request (a request to a resource's endpoint
included), for any other method, for `Sec-Purpose` on a `POST`, for any other
`Sec-Purpose`, `prerender` alone included, for `X-Templstack-Prefetch` of
another value than `1`, and for the older `Purpose` header. In middleware
wrapped around a tree's `Handler()`, which does not know the route, a page
data request SHALL count only as `IsDataRequest` counts it there, while
`ServerNavigation(false)` is set: outside the tree a `POST` with the
framework's headers may be a form submission of a tree that ignores them. The
framework's own decline of a prefetch while a flash waits SHALL read the
runtime's header as `IsPrefetch` does, and only it, not `Sec-Purpose`; it
SHALL cover the page data request and SHALL come after the page's chain, whose cookies go out with its `204`. It
reads the method and headers, which any client sends, so it SHALL NOT decide
access. The runtime SHALL send `X-Templstack-Prefetch: 1` with a page or a
data request it fetches ahead, and its answer SHALL be what the click shows,
without a second request, within 30 seconds, so a middleware or page that
skips something for a prefetch, a resource's middleware included, does not do
it at the navigation either.

#### Scenario: Each kind of request
- **WHEN** a middleware of a page's chain records `IsDataRequest`, `IsViewNavigation`, `IsNavigation` and `IsPrefetch` for a document load, a `GET` navigation, the runtime's prefetch as a `GET` and as a `HEAD`, a prefetch header of `0`, a prefetch header alone, `Sec-Purpose: prefetch` as a `GET` and as a `HEAD`, `Sec-Purpose: prefetch;prerender`, a navigation that also carries `Sec-Purpose: prefetch`, `Sec-Purpose: preview` and `Purpose: prefetch`
- **THEN** the four answers are, in that order, none; `IsNavigation` alone; `IsNavigation` and `IsPrefetch`, twice; `IsNavigation` alone; `IsPrefetch` alone, four times; `IsNavigation` and `IsPrefetch`; none, twice (`ui` `TestIsPrefetch`)

#### Scenario: A view navigation
- **WHEN** a view navigation is sent as the runtime sends it for a click, and again with `X-Templstack-Prefetch: 0` or with `Sec-Purpose: prefetch`
- **THEN** the page's chain sees `IsDataRequest` and `IsViewNavigation` and neither `IsNavigation` nor `IsPrefetch` (`ui` `TestIsPrefetch`)

#### Scenario: A resource's middleware
- **WHEN** a resource's middleware records `IsPrefetch` for a read of a page data request and of a view navigation, each fetched ahead and sent by a click, and for a request to the resource's endpoint with `X-Templstack-Prefetch: 1`
- **THEN** it is true in the page's chain and the resource's for the two fetched ahead, false in both for the clicks, and false at the endpoint (`ui` `TestIsPrefetchInResourceChain`)

#### Scenario: Around Handler()
- **WHEN** a wrapper around a tree's `Handler()` records `IsPrefetch` for the runtime's `GET` prefetch and for data requests fetched ahead of a page not marked and of an `ssr=false` page, with the default `ServerNavigation(true)` and with `ServerNavigation(false)`
- **THEN** it is true for the `GET`, false for both data requests under the default, the `ssr=false` page's being answered as one inside the tree, and true for both with `ServerNavigation(false)` (`ui/uitest` `TestIsPrefetchAroundHandler`)

#### Scenario: A view navigation fetched ahead
- **WHEN** a view navigation is sent as the runtime sends it for a prefetch, with `X-Templstack-Prefetch: 1`, and a page data request alone carries that header
- **THEN** the page's chain sees `IsDataRequest` and `IsPrefetch`, and `IsViewNavigation` for the first only, never `IsNavigation` (`ui` `TestIsPrefetch`)

#### Scenario: A POST of the application's
- **WHEN** a `POST` that is no page data request, without `X-Templstack-Data`, carries `X-Templstack-Navigate: 1` and `X-Templstack-Prefetch: 1`
- **THEN** the page's chain sees none of the four (`ui` `TestIsPrefetch`)

#### Scenario: The runtime fetches ahead and the click uses it
- **WHEN** a press on a link to a page the server renders fetches its page, and the link is then clicked
- **THEN** the one request carries `X-Templstack-Prefetch: 1`, the click sends none, and the navigation shows that answer (`browser/test/navigate.press.test.mjs`); a hover under `data-templstack-preload` is used by the click alike (`browser/test/navigate.prefetch.test.mjs`); for a page the browser renders the request is its page data request, which the click takes and the browser renders (`browser/test/prefetch.view.test.mjs`)

#### Scenario: Too old
- **WHEN** the click comes more than 30 seconds after the page was fetched ahead
- **THEN** the page is fetched again (`browser/test/navigate.prefetch.test.mjs`); a page's data request is sent again (`browser/test/prefetch.view.test.mjs`: `an answer older than 30 seconds is dropped: the click asks again`)

#### Scenario: The runtime's own headers
- **WHEN** a `GET` carries `X-Templstack-Navigate: 1` and `X-Templstack-Prefetch: 1`, the names the runtime sends (also for the development check of a view navigation)
- **THEN** `IsPrefetch` and `IsNavigation` are true and `IsViewNavigation` and `IsDataRequest` false (`ui` `TestIsPrefetchRuntimeHeaders`)

#### Scenario: Shapes of the headers
- **WHEN** `Sec-Purpose` is `prefetch`, `prefetch;prerender`, ` prefetch ; prerender`, or the first of two headers `prefetch`; or it is `prerender` alone or first, a comma list, another case, empty, a prefix or longer word of `prefetch`, or the second of two headers; or the method is `POST` or `PUT`; or `X-Templstack-Prefetch` is `true` or `1 `; or `X-Templstack-Prefetch: 1` comes with `X-Templstack-Navigate: 0`, or beside `Sec-Purpose: prerender` alone
- **THEN** `IsPrefetch` is true for the first four, false for the next ones and true for the last two; with the runtime's two headers it stays true beside `Sec-Purpose: preview` (`ui` `TestIsPrefetchHeaderShapes`)

#### Scenario: A flash declines the runtime's prefetch alone
- **WHEN** a flash waits in its cookie and a `GET` carries `X-Templstack-Prefetch: 1` with `X-Templstack-Navigate: 1` or without, or `Sec-Purpose: prefetch` alone
- **THEN** the first two get 204 without a render, the browser's prefetch is rendered (`ui` `TestDeclinePrefetchReadsTheRuntimeHeader`); a middleware of the page's chain that read the flash ran before the 204 (`ui` `TestFlashPrefetchDeclinedAfterAMiddlewareRead`)

#### Scenario: A flash declines a prefetched data request
- **WHEN** a flash waits in its cookie and a page data request carries `X-Templstack-Prefetch: 1`, and then the click's request does not
- **THEN** the first gets 204 without a render or a read and leaves the cookie, the second shows the page with the flash (`ui` `TestFlashPrefetchDeclinedDataRequest`)

### Requirement: An endpoint that upgrades a GET checks its origin
`ui.SameOrigin(r)` SHALL report whether `r` passes the cross-origin check a
protected endpoint applies to a request with an unsafe method, by the same
check, for any method of `r`: true for `Sec-Fetch-Site` `same-origin` or
`none`; for another value, true only when `ui.TrustOrigin` admitted the
`Origin`; without `Sec-Fetch-Site`, or with it empty, true when the `Origin`'s
host is the request's `Host` (the scheme is not compared) or a trusted origin,
false for any other `Origin`, `null` included; true for a request with neither
header, a client that is no browser, whose authentication is the
application's. It SHALL only report: it answers and logs nothing, and leaves
`r` as it was. The framework SHALL still refuse only unsafe methods; an
endpoint that upgrades a `GET` asks it before upgrading.

#### Scenario: Each kind of origin
- **WHEN** a `GET` with `Upgrade: websocket` and `Connection: Upgrade` carries no header, the same origin (with `Sec-Fetch-Site: same-origin` and from an old browser), the same host under another scheme, `Sec-Fetch-Site: none`, `cross-site`, `same-site`, a foreign `Origin`, `Origin: null`, an empty `Sec-Fetch-Site` with a foreign or the same `Origin`, or a trusted origin (cross-site and from an old browser)
- **THEN** `SameOrigin` is true for no header, the same origin, the same host, `none`, the empty one with the same `Origin` and the trusted origin, false for the others; a `POST` with the same headers gets the same answers, which are those of the cross-origin check of an endpoint, and the request's method is unchanged (`ui` `TestSameOrigin`)

#### Scenario: The refusal of unsafe methods is unchanged
- **WHEN** a request with an unsafe method comes from another site at any address
- **THEN** it gets the one refusal as before (`ui/uitest` `TestCrossSiteRefusalIsOneAnswer`, `ui` `TestEveryEndpointRefusesAlike`)

### Requirement: An error answer follows Accept
The failure of a `GET` or `HEAD` that is no page data request SHALL be
answered with the error page only when one of the media ranges of its
`Accept` lines is `text/html` or `application/xhtml+xml` with a quality above
0. The lines SHALL be split on
commas, all of them, each range compared without case and exactly (not as a
substring) after its parameters are cut off; its quality is its first `q`
parameter, 1 without one, and a `q` that is no qvalue (`0` or `1` with at
most three decimals, `1` only as `1.000`) names nothing. A comma inside a
quoted parameter value ends the range, which the framework does not
understand: `text/html;foo="a,b";q=0` names `text/html`. Any other request
(none, as Go's `http.Client` and other programs send it, `*/*`, `text/*`,
`application/json`, an empty header present, `q=0`) SHALL get the plain answer
of the status. Both forms SHALL carry `Cache-Control: no-store` and
`Vary: Accept`, the latter added once, after a `Vary` the chain set, name by name
without case, to every such request, also where there is no error page. One
function SHALL decide it for every error answer, so a name a guard hides and a
name nothing declares answer alike under every `Accept`: a guard's
`ui.ErrorPage`, a path that names nothing, `NoPage`, `ui.Fail`, a page's 500
and the 503 of a done context. A view navigation SHALL get the page as before,
whatever its `Accept`. Only a `GET` or `HEAD` whose `Accept` names HTML and a
request shaped as a view navigation (a `POST` with the request, data,
navigation and frame headers) SHALL get the page; every other request (a
`POST` that is not shaped as a view navigation, `PUT`, `DELETE`, `PATCH`,
`OPTIONS`, any other method), at a path that names no page too, SHALL get the
plain answer of the status, `no-store` too, whatever its
`Accept` names, the same answer as without the header. A page that renders
SHALL answer whatever `Accept` says, and carry no `Vary: Accept`.

#### Scenario: Accept absent or naming HTML
- **WHEN** `GET`, `HEAD` and the runtime's navigation in place ask `/admin/nothing`, a page its guard refuses with `ui.ErrorPage(404)`, a handler its guard refuses and a page whose render fails with `Fail(404)`, with `text/html`, `TEXT/HTML`, ` text/html `, `application/xhtml+xml`, `text/html, */*;q=0.8`, `text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8`, `text/html;level=1;q=0.5`, `text/html;q=0.001`, `text/html;q=1.000`, `text/html;q=1.`, the two lines `application/json` and `text/html`, `text/html;q=0, application/xhtml+xml`, or `text/html;foo="a,b";q=0`
- **THEN** each answer is 404 with `admin`'s error page as `text/html; charset=utf-8` and `Vary` holding `Accept`, and the four answers of one request are equal in status, body and every header but `Date` (`ui` `TestErrorAnswerFollowsAccept`, `TestAcceptsHTML`)

#### Scenario: Accept naming no HTML
- **WHEN** the same four addresses are asked with no `Accept` header, `text/html;q=0`, `text/html ; Q=0.000`, `text/html;q=abc`, `text/html;q=2`, `text/html;q=1.001`, `text/html;q=0.0001`, `text/html;q=-1`, `text/htmlx`, `text/html/x`, `*/*`, `text/*`, `application/json`, `image/avif,image/webp,*/*`, an empty `Accept`, `,;,=,`, or the two lines `application/json` and `*/*`
- **THEN** each answer is the plain 404 with `Cache-Control: no-store` and `Vary` holding `Accept`, and the four answers of one request are equal in status, body and every header but `Date` (`ui` `TestErrorAnswerFollowsAccept`, `TestAcceptsHTML`)

#### Scenario: An empty Accept line
- **WHEN** a request whose head reads `Accept:` with nothing after it, which `net/http` reads as the one line `""`, asks `/admin/nothing`
- **THEN** the answer is the plain 404 `404 page not found` with `Cache-Control: no-store` and the `Vary` of the request without the header (`ui` `TestErrorAnswerFollowsAccept`)

#### Scenario: A page that fails with 500
- **WHEN** a page whose render fails with 500 is asked with each `Accept` of the two scenarios above
- **THEN** the answer is 500 with the error page for the first and the plain 500 with `Cache-Control: no-store` for the second, `Vary` holding `Accept` for both (`ui` `TestErrorAnswerFollowsAccept`)

#### Scenario: A page that renders
- **WHEN** a page that renders is asked with `Accept: application/json`
- **THEN** the answer is 200 with the page and `Vary` does not hold `Accept` (`ui` `TestErrorAnswerFollowsAccept`)

#### Scenario: The comma split and a long header
- **WHEN** an `Accept` holds 10000 ranges `application/json;a=b;c=d` and then `text/html`
- **THEN** it names HTML (`ui` `TestAcceptsHTML`)

#### Scenario: A code module a guard refuses
- **WHEN** a code module its guard refuses with `ui.ErrorPage(w, r, 404)` and a code name no module has are asked with `GET` and `HEAD`, under each `Accept` above
- **THEN** both answers are the 404 of the same status, body and headers but `Date` (`ui` `TestCodeModuleAnswersAlikeUnderAccept`)

#### Scenario: Vary is appended
- **WHEN** a middleware set `Vary: Cookie` and a path that names no page, a guard's refusal and a page's 500 are asked with `GET` and `HEAD`, with `text/html` and `*/*`
- **THEN** the lines of `Vary` are `Cookie` and `Accept`, `Accept` once; with no error page in the tree a path that names no page has `Vary: Accept` alone (`ui` `TestVaryAcceptAppended`)

#### Scenario: Vary names Accept once
- **WHEN** the `Vary` of an answer already names `Accept` in any case, among other names or in another line (`Accept, Cookie`, `accept`, `Cookie` and ` ACCEPT `)
- **THEN** it is left as it is (`ui` `TestVaryAcceptNamedOnce`)

#### Scenario: A view navigation
- **WHEN** a view navigation with no `Accept`, and with `Accept: */*`, is made to a path that names no page, to a page its guard refuses with `ui.ErrorPage(404)` and to a page that ends in `NoPage`
- **THEN** each answer is 404 with the error page in place, the three equal in status, body and every header but `Date` (`ui` `TestViewNavigationToNoPageAnswersAlike`)

#### Scenario: A view navigation a guard refuses
- **WHEN** a request shaped as a view navigation asks a page its guard refuses with `ui.ErrorPage(404)`, a path under that guard that names nothing, and a path that names nothing anywhere, in a tree with an error page and in one without
- **THEN** the answers are equal byte for byte in each tree; a guard that refuses with `http.NotFound` writes its own plain text instead, as documented (`ui` `TestViewNavigationRefusedAnswersAsUnknown`)

#### Scenario: A view navigation to a page that ends itself
- **WHEN** a view navigation asks a page whose reads ran and that ends in `ui.NoPage` or `ui.Fail(404)`, and a path that names nothing
- **THEN** with an error page the answers are equal; without one they differ by `X-Templstack-Page` alone, which the page's answer carries: it says the path matches a page with a view, which the list of pages tells every visitor past the directory's guards (`ui` `TestViewNavigationNoPageAnswers`)

#### Scenario: A read's chain refuses
- **WHEN** the chain of a read refuses with `ui.ErrorPage` and with `http.NotFound`, in a page data request and in a view navigation, in both trees
- **THEN** the two answer alike, the build header included (`ui` `TestReadRefusalCarriesTheBuild`)

#### Scenario: HEAD with an empty Accept line
- **WHEN** a HEAD whose head reads `Accept:` with nothing after it asks a path that names nothing, through a real server
- **THEN** the answer has no body, `Vary: Accept`, `Cache-Control: no-store`, and the headers of a HEAD without `Accept` (`ui/uitest` `TestHeadEmptyAccept`)

#### Scenario: A render that ends past its deadline
- **WHEN** a path that names no page and a page that ends in `NoPage` are asked with a context whose deadline passed
- **THEN** each answer is 503 with `Vary: Accept` (`ui` `TestContextDoneVariesByAccept`)

#### Scenario: A view navigation to a page that ends in Fail
- **WHEN** a view navigation (a `POST` with the request, data, navigation and frame headers) with no `Accept`, with `*/*` and with `text/html` is made to `/hidden/fail` and `/hidden/forbid`, pages whose functions end in `Fail(404)` and `Fail(403)`, behind a directory whose error page writes `hidden error STATUS`, and the runtime's navigation in place (`GET`, `Accept: text/html`, `X-Templstack-Navigate: 1`) asks the same two pages
- **THEN** each view answer has the status of the failure (404, 403), the body of the navigation in place, which is the error page (`hidden error 404`, `hidden error 403`), `X-Templstack-Page` and no `X-Templstack-View`, and every header but `Vary` and `X-Templstack-Page` equal to the navigation's, `Cache-Control: no-store` among them; the document `GET` with `Accept: */*` answers the status as plain text with `Cache-Control: no-store` and no error page (`ui` `TestViewNavigationToFailAnswersAsNavigation`)

#### Scenario: Fail(404) answers as a path that names no page
- **WHEN** a view navigation with `Accept: */*` is made to `/hidden/fail` and to `/hidden/nothing`, a path below it that names no page
- **THEN** the two answers have the same status and body (`ui` `TestViewNavigationToFailAnswersAsNavigation`)

#### Scenario: Another method gets the plain answer
- **WHEN** `POST`, `PUT`, `DELETE`, `PATCH`, `OPTIONS` and `PROPFIND`, none shaped as a view navigation, ask `/admin/nothing` with `Accept: text/html`, and again without `Accept`
- **THEN** each answer is the plain 404 `404 page not found` with `Cache-Control: no-store`, and the two answers of a method are equal in status, body and every header but `Date` (`ui` `TestOtherMethodsGetThePlainAnswer`)

#### Scenario: A view navigation POST gets the page at a path that names no page
- **WHEN** a `POST` with `Content-Type: application/json` and the request, data, navigation and frame headers, with no `Accept` and with `Accept: */*`, asks `/admin/nothing`
- **THEN** each answer is 404 with `admin`'s error page, whatever its `Accept` (`ui` `TestOtherMethodsGetThePlainAnswer`)

#### Scenario: A GET with the headers of a view navigation
- **WHEN** a `GET` of `/admin/nothing` carries the headers of a view navigation, with `Accept: text/html` and without `Accept`
- **THEN** it is answered as a navigation in place: the first is 404 with `admin`'s error page, `Cache-Control: no-store` and `Vary` of `Accept` and `X-Templstack-Navigate`, the second the plain 404 with `Cache-Control: no-store` and `Vary: Accept` (`ui` `TestGetWithViewNavigationHeadersFollowsAccept`)

### Requirement: An error page of an example shows fixed words
The error page of each example (`examples/layouts`, `examples/params`,
`examples/routing`, `examples/statuses`) and each error page the docs show
(`docs/errorpage.md`) SHALL write words of its own and never text taken from
the request: not the path and the query, which any link can write, nor a
header, which any client can send, since shown there it is a message of the
visitor's under the application's own layout and menu. The framework SHALL
still let an error page read the request (`ui.Request(ctx)`).

#### Scenario: The layouts example
- **WHEN** `GET /nowhere` is requested of `examples/layouts`
- **THEN** the answer is 404 with `<p>Nothing lives at this address.</p>` inside the root layout (`examples/layouts` `TestLayouts`)

#### Scenario: The params example
- **WHEN** `GET /users` is requested of `examples/params`
- **THEN** the answer is 404 with `<p>No page answers this address.</p>` inside the layout (`examples/params` `TestParameters`)

#### Scenario: The routing example
- **WHEN** `GET /books/two` and `GET /nowhere` are requested of `examples/routing`
- **THEN** each answer is 404 with `<p>Nothing lives at this address.</p>` inside the layout (`examples/routing` `TestRoutes`)

#### Scenario: The statuses example refuses a visitor
- **WHEN** `GET /staff?as=ada` is requested of `examples/statuses` as a document and as a navigation in place
- **THEN** each answer is 403 with `<p>Only the lead of the team may enter this page.</p>` and the page header (`examples/statuses` `TestStaffRoom`)

#### Scenario: The statuses example names nothing
- **WHEN** `GET /nowhere` is requested of `examples/statuses`
- **THEN** the answer is 404 with `<p>Nothing lives at this address.</p>` inside the layout, and the page does not hold `nowhere` (`examples/statuses` `TestChosenStatuses`)

#### Scenario: An error page may read the request
- **WHEN** a fixture error page of `internal/integration` writes `ui.Request(ctx).URL.Path` and `GET /missing` and `GET /posts/missing` are requested
- **THEN** each answer is 404 with `Nothing lives at <code>` followed by the escaped path and `</code>.` (`internal/integration` `TestRoutes`)

### Requirement: The canonical path is exported
`ui.CanonicalPath(r)` SHALL return the escaped path, without the query, that
a generated Handler redirects `r` to by "Clean paths first" (status 307; a
navigation in place gets the redirect answer for the same path), and `r`'s own
escaped path when `r` is in its canonical spelling. The request target `*`
SHALL come back unchanged. An empty path (`CONNECT host:port`, an
absolute-form request line without a path) SHALL give `/`. It SHALL read
`r.URL` as the caller left it, so that `CanonicalPath(r) ==
r.URL.EscapedPath()` asks whether `r` is in its canonical spelling, and SHALL
never panic for a request with a URL, a malformed path or raw path included.
It SHALL be an exported name of `ui`.

#### Scenario: Each spelling
- **WHEN** the paths of `browser/testdata/canonical.json` and `GET /%61bout`, `POST //a//b`, `GET /a/../b`, `DELETE /a/./b/`, `GET /caf%c3%a9`, `GET /a%2fb`, `GET /%2e/x` and `GET /_templstack%2fx` are given to `ui.CanonicalPath`, each with the query `?q=%2e`
- **THEN** it returns `/about`, `/a/b`, `/b`, `/a/b/`, `/caf%C3%A9`, `/a%2Fb`, `/%2E/x` and `/_templstack%2Fx`, and the query is in none of them (`ui` `TestCanonicalPath`)

#### Scenario: The path of the redirect
- **WHEN** a generated handler answers 307 to any of those requests
- **THEN** its `Location` is `ui.CanonicalPath(r)` followed by the query as written (`ui` `TestCanonicalPath`, handler `basic.Handler()`)

#### Scenario: A canonical spelling
- **WHEN** `GET /about`, `GET /caf%C3%A9`, `GET /tags/a$b`, `GET /tags/a%24b`, `GET /a%2Fb`, `GET /` and `GET /x/` are given to it
- **THEN** it returns each request's own escaped path, and the generated handler and `ui.Rules` answer none with a 307 to another path (`ui` `TestCanonicalPath`)

#### Scenario: The request target *
- **WHEN** `OPTIONS *` is given to it
- **THEN** it returns `*` (`ui` `TestCanonicalPath`)

#### Scenario: An empty path
- **WHEN** `CONNECT example.com:443`, and `GET http://example.com` and `HEAD http://example.com` as absolute-form request lines without a path, are given to it
- **THEN** it returns `/` for each, and `ui.Rules` hands each on without a 307 (`ui` `TestCanonicalPath`)

#### Scenario: A request with a URL never panics
- **WHEN** it gets a URL whose `Path` is `%zz`, `/%`, `%`, `/a b` with the `RawPath` `/a%2`, `""`, `*` or `/\x00/%00`, or whose `RawPath` is `/%zz`, `/%` or `/%62` for the `Path` `/a`, or whose `Opaque` is `%zz`
- **THEN** it returns, in that order, (`/%25zz`, `/%25`, `/%25`, `/a%20b`, `/`, `/*`, `/%00/%2500`, `/a`, `/a`, `/a`, `/`) without panicking, and a request with no URL panics as in every handler of `net/http` (`ui` `TestCanonicalPathNoPanic`)

#### Scenario: A URL read as left
- **WHEN** it gets the URL with the `Path` `/b` and the `RawPath` `/%62`, and the one with the `Path` `/a` and the `RawPath` `/%62`
- **THEN** it returns `/b` for the first, whose raw path decodes to its path, and `/a` for the second, whose raw path net/url does not take (`ui` `TestCanonicalPathNoPanic`)

#### Scenario: An exported name
- **WHEN** the exported names of package `ui` are listed
- **THEN** `CanonicalPath` is among them (`ui` `TestExportedNames`)

#### Scenario: After http.StripPrefix
- **WHEN** a handler mounted behind `http.StripPrefix("/app", ...)` is given `GET /app/about`, `/app/%61bout`, `/app/a%2Fb/c`, `/app/a%2fb/c`, `/app//a//b`, `/app/x/`, `/app/a/../b` and `/app`, each with the query `?q=%2e`, and `ui.CanonicalPath` reads the request the prefix was cut from, and the generated handler of a tree is mounted behind the same prefix
- **THEN** the stripped escaped paths are `/about`, `/%61bout`, `/a%2Fb/c`, `/a%2fb/c`, `//a//b`, `/x/`, `/a/../b` and `""`, and it returns `/about`, `/about`, `/a%2Fb/c`, `/a%2Fb/c`, `/a/b`, `/x/`, `/b` and `/`, the path of the stripped request, without the prefix; where the tree answers 307 its `Location` is that path followed by the query as written, and where it does not, the path is the stripped escaped path itself (`ui` `TestCanonicalPathAfterStripPrefix`)

### Requirement: Rules redirects to the canonical path
`ui.Rules` SHALL answer with a 307 redirect exactly when the request's path
is not empty and `ui.CanonicalPath(r)` differs from the escaped path, to that
canonical path plus the query, before any rule or handler sees the request. A
request without a path SHALL reach the handler it wraps untouched.

#### Scenario: A path in another spelling
- **WHEN** `ui.Rules` wraps a handler that never redirects and gets each request of "The canonical path is exported" whose canonical path differs from its escaped path, with the query `?q=%2e`
- **THEN** it answers 307 with `Location` the canonical path followed by `?q=%2e`, and a request without a path gets none (`ui` `TestCanonicalPath`, handler `ui.Rules`)

#### Scenario: A path in its canonical spelling
- **WHEN** it gets a request whose path is in its canonical spelling, or the request target `*`
- **THEN** it does not answer with a 307 to another path (`ui` `TestCanonicalPath`, handler `ui.Rules`)

#### Scenario: A request without a path
- **WHEN** `CONNECT example.com:443`, or an absolute-form `GET` or `HEAD` of `http://example.com`, reaches `ui.Rules`
- **THEN** it is handed on, with no 307 (`ui` `TestCanonicalPath`, handler `ui.Rules`)

### Requirement: The tree is the fallback of a raw-path router
A router of the application's own that matches the raw path SHALL be able to
use the route tree as its fallback by `Serves(r)` and by `ui.CanonicalPath(r)`
of the request as received. A request for which `Serves(r)` is true SHALL go to
the tree. A `GET` or `HEAD` in its canonical spelling that the other handler
does not own SHALL go to the tree, which answers its error page behind its
middleware. Every other request SHALL go to the other handler, so that the
tree's redirect never answers for another spelling of the other handler's
path. A spelling under the other handler's prefix whose canonical form is a
path of the tree SHALL get the tree's redirect to that path.

#### Scenario: A path of the tree
- **WHEN** the other handler owns `/reports` and its subtree, and `GET /books`, `GET /books/7` for a book that does not exist and `GET /_templstack/pages.js` are requested
- **THEN** the tree answers 200 with its page, 404 with its error page, and 200 with the browser file (`examples/routing` `TestLegacy`)

#### Scenario: Another spelling of a path of the tree
- **WHEN** `GET /%62ooks` and `GET /reports/../books` are requested
- **THEN** the tree answers each with a 307 to `/books`, the second although it starts under the other handler's prefix (`TestLegacy`)

#### Scenario: The other handler's own paths
- **WHEN** `GET /reports`, `GET /reports/2024`, `GET /%72eports/2024`, `GET /reports/./2024`, `GET //reports/x` and `POST /%72eports/x` are requested
- **THEN** the other handler answers each, getting the request as sent (`TestLegacy`)

#### Scenario: A path neither has
- **WHEN** `GET /nowhere`, `HEAD /nowhere` and `GET /reports%2Fx`, which the other handler's raw-path router does not own, are requested
- **THEN** the tree answers 404 with its error page, with no body for `HEAD` (`TestLegacy`)

#### Scenario: A request the tree does not take
- **WHEN** `POST /nowhere` and `GET /nowhere/../x` are requested
- **THEN** the other handler answers both: the first is no `GET` or `HEAD`, the second is not in its canonical spelling (`TestLegacy`)

#### Scenario: An absolute-form request line without a path
- **WHEN** `GET http://localhost` is requested
- **THEN** the tree answers 307 to `/`, the canonical form of the empty path, which is the tree's page (`TestLegacy`)

### Requirement: A mark that would mark nothing is an error
A `//templstack:` comment with white space between the colon and its word
SHALL be an error of generation at the comment, for every mark: gofmt takes
such a line for a comment and rewrites it as one.

A comment that is no directive but reads as a middleware mark (white space
after its slashes or around its colon, or a block comment) SHALL be an error
wherever it stands, with no word after `middleware` or one word, `publiccode`
or a slip of it. So SHALL one that reads as an attach mark above the package
clause, with no word after `attach`, one word, or import paths only (words
that each hold a `/`). Longer text SHALL stay a comment.

The generator SHALL hold the same in every package with templates, of a route
tree or not: the white space after the colon for every word, and a near
spelling of the marks it reads, `middleware` anywhere, `attach` above the
package clause, `server` there or in the doc comment of a function or
template, `static` among a template's nodes, `page`, `layout` and `error` in a
doc comment, with at most one word after it, or only import paths for `attach`
and only `root`, `bare`, `ssr=false` or `csr=false` for `page`. For `server`,
and for `static` right before an `if`, `for` or `switch`, whatever follows the
word SHALL count, since they take a reason. It SHALL say of a comment what the
route tree says, in the same words.

#### Scenario: White space after the colon
- **WHEN** a guard is marked `//templstack: middleware`, or a root carries `//templstack: attach PATH` above its package clause
- **THEN** generation fails at the comment with one error that says to write the mark without the space (`internal/routes` `TestMiddlewareMarkWithSpace`)

#### Scenario: A middleware mark written as a comment
- **WHEN** a file holds `// templstack:middleware`, `// templstack : middleware publiccode`, `/* templstack:middleware */` or `// templstack:middleware publicode`, in a doc comment, above a blank line or above a variable
- **THEN** generation fails at the comment with one error that says the directory would be served without the middleware (`internal/routes` `TestMiddlewareMarkWithSpace`)

#### Scenario: An attach mark written as a comment
- **WHEN** `// templstack:attach PATH` stands above a package clause, followed by a line of prose that starts with the same words
- **THEN** generation fails at the first line alone, saying its packages would not be attached (`internal/routes` `TestErrors`, `testdata/errors/attach`)

#### Scenario: Prose
- **WHEN** a comment reads `// templstack:middleware runs before every page`, `// templstack:error is heard on the document` or `// The mark is templstack:middleware, see below.`
- **THEN** generation succeeds (`internal/routes` `TestMiddlewareMarkWithSpace`)

#### Scenario: Outside a route tree
- **WHEN** a package of no tree holds `//templstack: server` above a component, `// templstack:server` as gofmt leaves it, above the component or the package clause, or a misspelled `static` among nodes
- **THEN** generation of the package fails at the comment, and longer prose that names the mark does not (`internal/templgen` `TestMisspelledMarksOutsideATree`)

#### Scenario: The generator's own marks
- **WHEN** a near spelling of `server`, `page`, `layout`, `error` or `static` stands at or outside its place, with or without more words
- **THEN** it is refused at its place alone (`internal/templgen` `TestNearSpellingsOfTheGeneratorsMarks`)

#### Scenario: The same words as the route tree
- **WHEN** every spelling of the marks is read by both
- **THEN** both give the same message or none, but for the near spellings of marks only the generator refuses (`internal/templgen` `TestMarkSpellingAsTheRouteTree`)

#### Scenario: A page or a server mark with white space
- **WHEN** a template is marked `//templstack: page` or `//templstack: server`
- **THEN** generation fails rather than taking it for the mark or passing it over (`internal/templgen` `TestPageDirectiveSpelling`, `TestServerDirectiveSpelling`, `TestDirectivesAsTheRouteTreeReadsThem`)

#### Scenario: A mark that takes a reason
- **WHEN** a near spelling of `server` above a component or a package clause, or of `static` right before a block, is followed by a reason in several words
- **THEN** it is refused, and a longer word, a line of prose that holds the mark, or `static` with a reason away from a block is not (`internal/templgen` `TestNearSpellingsOfTheGeneratorsMarks`, `TestMisspelledMarksOutsideATree`, `TestStaticMarkSpellings`)

### Requirement: A hand-written file at a name the generator writes is refused
The generator owns a name where it writes the file: `routes_templstack.go` in
a tree's root, `links_templstack.go` in the links package, and
`styles_templstack.css` and `styles_templstack.go` in a root with
`styles/app.css`. Elsewhere a file of that name that is not empty is the
application's. At such a place a regular file that is not empty and does not
start with the generator's header, its line break not counted, or that cannot
be read, and a directory, SHALL be refused with an error that names it before
the package is generated, and nothing of its route tree SHALL be written.

An empty file at any of these names, or at `forms_templstack.go`, SHALL NOT be
read as Go, and the run SHALL write over it where it writes that file, and
SHALL remove it where it writes none. The generator SHALL pass over a file at
such a name only when it has the generator's header or is empty; otherwise it
SHALL read it as any Go file, its marks included. A generated file whose line
breaks are CR LF SHALL count as the generator's: it is written again, and
removed when it is stale. A named pipe or a device there SHALL be replaced by
the generated file (templ-integration, "Only a regular file is read at a
generated file's name"). A file the generator rewrites SHALL keep the mode of
a regular file standing at the name itself; a link there SHALL NOT pass a mode
on.

#### Scenario: A hand-written file
- **WHEN** a file without the header stands at one of the four names where the generator writes it
- **THEN** the run exits 1 with `NAME:1:1: the generator writes NAME here: rename this file`, the file is unchanged and nothing of the tree is written (`cmd/templstack` `TestHandWrittenNotOverwritten`)

#### Scenario: A file that cannot be read
- **WHEN** `routes_templstack.go` has mode 000
- **THEN** the run exits 1 saying it cannot read the file, which is neither replaced nor changed, and nothing is written (`cmd/templstack` `TestUnreadableNotOverwritten`)

#### Scenario: A directory
- **WHEN** a directory stands at `routes_templstack.go` or `styles_templstack.css`
- **THEN** the run exits 1 with `the generator writes NAME here, where a directory stands: rename or remove it` and no file of the tree is written (`cmd/templstack` `TestDirectoryAtGeneratedNameRefused`)

#### Scenario: An empty file
- **WHEN** `routes_templstack.go` and `styles_templstack.css` are empty
- **THEN** both are generated (`cmd/templstack` `TestEmptyFileAtGeneratedNameWritten`)

#### Scenario: CR LF line breaks
- **WHEN** a checkout turned the line breaks of the generated files into CR LF
- **THEN** they are still the generator's and are written again (`cmd/templstack` `TestGeneratedWithCRLFWrittenAgain`)

#### Scenario: A link to a device
- **WHEN** `routes_templstack.go` is a link to `/dev/null`
- **THEN** it is replaced by a regular file with the mode of a new one (`cmd/templstack` `TestLinkedGeneratedFileModeNotKept`)

#### Scenario: Empty or CR LF files of a tree
- **WHEN** the route handler, the links file, a package's forms file and a `_templ.go` file are empty or have CR LF line breaks
- **THEN** the next run takes none for hand-written Go and writes each as it was (`internal/templgen` `TestOwnFilesWithCRLFOrEmpty`, `TestHeaderWithoutLineBreak`)

#### Scenario: Empty files where none is written
- **WHEN** empty files stand at `styles_templstack.go` and, in a package of components, at `links_templstack.go` and `routes_templstack.go`
- **THEN** generation succeeds (`internal/templgen` `TestEmptyOwnFilesNotRead`)

#### Scenario: A stale file with CR LF
- **WHEN** a tree no longer has its root template or links directive and the generated files have CR LF line breaks
- **THEN** they are removed, and a hand-written file of one of those names stays (`cmd/templstack` `TestStaleWithCRLFRemoved`)

#### Scenario: A hand-written file at the route handler's name below a root
- **WHEN** `admin/routes_templstack.go` marks a guard, hand-written, with the header, empty, or behind a build tag
- **THEN** the handler calls the guard of the hand-written one and of neither the generated nor the empty one, and the tagged one is an error (`internal/templgen` `TestHandWrittenFileAtTheHandlersName`)

#### Scenario: Empty files at every name, in every directory
- **WHEN** an empty file stands at each generated name in the root, a package of components, the links package, a plain package and its importer, and the command runs
- **THEN** the run succeeds, each file it writes is as before and no other of the empty files is left (`cmd/templstack` `TestEmptyFilesStopNoRun`)

### Requirement: Every failure answer is no-store
Every answer with a status from 400 to 599 that the framework writes SHALL
carry exactly one `Cache-Control` line, `no-store`, whatever a middleware of
the chain or a handler around the framework's set, with a cookie or without,
and SHALL carry no cache field a CDN obeys in place of `Cache-Control`:
`Surrogate-Control`, `Edge-Control`, and `CDN-Cache-Control` and every other
name ending `-Cache-Control`, whatever the case of the name. These are the
framework's failures: the plain answer of a status; an error page; the page of
`ui.NotFound`; the 422 of field errors, the page and the JSON; a refused
request, body or destination; the 405 of a method an address does not take; the
503 of an ended context; what `net/http`'s `ServeContent` refuses of a file, a
runtime module, a `ui.Files` file or the service worker (a 412, a 416 or a
500), gzip-compressed or not; `ui.ErrorPage`, for a request the framework does not
serve too; and what is refused before any chain runs, by `ui.Hosts` and a
redirect rule of `ui.Rules` too. A failure whose request read the session or
that carries a flash SHALL be `no-store`, not `private, no-store`. A page's
`private, no-cache` default is for a success: a failure does not carry it.

The `Cache-Control` of a success (2xx), a redirect or other 3xx, a 304, and of
a failure a middleware or an application's handler answers itself in a request
the framework answered no failure, SHALL stay as set. A failure a middleware
writes in place of one the framework wrote for the same request, under any
status from 400 to 599, SHALL be `no-store` too; a success it writes in its
place keeps what was set. `Expires`, `Vary` and every other header SHALL stay
as set, and a header rule of `ui.Rules`, which can set no cache field, SHALL
add its headers to a failure as to any answer.

The rule SHALL hold as the header leaves the framework's writer of the request,
not only when the framework writes the failure: a middleware's own writer may
set a `Cache-Control` as the header leaves, or hold a header of its own and
copy it over the chain's after the framework wrote, as `http.TimeoutHandler`
does, and undoes nothing. A request the framework does not serve has no such
writer: its header is set as the failure is written. A writer a middleware
puts between may therefore still read the chain's headers on a failure.

Two limits. A wrapper outside the framework's handler that replaces a failure
of the framework with an answer of its own gets the header map the framework
already changed, and sets its cache headers itself. The bare 400 that
`net/http`'s `ServeMux`, in a generated handler, gives the request target `*`
is not the framework's answer: it keeps what was set.

#### Scenario: A failing page behind a public chain
- **WHEN** a chain sets `Cache-Control: public, max-age=60`, `CDN-Cache-Control` and `Expires`, with no cookie, `ui.SetCookie`, a kept `ui.SetCookie`, `http.SetCookie` or `ui.EndSession`, and the page answers 500, `ui.Fail(403)` or is not found, with and without an error page, or a guard calls `ui.ErrorPage(w, r, 403)`, under `Accept: text/html` and `application/json`
- **THEN** every answer carries `Cache-Control: no-store` alone, no `CDN-Cache-Control`, and `Expires` (`ui` `TestFailureNeverStored`)

#### Scenario: A status a function chose
- **WHEN** a procedure, a shard, a stream and a form's function behind such a chain call `cx.Fail(409)` or render `ui.Fail(409)`
- **THEN** each 409 is `no-store` without the CDN field (`ui` `TestEndpointFailureNeverStored`)

#### Scenario: A refused request of an endpoint
- **WHEN** a procedure, shard, resource or stream request behind a public chain fails with a panic, a refused body, a body too large, a refused destination, refused events, a status outside the range or a refused attach
- **THEN** each answer is `no-store`, with a cookie and without (`ui` `TestRefusedCallNeverStored`)

#### Scenario: A refused form
- **WHEN** a submission or an upload hook behind a public chain is answered 422 (the page and the JSON), 500, 414, 415, 400, 413 or 404
- **THEN** each answer is `no-store`, with a cookie and without (`ui` `TestRefusedFormNeverStored`)

#### Scenario: A refused GET and a lost request context
- **WHEN** a page behind a public chain redirects to a destination too long or refused, a middleware hands the request on twice, or one hands it on with a context not derived from its own
- **THEN** the 414 and each 500 are `no-store` (`ui` `TestRefusedGetNeverStored`)

#### Scenario: Refused before any chain
- **WHEN** a handler around the framework's sets `Cache-Control: public, max-age=60` and `CDN-Cache-Control` and the framework refuses an unknown name, another site, a request that is not the runtime's, another build, a body that is no JSON, a `GET` of an endpoint, a name of no file, a form of no name or of another content type, a host `ui.Hosts` does not admit, or a redirect rule's destination that is too long
- **THEN** each answer is `no-store` without the CDN field (`ui` `TestRefusalBeforeTheChainNeverStored`)

#### Scenario: The generated handler's own refusals
- **WHEN** a handler around a tree sets `Cache-Control: private, max-age=5` before the 405 of a listed endpoint, of a page and of an endpoint of every method, and before the plain 404 of a path that names nothing, of a bad value and of a guard's refusal
- **THEN** each carries `no-store` alone, and each 405 its `Allow` (`internal/routes/handlertest` `TestErrorAnswersAreNeverStored`)

#### Scenario: Every line and every CDN field
- **WHEN** a chain sets no `Cache-Control`, a public one, `private, max-age=60`, `Private, No-Store`, two lines with `No-Store` among them or `must-understand, no-store, max-age=60`, beside `CDN-Cache-Control`, also in lower case, `Cloudflare-CDN-Cache-Control`, `Surrogate-Control`, `Edge-Control` and `Expires`, before a 404 error page
- **THEN** the answer carries the one line `no-store`, none of the CDN fields, `Expires`, and `Vary` naming `Accept` (`ui` `TestFailureForEveryCache`)

#### Scenario: The header as it leaves
- **WHEN** a middleware's writer sets `Cache-Control: public, max-age=60` as the header of a `ui.Fail(403)` leaves, or writes it under 410, or the chain is `http.TimeoutHandler` behind a public chain, or a middleware answers its own 403 in place of the failure
- **THEN** each answer is `no-store` (`ui` `TestFailureNeverStoredAsTheHeaderLeaves`)

#### Scenario: A success written in place of a failure
- **WHEN** a middleware's writer sends the failure under 200 setting `public, max-age=60`, or the middleware records the failure and answers 200 itself
- **THEN** the answer keeps `public, max-age=60` (`ui` `TestFailureNeverStoredAsTheHeaderLeaves`, `TestOwnAnswerKeepsItsCache`)

#### Scenario: What keeps its own
- **WHEN** a public chain, with and without a cookie, stands before a page that renders and before a middleware that answers 403 itself
- **THEN** both keep `public, max-age=60`, while the page of `ui.NotFound` behind the same chain is `no-store` (`ui` `TestOwnAnswerKeepsItsCache`)

#### Scenario: Redirects of a route handler
- **WHEN** a chain sets `Cache-Control: public, max-age=60` and the route handler then answers the mux's 405, the mux's 307, the 308 to the other form of an address, or the 405 of a page's `POST`
- **THEN** the two 405 are `no-store` without the CDN field, and the 307 and the 308 keep both (`ui` `TestRouteAnswerCache`)

#### Scenario: A request the framework does not serve
- **WHEN** a middleware around the handler sets `public, max-age=60` and calls `ui.ErrorPage(w, r, 403)`, with and without a cookie of its own
- **THEN** the 403 is `no-store` (`ui` `TestUnservedErrorPageNeverStored`)

#### Scenario: A file's refused precondition or range
- **WHEN** a handler around a runtime module, a `ui.Files` file held in memory, a streamed one and the service worker sets `Cache-Control: public, max-age=60` and `CDN-Cache-Control`, and each is asked with `If-Match` of another ETag and a range past its end, with and without `Accept-Encoding: gzip`
- **THEN** each 412 and 416 carries `Cache-Control: no-store` alone and no `CDN-Cache-Control` (`ui` `TestFileFailureNeverStored`)

#### Scenario: A file sent keeps its headers
- **WHEN** the same files are asked whole, with `Range: bytes=0-3` and with their ETag in `If-None-Match`
- **THEN** each 200, 206 and 304 keeps the file's `Cache-Control` and the handler's `CDN-Cache-Control` (`ui` `TestFileFailureNeverStored`)

#### Scenario: A guarded module's refused precondition
- **WHEN** a view's chain hands the request on with a writer that sets `Cache-Control: public, max-age=60` as the header leaves, and the module is asked with `If-Match` of another ETag
- **THEN** the 412 carries `Cache-Control: no-store` alone (`ui` `TestGuardedFileFailureNeverStored`)

#### Scenario: A header rule on a failing path
- **WHEN** a header rule sets `X-Robots-Tag` on a path whose page fails behind a public chain
- **THEN** the 500 is `no-store` and carries `X-Robots-Tag` (`ui` `TestFailureBehindAPathRuleNeverStored`)
