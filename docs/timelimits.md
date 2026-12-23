# Time limits: how long the browser waits for an answer

For someone who has read `docs/server.md` (procedures). The rule: every
request the runtime sends on the page's behalf ends: with its answer;
silently when it is released, superseded or cancelled; or after its limit
with the reason `timeout`, through the same path a `network` failure takes.
A timeout is never sent again by itself (`ui/timelimit.go`,
`browser/policy.js` `withTimeLimit` and `limitTimer`).

| kind | default | `ui.TimeLimit(d)` | what the page sees past it | sent again? |
|---|---|---|---|---|
| procedure call | 30 s from its send until its answer is read whole; a call waiting in a `ui.Queue` uses none | sets it | the handler stops at `.Call()`, `Failed()` `timeout`, `templstack:error` with status 0 | never |
| shard request (`docs/shards.md`) | 30 s in total from its first send until its body is read whole and the code modules it names are loaded, its resends after a lost connection included; a `holdShard` and the swap take none | sets it | `Failed()` `timeout`, `templstack:error` with status 0, `Pending()` ends, a deferred shard's fallback stays, a polled shard polls again after the backoff of a failure | never: the next change, refresh or poll asks again |
| resource read or refresh (`docs/resources.md`) | 30 s per request, its resends included | sets it | every set of the request fails `timeout`, `Failed()` and `templstack:error` once, handlers awaiting the read reject; a request superseded meanwhile reports nothing | never |
| form submission in place (`docs/formsbrowser.md`) | without files 30 s from its send until its answer is read whole; with files 60 s without upload progress while the body is sent, then 30 s for the answer; a body whose end the browser never reports waits at most 60 s after its last progress | sets the answer's wait (the 30 s); the 60 s without progress is fixed | `Failed()` `timeout`, `templstack:error` with status 0, `Pending()` ends and the visitor can submit again | never |
| direct-upload hooks `begin`, `sign`, `complete` (`docs/directuploads.md`) | 30 s each; a part keeps its 60 s without progress | `ui.DirectUpload`'s `HookLimit` sets it | its file fails as a part that failed for good does: the field shows `could not be uploaded` as `begin` worded it, `Failed()` `""`, no `templstack:error`; the uploads begun are aborted at the server | never |
| a code module that a shard answer or start-up waits for | 30 s (`browser/code.js` `codeLimit`) | none | the shard fails `timeout`; start-up fails as for a module that failed to load; only that wait fails: the import goes on and serves later waits, a navigation's too | never |
| `cx.RefreshPage` / `ui.RefreshPage` | navigation's 30 s for the fetch and the parse (`browser/navigatePending.js` `prepareLimit`) | none | the page loads as a document, as a navigation's destination does | the document load |
| the render after a write of a render key (`docs/urlstatewrites.md`, "Writing a render key") | navigation's 30 s, for the fetch, the view and the parse | none | the written address loads as a document, or the page stays where that would lose something entered; a newer write starts a render with a limit of its own. A network that fails keeps the page. The wait for a call or a composition under way (before the request, or with its answer kept) takes none | the document load |

## The event's status and reason

A `timeout` reports status 0 whatever arrived before it: the answer did not
arrive whole. Its `reason` is `timeout` on the event of the request's own
kind; a code module's on the shard whose answer named it (`kind` `shard`).
A direct-upload hook past its limit sends no event: its file fails at the
field, as a part that failed for good. A page refresh past its limit sends
none either: it loads as a document, as when its fetch fails.

## Declaring a limit

```go
var export = ui.NewProc1("reports.export", exportFn, ui.TimeLimit(3*time.Minute))
var wait = ui.NewProc0("jobs.wait", waitFn, ui.TimeLimit(ui.NoLimit))
var report = ui.NewShard0("reports.big", Big, ui.TimeLimit(2*time.Minute))
var search = ui.NewResource1("posts.search", searchFn, ui.Debounce(300*time.Millisecond), ui.TimeLimit(10*time.Second))
var importCSV = ui.NewForm("data.import", importFn, ui.TimeLimit(5*time.Minute))
```

