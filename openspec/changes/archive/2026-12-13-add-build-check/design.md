# Design

## Context

`ui/build.go` computes BUILD, 24 hexadecimal digits of a SHA-256 over the
runtime's modules, `exprs.js` and `pages.js`. A page announces it on its
script element (`data-templstack-build`) and in `X-Templstack-Page`; the
navigation shows a fetched page in place only when the header names the
runtime's build, and otherwise loads the destination as a document
(`loadDocument` in `browser/navigatePage.js`). Procedure calls, stream reads
and shard requests go through `post` (`browser/wire.js`) with
`X-Templstack-Request: 1` and are checked by `checkPost` (`ui/endpoint.go`)
before any decoding; they carry no build. `boot` (`browser/runtime.js`)
already wraps the fetch it gives `start`, to forget navigation's fetched
pages, and gives deferred loads and polls the unwrapped one (`loadFetch`).

Status: decided as recommended by this design (main agent); the open
question at the end is answered by the build of decision 6.

## Goals / Non-Goals

**Goals:** a request of a page rendered by another build is never served;
the page reloads once; no loop; one rule for every request the runtime makes.

**Non-Goals:** keeping unsaved input across the reload; a build per page or
per component; checking requests the application makes itself.

## Decisions

### 1. The request carries the page's build

`boot` reads the page's build (`readBuild`, the one navigation uses) and
wraps the fetch of every runtime request: a request whose headers hold
`X-Templstack-Request: 1` gets `X-Templstack-Page: BUILD`. The wrapper lives
in `browser/stale.js`; `boot` puts it under both fetches it hands to `start`
(the one that forgets fetched pages and `loadFetch`), so calls, stream reads,
shard requests, deferred and lazy loads and polls carry it, and so will a
form post the runtime makes once it goes through the same fetch. `post`
(`wire.js`) does not change but for its comment: the header belongs to the
page, and `post` does not know the page. Reason for the same header name as
the page answer: one name means "the build of this page" in both directions,
already in the protocol table. A page without a build sends none.

### 2. The server answers another build with 412

