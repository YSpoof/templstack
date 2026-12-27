## ADDED Requirements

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
`styles/app.css`. Elsewhere the name is the application's. At such a place a
regular file that is not empty and does not start with the generator's header,
its line break not counted, or that cannot be read, and a directory, SHALL be
refused with an error that names it before the package is generated, and
nothing of its route tree SHALL be written.

An empty file at any of these names, or at `forms_templstack.go`, SHALL NOT be
read as Go, and the run SHALL write over it where it writes that file. The
generator SHALL pass over a file at such a name only when it has the
generator's header or is empty; otherwise it SHALL read it as any Go file, its
marks included. A generated file whose line breaks are CR LF SHALL count as
the generator's: it is written again, and removed when it is stale. A named
pipe or a device there SHALL be replaced by the generated file
(templ-integration, "Only a regular file is read at a generated file's name").
A file the generator rewrites SHALL keep the mode of a regular file standing
at the name itself; a link there SHALL NOT pass a mode on.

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

## MODIFIED Requirements

### Requirement: A refused name answers as an unknown name
A plain 404 the framework answers SHALL be `http.NotFound`'s, status, body
(`404 page not found`) and headers: for a name nothing declares, a name a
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
- **THEN** the answer is byte for byte `http.NotFound`'s (`ui` `TestRefusedNameAnswersAsUnknown`, `TestAnswerFailureNotFound`)

#### Scenario: A resource fails with 404
- **WHEN** a resource's function fails with `cx.Fail(404)` for one set
- **THEN** the request answers 200 with `[404]` for that set, which only a visitor its guard let through sees (`docs/security.md`)

#### Scenario: A guard hides a module
- **WHEN** a code module, a view module, and a view module in development mode are refused by their guard with `ui.ErrorPage(w, r, 404)`, and a name no module has is requested, with `GET`, `HEAD`, `POST`, `PUT`, `DELETE`, `OPTIONS` and `PATCH`
- **THEN** the two answers have the same 404 status, body and headers for each method, none carries `X-Templstack-Page`, `ETag`, `Vary` or `Content-Encoding`, and for a method other than `GET` and `HEAD` so does the module its guard would hand on (`ui` `TestAlikePairsCarryTheBuildHeaderAlike`)

#### Scenario: A guard that answers a bare 404
- **WHEN** a guard refuses a code module with `http.NotFound`
- **THEN** its answer has the unknown name's status, body and headers, `Cache-Control: no-store` included, for `GET` and `HEAD`, and so it is for a view module (`ui` `TestModuleRefusedWithHTTPNotFoundAnswersAsUnknown`)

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

### Requirement: Link values escaped and checked
A link function SHALL return the component package's `SafeURL` holding a path
that starts with `/`, every segment escaped as a URL path segment. It SHALL
panic, naming the function and the parameter, for a value the page's handler
refuses: a `string` or rest value that is empty, `.` or `..`, or holds `/`,
`\` or a NUL byte; a named type whose `MarshalText` fails or gives an empty
text, `.`, `..` or `/`, or a text its `UnmarshalText` refuses. A `string` or
rest value that is not valid UTF-8 SHALL NOT panic: the link escapes it byte
by byte, and its address names no page. Its doc comment SHALL say so. The
message of a panic for a `string` or rest value SHALL show the value escaped
as a path segment and say so, `UsersUserLikes: parameter user is "a%2Fb"
(escaped), which names no page: a value may not be empty, . or .., or hold /,
\ or a NUL byte`, and that of a path a more specific route or the framework's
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
- **WHEN** a link of an optional `string` parameter is given `"\xff"`
- **THEN** it returns `/docs/%FF`, which answers 404 (`internal/routes/handlertest` `TestLinkOfInvalidUTF8`)