`ui.TimeLimit(d)` sets the limit of one declaration's requests;
`ui.TimeLimit(ui.NoLimit)` lifts it. A duration below 1 ms or above 2^31-1
ms (about 24.8 days, the longest a browser timer holds), other than
`ui.NoLimit`, panics at declaration, naming its kind (`ui: form "x": ...`),
and so does a second `ui.TimeLimit` in one declaration. `ui.NoLimit` is an
untyped -1: `ui.TimeLimit(-1 * time.Nanosecond)` is the same value. The
limit travels at render time in whole milliseconds, rounded down, and no
limit as 0, never a negative number: a table written in an HTML comment
escapes every `-`, which is JSON only inside a string, and both sides
refuse a negative limit as malformed. The default travels as nothing, so a
page rendered before needs nothing new:

- a procedure: last in its payload entry, 0 for no limit
  (`browser/testdata/procedures.json`);
- a shard: the marker word `limit=MS`, after `every` and before `live`,
  `limit=0` for no limit (`browser/testdata/shards.json`);
- a resource: the entry word `limit=MS`, after `debounce` and before
  `live`, `limit=0` for no limit;
- a form: the eighth member of its marker `data-ts-form` and of its
  descriptor, 0 for no limit; before a ninth, the action of `ui.Action`,
  `null` for the default (`internal/render/formdesc.go`);
- a form's hook limit (`ui.DirectUpload`'s `HookLimit`, same range): the
  tenth member of the marker and of the descriptor, 0 for no limit, the
  eighth and the ninth then `null` for the default and for no action.

`ShardOption` is an interface: `Debounce`, `Every`, `Live` and `TimeLimit`
make one; `Debounce`, `Every` and `Live` stay options of shards and
resources only.

A test of a timeout in a browser need not wait 30 s: `uitest.CapTimeLimits`
shortens the limits of the requests that time out on the page for its length, a direct-upload hook's included (not a navigation's wait, the page refresh or start-up's code modules; a navigation's real 30 s, ending in the document load, is checked in a browser by `browser/e2e/navlimit_e2e_test.go`), and `uitest.DeclaredTimeLimits` lists the
declared ones (`docs/testingfeatures.md` "Time limits in tests").

## What stays silent

A request stopped by its page's release (a navigation in place), by a newer
request of the same shard or resource set, by `ui.Latest` or `ui.Drop`, by
`f.Cancel()` or by a redirect stays silent, also when its limit passes at
the same moment or later: its timer ends with its request. A procedure
call's leave handler has the limit too; once its page is released it ends
silently, as its other failures do (`docs/leaving.md`). Its limit holds
while the document lives, a navigation in place included; after a real
document unload the browser keeps the `keepalive` request on its own terms.

## Unknown outcome

A timeout is an unknown outcome, as `network` is, for a procedure call and
for a form submission alike: the server may already have run it, or may
still run it to its end; aborting the request cancels `cx.Context()`, which
only a function that watches it notices. Neither is ever sent again: show a
retry, or make the function safe to run twice (`docs/server.md`). The server
enforces nothing new: a proxy whose read timeout is shorter than the limit
answers first (a `status 504`, say), and the request fails with that.

Nothing on the page shows a `timeout` or a `network` failure by itself: a
form, a call or a read that fails so changes the page only where a template
reads its `Failed()` or a script listens to `templstack:error` (kind `form`,
`procedure`, `shard`, `resource`). Since every request ends after its limit,
a server that is merely slow reaches that failure: show `Failed()` beside
each form, or one listener that tells the visitor.

## No limit, deliberately

- streams and the live connection: their own rules (`docs/streams.md`,
  `docs/liveshards.md`);
- the `abort` hook of direct uploads, sent with `keepalive` after a failure
  or when the page is hidden;
- the service worker's requests (`docs/serviceworker.md`);
- the development check after a navigation;
- a procedure call's `keepalive` request after a real document unload.