`checkPost` calls `refuseStale` (`ui/stale.go`) after the request checks
(header, site, origin) and before the media type: a request whose
`X-Templstack-Page` names another build than `currentBuild()` is answered
`412 Precondition Failed`, `X-Templstack-Page: CURRENT`, `Cache-Control:
no-store`, a plain body, and nothing is decoded or run; middleware does not
see it. A request without the header is served as before: curl, the tests'
own requests, and pages rendered before this change. Reasons: 412 says "the
precondition you sent no longer holds", is not a status applications choose
with `Fail` in this framework's examples, and is never a render. Rejected:
409 (an application's conflict, used by `cx.Fail` in the example), a 204
redirect to the page (the server does not know the page's address), a 200
with a marker (would look like a success to every older reader).

The rule is written for every request the runtime makes with
`X-Templstack-Request: 1`: any handler of such requests calls `refuseStale`
first, as `checkPost` does for calls, streams and shard requests.

### 3. The runtime reloads once

On a response with status 412 whose `X-Templstack-Page` differs from the
page's build, the wrapper reloads the document (`location.reload()`), and
the request's promise never settles: the handler waiting on the call does
not continue with a zero value, `x.Failed()` shows no text, `x.Pending()`
stays true until the page goes, a stream reads nothing more, a shard keeps
its content. Loop stop: before reloading, the wrapper records the time in
`sessionStorage` (`templstack.staleReloads`, the times of the tab's recent
reloads); a third reload within 60 seconds, whatever the builds, is not made:
the reloads do not help (the old page came back from a cache, or a load
balancer alternates servers of two builds during a rolling deploy, review
finding). It is reported once in the console and the response is handed on,
so the request fails, as every stale request does: `x.Failed()` reads
`stale page` (calls, streams, shards and forms alike). Remembering only the
last server build would loop between two builds, and would block the reload
of an older page restored from the back-forward cache. Without
`sessionStorage` the wrapper does not reload: it reports and hands the
response on (fail closed against a loop).

One decision per page: the first stale answer starts the reload (or the
loop stop refuses it); every stale answer, of requests in flight together and
of those sent after the reload began, awaits that decision: pending for ever
when the page goes, failed when it stays (review finding).

### 4. One meaning of "this page is stale", and the leave guard

Two cases, one rule, "load a document of the current build": a page fetched
by the navigation names another build, so the destination is loaded as a
document; a request of the page is refused as stale, so the page itself is
loaded again. Both go through the navigation's document-load helper
(`loadDocument` in `browser/navigatePage.js`): the navigation's interface
has `reload({ ask })` (`reloadPage` in `browser/expr.js`), which asks the
leave guard unless `ask` is false, then calls the helper with a real reload
(`location.reload()`, so a page the application made cacheable is fetched
again; a `location.replace` of the address would come back from the HTTP
cache, and with a fragment would skip the guard), and returns whether the
page goes. So a true leave guard (`ConfirmLeave`) asks once, with its own
question, and the helper suspends it so the browser does not ask a second
time in `beforeunload`. Before the navigation is installed, or without it,
the browser's own reload runs, and the browser asks once. A reload that
started but leaves the page there for ten seconds (the visitor stopped the
load) counts as kept: the waiting requests fail as stale instead of hanging.
The development reload after a rebuild uses the same `reload` without asking
(a rebuild always reloads), so a stale request racing it meets one reload,
not the guard's question and the browser's dialog.

When the visitor keeps the page at the guard's question, the stale page
stays: the request that met the 412 fails, and so does every later request
of the page, without asking again; `x.Failed()` reads `stale page` (pinned in
`browser/testdata/protocol.json`, `stale.failed`), distinct from
`status 412`, which an application may choose with `cx.Fail`. The visitor
saves what they typed elsewhere and reloads. A reload loses unsaved input in
fields that no guard covers; the documentation says so.

### 5. Deferred loads and polls

They go through `loadFetch`, which `boot` wraps the same way: a poll of an
open tab after a deploy reloads the page once, which is what makes a polled
dashboard pick up the new build.

### 6. A build that covers the program

The build hashed only what the browser loads, so a deploy that changes Go
code alone (the order of `State` calls, a procedure's arguments) kept it.
Candidates:

- A hash of the generated `*_templ.go` sources, written by the generator
  into the generated routes file or each generated file's `init`: costs a
  generator change and one registration per file; misses hand-written Go
  that numbers identities (components written with `templ.ComponentFunc`,
  helpers calling `rx.State`), procedures, and every package without
  generated code.
- `debug.ReadBuildInfo`'s VCS revision: free, but absent without VCS
  stamping (`go run`, tests, `-buildvcs=false`) and blind to uncommitted
  changes.
- A SHA-256 of the running executable (`os.Executable`), read once when the
  build is first computed: covers every change of the program, whatever
  wrote it; costs one read of the binary per process (tens of megabytes,
  tens of milliseconds, lazily) and changes the build on every deploy, also
  one that changes nothing the browser sees, so open pages reload once at
  their next request and their next in-place navigation loads a document.

Decided: the executable's digest (`programDigest` in `ui/build.go`, joined
into `currentBuild`). It is hashed in the background from the start of the
process, so the first requests do not wait for a read of tens of megabytes,
and from the running image where the platform has one (`/proc/self/exe` on
Linux): `os.Executable` names the path, and a file replaced there before the
first page would stand in for the program that runs (review finding). If
nothing can be read, the digest is empty, the build is what it was, and a
warning says so once, through the log, not to the error hook. Restarting the
same binary keeps the build. Development mode rebuilds the binary on every
change and reloads the page anyway.

Servers behind one address must agree on the build, so they run the
byte-identical executable: binaries built separately from the same source
differ (paths without `-trimpath`, VCS stamps), and half the servers would
refuse every page of the other half. During a rollout, session affinity or
an atomic cut-over keeps a page with servers of its build; the loop stop
(decision 3) bounds what an alternating balancer can do.

### 7. Tests

Go: `refuseStale` for a call, a stream and a shard request (412, the current
build in the header, nothing run, middleware not run), a request without the
header served, the same build served; the program digest in the build.
Node: the wrapper adds the header only to runtime requests; a 412 of another
build reloads and leaves the promise pending; a second 412 for the same
server build is handed on and reported; no `sessionStorage`, no reload;
`boot` wraps both fetches. Shared table: the 412 answer in `protocol.json`'s
failures, read by both sides. Headless Chrome: a page whose build the server
changed reloads once at its next call.

## Risks / Trade-offs

- [Every deploy reloads open pages once] → The point: a page of another
  build is not safe to serve; the reload is at the next request, not at
  once.
- [Unsaved input is lost] → Documented; the leave guard asks once it covers
  this path.
- [A proxy serving old pages] → The loop stop reports once and fails the
  request.

## Migration Plan

Additive on the wire: pages without the header are served as before.

## Open Questions

None left: the wider build is decided (decision 6).
