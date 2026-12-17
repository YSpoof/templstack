# guarded-code Specification

## Purpose

Decides which translated code (event handlers, reactive expressions, the
package functions they call and the constants they read) a visitor receives:
the code of a section behind middleware reaches only the visitors that
middleware admits, and the browser loads it before it binds.

## Requirements

### Requirement: Code split by middleware group
A tree's tables SHALL be grouped by the innermost directory at or above the
table's package whose middleware guards code (its group): every middleware
but one marked `publiccode`. A package below it without middleware of its
own is in that group. Tables of no group SHALL be in `exprs.js`. The tables
of each group SHALL be one code module, served at
`/_templstack/runtime-HASH/code-ID.js`, ID the first 24 hexadecimal digits of
the SHA-256 of the group's package path.

#### Scenario: One guarded section
- **WHEN** `admin` has middleware, and the root and `admin` hold reactive expressions
- **THEN** `exprs.js` holds the root's table, and the module of `admin` holds the table of `admin` and not the root's

#### Scenario: Nested groups
- **WHEN** the root has middleware, `account` has middleware and `account/admin` has middleware
- **THEN** the root's, `account`'s and `account/admin`'s tables are in three modules, and `exprs.js` holds none of them

#### Scenario: Package below a group
- **WHEN** `admin` has middleware and `admin/users` has none of its own
- **THEN** the tables of both are in the module of `admin`

#### Scenario: Chain registered after the table
- **WHEN** a table registered before its package's chain, and `exprs.js` was served meanwhile
- **THEN** the next `exprs.js` no longer holds it, and its module does

#### Scenario: Tree without middleware
- **WHEN** no directory of a tree has middleware
- **THEN** `exprs.js` holds every table it held before, byte for byte, and no code module exists

#### Scenario: Public-code root
- **WHEN** the root's middleware is marked `publiccode` and `kit` below it has none of its own
- **THEN** `exprs.js` holds the root's and `kit`'s tables, byte for byte as without the root's middleware, and no module of the root exists

#### Scenario: Guard below a public-code root
- **WHEN** the root's middleware is marked `publiccode` and `members` has middleware
- **THEN** the module of `members` holds its table and is served through the root's middleware and that of `members`

#### Scenario: Page of a public-code root
- **WHEN** a page of a `publiccode` root that uses only the root's tables loads as a document
- **THEN** its table names no module and its head preloads none

### Requirement: Code module served behind its middleware
A request for a code module SHALL be answered only through the whole chain of
its group, from the root's middleware to the group's own. What the chain
answers without handing the request on SHALL be sent as written, a redirect
not translated. A name of no module of the handler's tree, or another tree's
module, SHALL get 404 with `Cache-Control: no-store`; a method other than GET
or HEAD 405.

#### Scenario: Refused visitor
- **WHEN** a visitor the middleware of `admin` refuses with 303 to `/signin` requests the module of `admin`
- **THEN** the answer is that 303 with its `Location`, and holds none of the module

#### Scenario: Unknown name
- **WHEN** `code-` and 24 hexadecimal digits that name no module of the tree are requested, or another tree's module
- **THEN** the answer is 404 with `Cache-Control: no-store`, the same for both

### Requirement: Caching of a code module
A code module SHALL be sent as `text/javascript` with `Cache-Control:
private, no-cache`, or with the `Cache-Control` the chain set when it holds
`no-store`, gzip-compressed when accepted, with its ETag. A 304 SHALL be
answered only after the chain handed the request on.

#### Scenario: Admitted visitor
- **WHEN** a visitor the middleware admits requests the module
- **THEN** it is sent with `Cache-Control: private, no-cache` and an ETag, after the chain ran once

#### Scenario: Revalidation of a signed-out visitor
- **WHEN** a signed-out visitor sends `If-None-Match` with the module's ETag
- **THEN** the chain's refusal is the answer, not 304

### Requirement: Code a refused visitor receives
No answer that a visitor can get without passing a group's chain (a public
page, `exprs.js`, `pages.js`, the runtime's files, the service worker and its
build module, the stylesheet, an error page) SHALL hold any of that group's
code.

#### Scenario: Constant of a guarded handler
- **WHEN** a handler of `admin` holds a string constant no other code holds, and a visitor refused by the middleware of `admin` fetches every one of those answers and the module's address
- **THEN** none of them holds the constant, and with the middleware's approval the module does

### Requirement: Service worker and code modules
The service worker's build module SHALL list no code module among its files
or integrity values, so a code module is never precached nor served from the
worker's cache.

#### Scenario: Worker of a tree with a guarded section
- **WHEN** a tree with a code module serves its worker build module
- **THEN** it names `exprs.js` and `pages.js` and no `code-` file

### Requirement: Guarded code needs its middleware
A render for a request SHALL fail as a failing component does, logging
`ui: the expressions of FILE are behind the middleware of PACKAGE, which did
not run for this request: move the component to a package outside that
middleware, or render it only behind it`, when it writes a marker of a table
whose group's chain the request has not passed. A render without a request
SHALL skip this check.

