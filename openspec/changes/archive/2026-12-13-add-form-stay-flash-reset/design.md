# Design

## Decisions taken by the user

1. **The form's controls after a stay in place:** reset by default, with an
   option to keep. `cx.Stay()` makes the runtime call the browser's
   `form.reset()`, so the controls return to the values the page loaded
   with (entries in a row, uploads in a row, the same as the 303 without
   JavaScript). `cx.Stay(ui.KeepValues)` keeps what was typed (a dialog that
   stays open and shows what was just saved). The option is a small typed
   value (`ui.StayOption`); the runtime learns it from the value of
   `X-Templstack-Stay` (decision 2). A document submission ignores it: the
   303 renders the page afresh.
2. **`f.Reset()`:** clears the errors and `Failed()` only; the typed values
   stay ("clears the errors; the values stay").
3. **A flash on an answer that is no redirect** is delivered, not dropped:
   by a header and the event `templstack:flash` for a request of the
   runtime that does not navigate, through `ui.Flashed` by a render of the
   same request, else by the cookie for the next render (decisions 7 to
   8a). `ui.Flash` is the one call for "tell the visitor".
4. **Plain HTTP outside development mode:** the cookie is `Secure`, so a
   flash after a redirect is lost on such a listener while the event form
   works; the docs say so.

## Context

See `proposal.md` for the motivation. What shapes the approach:

- Success always redirects: `serveForm` picks `cx.redirect` or the page's
  own URL (`ui/formserve.go:154-171`) and `answerFormSuccess` writes 303 or
  the 204 with `X-Templstack-Redirect` (`:230-247`). `Cx` is shared with
  procedures and streams (`ui/cx.go`).
- The runtime treats a 204 without `X-Templstack-Redirect` as `malformed
  response` (`browser/form.js:99-102`); events of a success are dispatched
  after the destination is shown (`:184-203`).
- Errors live in `formState` (`browser/form.js:29-39`), one per form name
  per page; only `state.shown.set({})` clears them.
- Cookies: `ui.SetCookie` and `ui.Cookie` (`ui/cookie.go:216`, `:164`), the
  writer adds them when the header is written and drops them all on a 5xx
  (`cookieWriter.send`, `:88-98`); a failed page render drops the cookies it
  set (`dropCookies`). Only a session read makes an answer `private,
  no-store` (`ui/session.go:58-60`, `sessionCache`); `ui.Cookie` does not,
  so a page that reads a cookie keeps `private, no-cache`, or a public
  `Cache-Control` the application set.
- A form ignores `cx.Refresh` today: success always redirects and the
  destination renders afresh (`ui/formserve.go:159-163`,
  `ui/formserve_test.go:224`). A procedure's answer names stale shards in
  `X-Templstack-Refresh` (`writeRefresh`, `ui/shardrefresh.go`); the runtime
  reads it with `refreshNames` and calls `refreshShards`
  (`browser/shardRefresh.js`, `browser/procedure.js:212`), which queues a
  request per live instance and returns at once: nothing awaits the new
  content.
- A prefetch must be answered as the page is, because its answer is shown
  as the page (`browser/navigatePage.js:245-249`); a submission forgets
  fetched pages before and after its request (`browser/runtime.js:512-519`).
- `Request.Set` replaces a cookie of the same name
  (`internal/render/request.go:79-88`): one slot per name.
- `add-file-uploads` (not built) adds `f.Cancel()` as a handler statement
  and `Progress`, `Sent`, `Total` as reads.

## Goals / Non-Goals

**Goals:** a form that works without JavaScript and stays in place with it;
a message that survives the redirect, with or without JavaScript; errors
that go away when they no longer apply.

**Non-Goals:** several flashes per request or a queue; a flash for a
render in the same request; resetting a form from the server in other
answers than the stay; changing procedures, shards or streams beyond the
`cx.Stay` panic.

## Decisions

### 1. `cx.Stay()` records a choice on `Cx`

`Cx` gains `form bool` (set by `serveForm`), `stay bool` and `keep bool`.
`Stay(options ...StayOption)` sets `stay`, `keep` (from its options) and
clears `redirected`; `Redirect` clears `stay`. The last call decides, its
options too. `StayOption` is a `uint8` type with one value, `KeepValues`;
another value panics, so a converted number is no silent option.

