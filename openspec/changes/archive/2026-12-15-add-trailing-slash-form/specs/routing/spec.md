## MODIFIED Requirements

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

## ADDED Requirements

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

### Requirement: One redirect for spelling and form
The form step SHALL apply to the canonical spelling, so a request gets one
redirect to the final address: 307 when the spelling changed, with or
without a form change, 308 when only the form changed. A path holding an
encoded slash or an encoded dot segment SHALL never be redirected by the
form step. A `GET` or `HEAD` of the runtime's navigation in place SHALL get
the framework's redirect answer to the same address.

#### Scenario: Wrong spelling and wrong form
- **WHEN** `GET /%61bout` is sent to a slash tree with the page `/about`
- **THEN** the response is one 307 redirect to `/about/`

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
