# Proposal

## Why

A branch was built without a change of its own. The change "a procedure call
has a time limit" bounded procedure calls only: a shard request, a resource
read, a form's submission in place, the hooks of direct uploads, the load of a
code module and the refresh of a page whose server never answered waited for
ever (`Pending()` stayed true, a form could not be sent again, a navigation
waiting on a module stayed pending). One rule now holds: every request the
runtime sends on the page's behalf ends, with its answer, silently when it is
released, superseded or cancelled, or after its limit with the reason
`timeout`, through the path a `network` failure takes. A timeout is never
sent again by itself, and reports status 0 whatever arrived before it.

## What Changes

- `browser-runtime` ADDED "Every request the runtime sends ends": the rule,
  status 0, never sent again, no timer or listener left, and what has no
  limit (streams, the live connection, the service worker, the abort hook of
  direct uploads, the development check after a navigation).
- `browser-runtime` ADDED "A shard request has a time limit": 30 s in total
  from the first send until the body is read whole and its code modules are
  loaded, resends included, not the author's hold nor the swap; a request
  refused as too large arms no timer; a polled shard keeps polling with its
  backoff.
- `browser-runtime` ADDED "A shard's ride has its carrier's time limit".
- `browser-runtime` ADDED "A code module wait has a time limit": 30 s per
  waiter, the import goes on, a navigation's load has none of its own.
- `browser-runtime` ADDED "A resource request has a time limit": 30 s per
  request, resends included, every set fails `timeout`, awaiting handlers
  reject.
- `browser-runtime` ADDED "A form submission in place has a time limit": 30 s
  without files; with files 60 s without upload progress while the body is
  sent, then the answer's 30 s; never sent again; `f.Cancel()` and release
  silent.
- `browser-runtime` MODIFIED "Event on a failed request" (kind `resource`,
  status 0 for a `timeout`) and "Option words of a shard marker" (`limit=MS`,
  `limit=0` for none, between `every` and `live`).
- `client-navigation` ADDED "A page refresh has a time limit": navigation's
  30 s for the fetch and the parse, then the page loads as a document.
- `shards` ADDED "A shard declares its time limit"; MODIFIED "Shard options at
  registration" (`ui.ShardOption` is an interface now, `ui.TimeLimit` among
  its options) and "Failure state of a shard" (`timeout`).
- `resources` MODIFIED "Options of a resource" (`ui.Debounce`, `ui.Live`,
  `ui.TimeLimit`), "A captured resource in a payload" (the entry word
  `limit=MS`) and "Failed resource requests" (`timeout`).
- `forms` ADDED "A form declares its time limit" (the marker's and the
  descriptor's eighth member, in ms or `-1`); MODIFIED "Failed enhanced
  submission" (`timeout`) and "Descriptors of the forms of a page in its
  table".
- `direct-uploads` ADDED "Hook requests have a time limit": `begin`, `sign`
  and `complete` 30 s each, a timed-out hook never sent again, the abort hook
  none; MODIFIED "Failed uploads" (a timeout is `Failed()` `timeout`, not the
  field error).
- `procedures` MODIFIED "A procedure declares its time limit": `ui.TimeLimit`
  is an option of forms, resources and shards too; `ui.Debounce`, `ui.Every`
  and `ui.Live` still do not compile on a procedure or a form.
- `client-reactivity` MODIFIED "Failure handler": `f.Status` 0 and
  `f.Reason` `timeout`.
- `page-views` MODIFIED "Islands in a view the browser renders" (the check
  keeps the `limit=MS` word), "Shard placements in a view" and "A shard
  declared in init is read among the init's statements" (the option
  `ui.TimeLimit` read as a constant, the word `limit=MS` in its place, the
  stop for one that is not constant).

The earlier change's note, "shard requests, resource reads and submissions in
place have no time limit yet", is obsolete: this change gives each its limit.
It was a note in that change's proposal, never spec text. Nothing is written
for the default limit, so no generated file changes.

## Impact

`ui/timelimit.go`, `ui/shardoptions.go`, `ui/resource.go`, `ui/form.go`,
`ui/shard.go`, `internal/render/markerparse.go`, `formdesc.go`, `form.go`,
`internal/templgen/shardinit.go`, `blockisland.go`, `browser/policy.js`
(`limitTimer`, `withTimeLimit`, `isTimeLimit`, `wordLimit`),
`browser/shardSend.js`, `shardMarker.js`, `code.js`, `resource.js`,
`resourceAnswer.js`, `form.js`, `formDirect.js`, `upload.js`,
`navigateRefresh.js`, `signalTable.js`, `formRender.js`,
`browser/testdata/shards.json`, `docs/timelimits.md`. Specification only: no
code is changed here.