- Why last call wins: a function may set a default early and change it on a
  branch; `Redirect` already replaces an earlier `Redirect`.
- Alternative: `Redirect` always wins. Refused: the code then reads
  differently from what it does.
- Alternative: both is a 500. Refused: punishes the default-then-branch
  pattern.
- A stay does not shape a failure: `Stay` after `Redirect` clears
  `redirected`, so a returned error is a failure, as the code reads.
- `cx.Stay` in a procedure or a stream panics (`!cx.form`): it would mean
  nothing there, and a panic shows the mistake at once (a logged 500).
  Alternative: do nothing. Refused: a silent no-op hides a wrong copy.

### 2. The stay answer carries an explicit marker

Runtime: 204, `X-Templstack-Stay: 1` (`keep` with `ui.KeepValues`),
`Cache-Control: no-store`, `X-Templstack-Emit` when events were emitted,
`X-Templstack-Flash` when a flash was set, no body. Document: the 303 to
the page's URL without `_form` (the default destination, already checked
before the function runs), events dropped as today.

- Why a marker: a 204 without a destination can come from a proxy, a
  middleware, or a handler outside the framework that answers any POST.
  Read as success, it would tell the visitor "saved" when nothing ran.
  With the marker, a 204 with neither header stays `malformed response`
  (fail closed); the table case "204 without destination" stays as it is.
- Alternative: a missing `X-Templstack-Redirect` means stay. Refused for
  the reason above.
- Alternative: a 200 with a JSON body. Refused: a body to parse for one bit,
  and a 200 is what many wrong answers look like.
- Both headers, or a marker other than `1` and `keep`: `malformed response`.
- Why the marker's value carries the keep option: one header, no new name;
  `1` stays the plain stay. Alternative: a second header
  `X-Templstack-Keep`. Refused: two headers to check for one answer.
- `answerFormSuccess` gains the stay case; `writeEmits` is unchanged.

### 3. The runtime's reaction to a stay

`answerOf` returns `{ stay: true }` (with `keep: true` for `keep`, and the
`refresh` names when there are some); `bindForm` reads the flash and
`emittedEvents` of the answer. Order:

1. Clear the errors and `failed` (one batch).
2. `form.reset()`, unless `keep` (the user's decision 1).
3. `refreshShards(ctx, names)`: the shards' requests are queued, so they
   are pending from here.
4. End the pending count.
5. Dispatch `templstack:flash` when the answer carries a flash (8a).
6. Dispatch the events with `emitOn`.

- Why events last: a handler of the event sees the form cleared and reset,
  the shards it may show already pending (`s.Pending()` true), and the form
  no longer pending, so it may submit again or reopen a dialog; while
  pending, a submit is ignored.
- No order lets the handler see the shards' new content: `refreshShards`
  queues requests and returns. Awaiting them was refused: it needs a
  completion promise through the shard schedule (`shardTiming.js`: a
  request already under way, a lazy instance never seen, a refused one),
  it delays `Pending()` and the events by a round trip, and procedures
  dispatch their events without waiting either. A handler that needs the
  new content reacts to the shard's own state.
- Called directly, not in a microtask as a procedure does: there no code
  awaits the form, so nothing has values to write first.
- Focus is not moved: the visitor's focus stays where it is.
- No navigation, no history entry, fetched pages are already forgotten by
  the submission itself.
- `form.reset()` sends no `input` event: a signal bound to a control's
  value follows a task later (risk below).

### 3a. `cx.Refresh` with a stay

`serveForm` calls `writeRefresh` for the stay answer of a runtime
submission only. A redirect answer keeps ignoring refresh (the destination
renders afresh); a document submission ignores it (the 303 to the page
renders every shard). Same header, same reader, same rule as a procedure:
no second mechanism. `TestFormEmitAndRefresh` keeps its two cases and gains
the stay case.

### 4. `f.Reset()` follows `f.Cancel()`

Same rule and wording as `Cancel` of `add-file-uploads`: a statement of a
handler only (`isHandler`, as `rx.Dispatch` is checked), anywhere else
rejected with "`Reset` belongs in a handler". It translates to
`RECEIVER.reset()`; the form capture gains `reset()`, which sets `shown` to
`{}` and `failed` to `""` in one batch. Not a reactive read. Go side
(`ui/form.go`): `Reset()` does nothing, as `Pending` and `Failed` give
their server meaning.

- It does not cancel a submission under way: that is `Cancel`'s job.
- Alternative: allow it in an `Effect` function. Refused: `Cancel` is
  handler-only, and one rule for both is simpler.
- Its own ADDED requirement in `expression-translation`, not a line in
  "Form state in expressions": `add-file-uploads` modifies that
  requirement, and a second MODIFIED block of it would overwrite the first
  at archive. `Reset` is a statement, not a read, so it belongs beside
  `Cancel`, not in the list of reads.

### 5. Clearing one field's error on edit

`bindForm` listens to `input` and `change` on the form element. The
target's `name`, when it is a key of `shown`, is removed (a new object
without that key). The form-level error stays: it is about the whole
submission.

