# Spec Delta

## Purpose

Derives an application's URLs from its files and directories, and generates
the HTTP handler that serves its pages inside their layouts.

## ADDED Requirements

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
plus the file name without its extension. Underscores in file and directory
names SHALL become hyphens in the URL.

#### Scenario: Index page
- **WHEN** `posts/index.templ` holds a page
- **THEN** `GET /posts` renders it

#### Scenario: Underscore
- **WHEN** `release_notes.templ` in the root holds a page
- **THEN** its URL is `/release-notes`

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
A parameter of a page SHALL be a path parameter, of type `string` or `int`.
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
package. It SHALL serve every page for `GET` and `HEAD`, answer other methods
on a page's URL with 405, serve the framework's browser files, and answer any
other path with 404. Two pages with the same URL SHALL be an error at
generation.

#### Scenario: Whole application
- **WHEN** a program serves `Handler()`
- **THEN** every page of the tree and the browser runtime are reachable without further setup

#### Scenario: Wrong method
- **WHEN** `POST /about` is requested and `/about` is a page
- **THEN** the response is 405

#### Scenario: Wrong method and wrong value type
- **WHEN** `POST /posts/abc` is requested and `/posts/{id}` is a page with an `int` parameter
- **THEN** the response is 405

#### Scenario: Wrong method on no page
- **WHEN** `POST /nothing-here` is requested and no page has that URL
- **THEN** the response is 404

#### Scenario: Conflict
- **WHEN** `posts.templ` in the root and `posts/index.templ` both hold a page
- **THEN** generation fails and names both files

### Requirement: Clean paths first
A request whose path is not clean (a `.` or `..` element, repeated slashes,
or no leading slash) SHALL be redirected with status 307, before any page or
browser file is considered and whatever the method. The target SHALL be the
cleaned path, keeping a trailing slash, plus the query only: never another
scheme or host, whatever the request line said.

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

### Requirement: Browser files outside the page routes
The framework's path prefix (`/_templstack/`) SHALL be served by the browser files
handler before page routes are considered, and so SHALL the prefix without
its trailing slash. No page SHALL receive a path under that prefix, also not
a page whose first segment is a parameter.

#### Scenario: Prefix beside a root parameter page
- **WHEN** the root holds a page with a file parameter and `GET /_templstack` is requested
- **THEN** the browser files handler answers and the page is not rendered

### Requirement: Route packages do not import the root
A route package below the root SHALL NOT import the root package, because the
root package imports every route package for its handler. Such an import
SHALL be an error at the import.

#### Scenario: Import of the root
- **WHEN** `posts/post.templ` imports the root package
- **THEN** generation fails with an error at that import

### Requirement: Reserved names in the root package
The root package SHALL NOT declare at package level the names `Handler`,
`http`, `strconv`, `strings`, `path`, `url`, or a name starting with
`templstack`, since the generated handler file declares or imports them. Such a declaration SHALL
be an error at its name.

#### Scenario: Own helper named like generated code
- **WHEN** the root package declares `func templstackHelper()`
- **THEN** generation fails with an error at `templstackHelper`

#### Scenario: Own Handler
- **WHEN** the root package declares `var Handler http.Handler`
- **THEN** generation fails with an error at `Handler`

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
A `//templstack:page`, `//templstack:layout` or `//templstack:notfound` directive SHALL sit
directly above the function declaration, with no blank line between. A
detached directive SHALL be an error at the directive.

#### Scenario: Blank line in a Go file
- **WHEN** `about.go` holds `//templstack:page`, a blank line, then `func About() templ.Component`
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

### Requirement: Not-found page
A templ component in the root package marked `//templstack:notfound`, taking no
parameters, SHALL be rendered inside the root layout with status 404 for
every path that matches no page, including a parameter of the wrong type.
Without it the response SHALL be a plain 404.

#### Scenario: Custom page
- **WHEN** a not-found page exists and `GET /nothing-here` is requested
- **THEN** the response has status 404 and the page inside the root layout

#### Scenario: No custom page
- **WHEN** no component is marked `//templstack:notfound` and `GET /nothing-here` is requested
- **THEN** the response is a plain 404

### Requirement: Route errors point into the source
Every route error SHALL be reported as `file:line:column: message`, with the
position in the `.templ` file for a component written in templ and in the
`.go` file otherwise.

#### Scenario: Directive in a templ file
- **WHEN** `about.templ` marks a component `//templstack:page` that takes a parameter of type `bool`
- **THEN** the error names `about.templ` and the line of the component

### Requirement: Page list for client navigation
The generated route handler SHALL register the tree's page patterns with
`ui.RegisterPages` at program start, once however often `Handler()` is
called: literal segments, `{}` for a parameter segment, `/` for the root.
Lists of several trees SHALL be merged. The not-found page SHALL NOT be in
the list. The framework SHALL serve the list as `/_templstack/pages.js`, or `null`
when nothing was registered. What the browser does with it: `client-navigation`.

#### Scenario: Patterns of a tree
- **WHEN** a tree has the pages `/`, `/about` and `/posts/{id}` and a not-found page
- **THEN** `/_templstack/pages.js` exports `/`, `/about` and `/posts/{}`, and nothing for the not-found page

#### Scenario: Handler called twice
- **WHEN** a program calls `Handler()` twice
- **THEN** each pattern is in the list once

#### Scenario: Handler never called
- **WHEN** a program links a route package but never calls `Handler()`
- **THEN** the list still holds that tree's patterns, since they are registered at program start

#### Scenario: Two trees
- **WHEN** a program serves the handlers of two route trees
- **THEN** the list holds the patterns of both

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