#### Scenario: Guarded component on a public page
- **WHEN** a public page renders a component of `admin` that holds a reactive expression
- **THEN** the page answers 500 and the log holds the message naming the component's file and `admin`

#### Scenario: Deeper page of the same group
- **WHEN** a page of `admin/users` renders a component of `admin`
- **THEN** the page renders

#### Scenario: Another section
- **WHEN** a page of `staff`, behind other middleware, renders a component of `admin`
- **THEN** the page answers 500

### Requirement: Middleware passed so far
A request SHALL count as having passed each middleware that handed it on, in
order from the root, also when a later middleware renders a page to refuse
it.

#### Scenario: Refusal page of a middleware
- **WHEN** the middleware of `admin`, below a root with middleware, renders a refusal page whose layout uses the root's handlers
- **THEN** the page renders; were it to use a component of `admin`, it would fail

### Requirement: Answers name the code they use
A page or shard answer SHALL name in its signal table, as member `m`, the
code modules whose tables its markers use, sorted, each once; the table SHALL
be written when only `m` is not empty. An answer that uses no module SHALL be
the same as before this change.

#### Scenario: Page of a guarded section
- **WHEN** a page of `admin`, below a root with middleware, uses tables of both
- **THEN** its table names the two modules

#### Scenario: Shard of a guarded section
- **WHEN** a shard of `admin` renders again
- **THEN** its answer's table names the module of `admin`

### Requirement: Preload of a page's code
A page answer outside a navigation in place SHALL carry in its head, after
the runtime's preload links, a `<link rel="modulepreload">` with the
render's nonce per code module its table names. These links SHALL NOT count
in the head digest.

#### Scenario: Document answer
- **WHEN** a page of `admin` is requested as a document
- **THEN** its head preloads the module of `admin`

#### Scenario: Navigation answer
- **WHEN** the same page is fetched for a navigation in place
- **THEN** its table names the module and its head has no preload link

#### Scenario: Head digest across sections
- **WHEN** a page of `admin` and a public page have the same head markup
- **THEN** their head digests are equal

### Requirement: The browser loads a section's code before it binds
The runtime SHALL load every code module an answer's table names, once per
document, before it binds any marker of that answer: at start-up beside
`exprs.js`; before the swap of a navigation in place, a prefetched page, a
traversal or a refresh of the page; before a shard answer (request, deferred
or lazy load, poll, live update, refresh) replaces content. A name other than
`code-`, 24 lowercase hexadecimal digits and `.js` SHALL make the table
malformed.

#### Scenario: First load of a guarded page
- **WHEN** a page of `admin` loads as a document
- **THEN** the module is requested once, the bindings start after it loaded

#### Scenario: Navigation into a section
- **WHEN** a visitor on a public page follows a link to a page of `admin`
- **THEN** the module is requested once before the new body is shown, and the page binds

#### Scenario: Shard answer that uses a new module
- **WHEN** a shard answer names a module the page has not loaded
- **THEN** it is loaded before the content is replaced

### Requirement: A section's code that fails to load
A code module that fails to load SHALL be remembered as failed for the
document. At start-up the page SHALL reload as for a failed `exprs.js`; a
navigation SHALL load the destination as a document; a shard answer SHALL
fail with the text `update failed`, its content unchanged. A shard answer
superseded while its modules load SHALL change nothing.

#### Scenario: Module refused during a navigation
- **WHEN** the module's request is refused while a navigation into `admin` is under way
- **THEN** the destination loads as a document

#### Scenario: Module refused for a shard answer
- **WHEN** the module a shard answer names fails to load
- **THEN** the shard's failed text is `update failed` and its content stays

### Requirement: Code request recognition
`ui.CodeRequest(r)` SHALL be true exactly for a GET or HEAD whose path is a
code module's or a page view's address as the handler serves it, a name of
no module included, by the test the handler routes with.

#### Scenario: Module address
- **WHEN** a GET or HEAD of `/_templstack/runtime-HASH/code-ID.js` is asked about
- **THEN** it is true

#### Scenario: View module address
- **WHEN** a GET or HEAD of `/_templstack/runtime-HASH/view-X.js` is asked about
- **THEN** it is true; a POST or an escaped spelling is false

#### Scenario: Other framework paths
- **WHEN** a runtime file, `exprs.js`, `pages.js`, a call, a shard, a stream, the live path, the worker, the stylesheet, a form post, or another method on a module address is asked about
- **THEN** it is false

### Requirement: What a middleware sees of a code request
A middleware SHALL see a code request with the module's path, no path
value, and the pattern the request arrived with, never a page's.

#### Scenario: Handler as the server's handler
- **WHEN** a module of `members` is requested from `Handler()` directly
- **THEN** the root's middleware sees `r.Pattern` empty, the module's path and `ui.CodeRequest` true

#### Scenario: Handler below an outer mux
- **WHEN** an outer mux routes `/` to `Handler()`
- **THEN** the middleware sees `r.Pattern` `/`