- Why the form element: events bubble to it from its controls; disposed
  with the page (`ctx.owner.onDispose`), as the submit listener is.
- Alternative: a listener on the document matching `target.form`. Refused:
  one document listener per form for the rare control outside its form
  (`form="id"`); such a control keeps its error until the next answer
  (documented).
- Only the field edited: clearing every error on the first keystroke hides
  the ones the visitor has not fixed yet.

### 6. Flash: one reserved cookie, `kind:text`

The cookie carries the flash past a redirect, and to the next render when
the answer cannot show it (decision 7).

`ui/flash.go`: `Flash(ctx, kind, text)` and `Flashed(ctx) (kind, text
string)`. The value is `kind + ":" + text`, percent-encoded by the cookie
code; Max-Age 60 seconds. `flash` is reserved in `checkCookieName`, as
`session` is.

- Why a cookie: the only state that survives a 303 without a session store.
- Why kind rule `[a-z0-9-]{1,32}`: kinds are class names and switch cases;
  the rule keeps the separator unambiguous.
- Why text at most 1024 bytes: percent-encoding writes a byte of non-ASCII
  text as 3 characters; 3 × 1024 plus the kind and `__Host-flash=` stays
  under the cookie limit of 4000. A text over it panics without the text in
  the message (it may hold the visitor's data).
- Why 60 seconds: the destination's request follows the redirect at once;
  a flash no render read must not appear on a page minutes later.
- Why reserved: an application cookie of that name would read as a flash.
  Small break, named in the proposal.
- Alternative: JSON `["kind","text"]`. Refused: quotes and escapes for two
  fields that a separator splits.
- Alternative: a flash in the session. Refused: needs `add-sessions` and a
  store; many pages have no session.

### 7. Each answer delivers the flash its own way

The record (`internal/render/request.go`) keeps the flash apart from its
cookie list, in one `FlashState`: `Set` (what `ui.Flash` set last),
`Shown` (the render showed `Set`), `Read` and `ReadDone` (what the first
`ui.Flashed` returned), `Carried` (`ui.Flashed` found the request's cookie,
valid or broken, which the answer must delete), `Event` (the answer is a
procedure's or a runtime form submission's) and `Refused` (why `ui.Flash`
panics here). None goes through `Set` of the cookies, so setting and
reading never overwrite each other. `ui` holds the rules; the record only
keeps the state under its lock, returns it with the cookies when the
header is written (`Write`), and saves and restores it with them
(`Cookies`, `Reset`), so a failed render neither sends nor deletes a flash.
`sendFlash` (`ui/flash.go`) chooses, by the first rule that applies:

| Answer | Sent |
| --- | --- |
| 5xx, failed render | nothing (existing rule) |
| redirect (3xx but 304, or 204 with `X-Templstack-Redirect`) | the new flash as cookie; without one nothing: the carried flash goes on |
| `Event`, 2xx or 422, with a new flash | `X-Templstack-Flash`, and the deletion when `Carried` |
| a new flash the render did not show | the cookie, for the next render |
| otherwise | the deletion when `Carried` |

- A new flash wins over the deletion: it replaces the cookie anyway.
- Why the header for the runtime: its answer does not navigate, so there is
  no next page in context; the event shows the message where the visitor
  is, also over plain HTTP in production, where no cookie arrives.
- Why only 2xx and 422 carry the header: those are the answers the runtime
  reads as a result (a procedure's value, a stay, a form's errors); a
  chosen failure status (`cx.Fail(403)`) is a failure the runtime does not
  read further, so its flash goes by cookie to the next render, not lost.
- Why the cookie for the next render as the fallback: a flash is never lost
  silently. A document answer that is no render (an endpoint's own, a
  failure status) or a render that did not show it hands it to the page
  the visitor sees next.
- A redirect never deletes the carried flash: the destination reads it.
- Alternative: drop the flash without a redirect (the plan before the
  user's decision 3). Refused by the user: one call for "tell the visitor".

### 7a. Where `ui.Flash` is refused

In a stream (`runStream`) and in a shard rendered on the runtime's request
(`serveShard`), `ui.Flash` panics: "ui.Flash: a stream cannot show a flash"
and "... a shard rendered again ...". A shard renders again whenever its
data changes, on every instance, so a flash from it would repeat; a
stream's header is written with its first value. A panic shows the mistake
at once (a logged 500, or the stream's failure). A shard rendered inside a
page is the page's render: allowed. `ui.Flashed` is allowed everywhere.

### 8a. The flash event

`X-Templstack-Flash` holds the cookie's value: the percent-encoding of
`kind:text` by `url.QueryEscape` (a space as `+`), so any UTF-8 text passes
through a header and both carriers share one encoder and one decoder. The
runtime decodes it with `decodeURIComponent` after `+` becomes a space,
splits at the first `:`, and checks the kind (`[a-z0-9-]{1,32}`) and the
text (1 to 1024 bytes of UTF-8); a value that does not decode or breaks a
rule is reported in the console and ignored. The cases are pinned in
`browser/testdata/flash.json`, read by `ui/flashshared_test.go` and
`browser/flash.test.mjs`.

The runtime dispatches `templstack:flash` on the document (`announce` of
`browser/appEvents.js`, as `templstack:error`): a custom event that does
not bubble and cannot be cancelled, `detail` `{ kind, text }`. When:

- a procedure's result: after `Failed()` is cleared, before the answer's
  application events;
- a form's 422 in place: after the errors are set, focus moved and
  `Pending()` ended;
- a form's stay: after the shards are asked for and `Pending()` ended,
  before the application events.

- Why the document and a framework event: the message is the framework's,
  for any script of the page (a toast); application events are the
  function's own names.
- Alternative: base64url for the header. Refused: a second encoding beside
  the cookie's.

### 8. Reading the flash once

`Flashed` returns the flash set earlier in the request, else the one the
request carried (`rec.Incoming`). Its first call decides and is kept
(`Read`): every later call of the request gets the same answer, and a
flash set after it is not shown by this render, so it goes to the cookie
for the next render, or with a redirect. The alternative, refusing a flash
set after `Flashed` (a panic), was refused: a layout reads the flash before
its page runs, and a page that sets one and redirects is a normal pattern
("Flash shown and a new one set in one request"). It checks the carried
cookie with the rules of `Flash`. When the request carried a cookie,
`Carried` is set (the answer deletes it). When a flash was returned, it
marks the request with the session's mark (`rec.ReadSession()`), so the
answer is `private, no-store`; its comment is widened to "session or
flash". A cookie that does not decode or breaks a rule reads as none,
without the mark.

- A form's 422 page without JavaScript shows the flash the function set,
  through `Flashed` in its render, with no cookie round trip.

- Why check on reading: in development mode the cookie is a plain `flash`
  without `__Host-`, and cookies are not separated by port, so another
  program on `localhost` can plant one; kinds end up as class names.

- Why the mark: a page with a flash is one visitor's moment; a public
  cache rule would share it, and `no-cache` lets the browser show it again
  from its cache.
- Why only when a flash was found: a layout calls `Flashed` on every page;
  marking every page `no-store` would end caching for all.
- A failed render or a 5xx sends no deletion (existing rules), so the
  flash shows on the next render.
- A prefetch is a render like any other: it takes and shows the flash.
  The server must answer a prefetch as it answers the page, since the
  prefetched answer is shown as the page; and a submission forgets fetched
  pages before and after its request, so no prefetch from before the
  submission holds a stale page. What remains possible: a hover prefetch
  that starts after the redirect answer, before the click, while the flash
  is still waiting (the destination did not read it). It takes the flash
  into the prefetched page. Acceptable: that page is the page shown when
  the visitor clicks; a prefetch never clicked loses the flash, as a page
  that does not call `ui.Flashed` does.

### 9. Shared table

`browser/testdata/forms.json` gains answer cases: `stay` (runtime: 204,
`X-Templstack-Stay: 1`, reaction `{"stay": true}`; document: 303 to the
page), `stay keep` (runtime: `X-Templstack-Stay: keep`, reaction
`{"stay": true, "keep": true}`; document: 303 to the page), `stay with
events`, `stay with refresh` (runtime: 204 with `X-Templstack-Refresh:
items`, reaction `{"stay": true, "refresh": ["items"]}`; document: 303
without the header), and client-only cases (`"server": false`): 204 with
both headers, 204 with `X-Templstack-Stay: 1` and an empty
`X-Templstack-Redirect`, 204 with `X-Templstack-Stay: yes`, all `{"failed":
"malformed response"}`. The stay check is on the header's
presence (`headers.has`), not on `get(...) === ""` as the redirect check
does today (`browser/form.js:100-101`). Readers:
`ui/formshared_test.go` (its `formTable` switch gains `stay`) and
`browser/form.test.mjs`.

### 10. Order with `add-file-uploads`

This change is built before `add-file-uploads`. Both edit
`browser/form.js`, `ui/form.go`, `internal/transpile/form.go` and
`browser/testdata/forms.json`. `add-file-uploads` then adds `cancel()`
beside `reset()` in the capture, the `Cancel` case beside `Reset` in
`formCall`, and its rows after this change's rows. When both are archived,
the two handler-statement requirements of `expression-translation` may be
merged into one.

Notes for `add-file-uploads`, which builds on this:

- It detaches its abort controller once an answer has been read, so a
  page release during the redirect or after a stay does not drop the
  success events.
- `form.reset()` after a stay also clears file inputs, which is wanted for
  uploads in a row.

## Risks / Trade-offs

- [A control's value bound to a signal] `form.reset()` sends no `input`
  event. → Built after review: a bound control's model listens to its
  form's `reset` and reads the control into its signal a task later
  (`browser/model.js`, `followReset`); a microtask is too early for a reset
  button, whose listeners are followed by a microtask checkpoint before the
  controls change. A radio group with no default keeps its signal;
  handlers of the stay's events read the typed value.
- [Edit form that stays] With `cx.Stay()` the fields show the values of the
  page load. → `cx.Stay(ui.KeepValues)` keeps them; documented.
- [Shared caches] A page served from a public cache never reaches the
  server, so its flash is neither shown nor deleted until a page that
  reaches it. → Documented: pages behind a shared cache show no flash.
- [Back button] The browser may show the earlier page, flash included,
  from its back-forward cache. → Harmless; not prevented.
- [Two tabs] A flash set in one tab can be read by a page loaded in the
  other within 60 seconds. → Accepted; documented.
- [`flash` reserved] An application with its own cookie `flash` panics at
  the call. → Named in the proposal; rename the cookie.
- [`f.Reset` and the browser's `reset`] The names differ in meaning. →
  Decided (user's decision 2): documented as "clears the errors; the values
  stay".
- [A flash by cookie to the next render] A document answer that cannot
  show a flash hands it to the next page, which may be another than the
  visitor expects. → Documented; set the flash in a form's function or a
  procedure, where a redirect, a 422 page or the event shows it.

## Migration Plan

Additive but for the reserved name. Templates that call `f.Reset()` need
`templstack generate` again. Rollback: drop the calls; a runtime of an
older build has no stay answer (a stale page is reloaded by the build
check first).
