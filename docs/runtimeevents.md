# Runtime events

The events the runtime dispatches for the page's own scripts: when each one
fires, what its `detail` holds, and how an answer of a shard can be made to
wait. The other names an author meets are in `docs/reference.md`.

The runtime fires these custom events on `document`, for the page's own
scripts; they do not bubble and cannot be cancelled; only
`templstack:beforeshard` and `templstack:leave` let a listener delay what
follows (`examples/runtime_events`):

- `templstack:ready` once per document load, when the runtime has bound the
  page and set `data-templstack="ready"` on the `html` element; a navigation
  in place fires none (`docs/files.md`).
- `templstack:navigate` after each navigation in place, with
  `detail: { url, driver, swap, render, status }`: `url` is absolute (`https://host/path`);
  `driver` is `api` (the Navigation API) or `history` (`docs/navigation.md`);
  `swap` is `page` when the page region alone was replaced (the layouts
  stayed) and `body` when the body was (`docs/layouts.md`); `swap` is `none`
  when only URL state changed: nothing was fetched or replaced
  (`docs/urlstate.md`). `render` is `browser` when the page's view rendered
  the region in the browser (`ui.ServerNavigation(false)`,
  `docs/pageviews.md`), `server` when the server did, `none` with `swap`
  `none`. `status` is the HTTP status of the answer the page on screen came
  from: the fetched answer's (404 or 500 for an error page shown in place,
  the final answer's after a redirect, the answer fetched again on back or
  forward), 200 for a page its view rendered (no page was fetched), the
  document's for the loaded page (Navigation Timing's `responseStatus`, 200
  where the browser does not report it); with `swap` `none` the status of
  the page the change kept (`docs/errorpage.md`).
  After a refresh of the page (`ui.RefreshPage`, `cx.RefreshPage`,
  `docs/refresh.md`) the detail has one more member, `refresh: true`.
- `templstack:leave` before a navigation in place replaces the page, after
  the leave guards let it go and before the destination is requested, with
  `detail: { url, hold }`, `url` the destination as an absolute URL; the
  page's `on.Leave` handlers run after its listeners, and the swap waits for
  them at most 2 seconds. `e.detail.hold(promise)`, with the contract of
  `templstack:beforeshard`'s, makes the navigation fetch the destination only
  once every held promise settled, or 2 seconds after the leave began, as
  `on.BeforeFetch` does for a handler. A document that goes away fires the
  browser's `pagehide` instead (`docs/leaving.md`, Leaving a page; Leave
  work before the fetch).
- `templstack:shard` after a shard's markup was replaced: the first load of a
  deferred shard and every render again, after the update is complete, also
  when it ran in a view transition. `detail: { name, instance, elements }`:
  `instance` is a string (`"1"`, `"2.1"` for a nested one); `elements` are the shard's top-level elements as they are on the page when
  the event fires, in document order, without its text and comments (empty
  for a shard without elements). An answer that was superseded replaced
  nothing and fires nothing.
- `templstack:beforeshard` before a shard answer that changes the page is
  applied, after it was received and checked, before anything of it changes
  and before a view transition starts. `detail: { name, instance, hold }`,
  `name` and `instance` as in `templstack:shard`. A listener calls
  `e.detail.hold(promise)` during dispatch, as often as it needs, to make the
  update wait: it is applied once every held promise settled, fulfilled or
  rejected alike, or 5 seconds after the event, whichever comes first. A value
  that is not a thenable is ignored; `hold` called after dispatch does
  nothing (reported once in development mode). Without a hold, and with no
  pointer held inside the shard or after it (next entry), the update is applied
  in the same task, as without a listener. Every cause of a shard
  update fires it: `Refresh()`, a signal argument's change, a poll, a frame of
  a live shard, a procedure's or form's refresh header, a lazy or deferred
  load; a page's first render, a navigation, a 204 and an answer equal to
  the last one the instance received do not. A held update still shows as
  pending (`Pending()`, `data-templstack-busy`) until it is applied. A newer
  request of the instance drops the held answer, as a superseded one, and its
  own answer fires its own event; an instance that leaves the page (a
  navigation, its parent shard rendered again) drops it without an error.
  Nothing else waits: other shards, procedures and navigation go on.
- A pointer held inside a shard, or on something after it in the document,
  holds the shard's updates by itself, with no script, so a click is not lost
  to an answer that moves or removes what is pressed. While a primary press
  (the main button, a finger or a pen, without Ctrl) is down on something
  inside the shard, also inside a shard within it, or on something that comes
  after the shard in the document, which a taller or shorter shard would move,
  an answer that would be held for `templstack:beforeshard` waits: the event
  fires as the answer comes, the click runs its handlers, then the update is
  applied and `templstack:shard` fires. The press ends as that pointer goes up
  (for a finger or a pen after its click, or 350 ms later without one) or is
  cancelled, as a context menu opens, as the window loses the focus, as the
  pressed field itself changes, so a range input that is dragged goes on
  updating the shard it feeds, as any key but a modifier alone (Shift, Control,
  Alt, AltGr, Meta) goes down anywhere on the page, Caps Lock and a key of an
  input method included, a key's repeats not, as that pointer moves with no
  button down, and as the next primary press begins. The key and the move are
  for a release the page is not told of: in Chrome (measured on Linux) a click
  that opens a `<select>`'s list, its button let go with the list open, has no
  `pointerup` when Escape, or Enter on the same option, closes the list; the
  move Chrome reports as the list closes then ends the press. Choosing with the
  mouse, a click outside the list and the release of a scrollbar have theirs. A
  key pressed while the button is in fact down ends the press too: the update
  may then be applied under the pointer and that click be lost. An answer waits
  5 seconds at most, the listeners' holds included, and a press holds nothing
  10 seconds after it began; then the update is applied under the pointer. A
  click that changes an argument of the shard drops the waiting answer for its
  own request's. Answers that wait for the same press are applied in the order
  they came.

  What a long press costs: a text selection or a press on a fixed toolbar holds
  every shard before it in the document, each answer for 5 seconds at most and
  all of them until 10 seconds after the press began; the shards show as
  pending meanwhile. A control made of other elements that is dragged or held
  down (a slider, a resize handle, a button that repeats) and feeds a shard
  that contains it or comes before it costs more: each value sends a request
  that drops the waiting answer, so the shard shows nothing new until the
  release, or until 10 seconds after the press began. A native range input
  updates it live, since its own `input` ends the press. So does a control that dispatches an `input` event on the element that was pressed,
  and one that stands before the shard in the document, wherever the style
  shows it.

  What does not wait: a shard that comes after the pressed element in the
  document, a navigation, a refresh of the page, a 204 and an answer equal to
  the last one. What is not covered:

  - a block that renders again in the browser during the press, but for one
    fed by the field the press took the focus from: what a `Lazy` or
    `Debounce` field holds back waits for the click
    (`docs/handleroptions.md`, "The options of Bind");
  - a shard that comes after the pressed control in the document and still
    moves it, through a flex `order`, a reversed column, centered content or
    positioning;
  - a shard inside a shadow tree, for a press outside that tree;
  - a press inside an `<iframe>`, which the page is not told of;
  - an event that the page's own capture listener on the `window`, added before
    the runtime follows its first press, stops with
    `stopImmediatePropagation()`: the runtime does not hear it. A stopped
    `click` or `pointerup` leaves the press to end by its time limits; a
    stopped `pointerdown` begins no press, so nothing waits for it (a listener
    on the `document` hides nothing from the runtime, see below);
  - a shard that updates in a view transition (`docs/transitions.md`) when the
    press begins after its answer arrived and before the browser runs the
    update, usually a frame later.

  The rest of the runtime's own bookkeeping is heard the same way, on the
  `window` in the capture phase, so a listener of the page on the `document`
  that stops an event hides nothing from it: a waiting write of a `Lazy` or
  `Debounce` field before a click on a link or a form's submission leaves the
  page, a press inside an element with an `Outside` handler, a choice being
  made in a control, text being edited, and the visitor's acts. A waiting write
  is made as the click or the submission is heard, so the page's listener on the
  `document` runs after it. The page's handlers (`on.*`, also `on.Document` and
  `on.Window`) and the following of links and forms respect what the page stops,
  with one exception, under the Navigation API: a link is still followed in
  place, `data-templstack-replace` included, when a `document` listener stops its
  click from propagating (`stopPropagation()`, or `on.Document` with `on.Stop`),
  and also when a listener of the link itself does (`on.Click` with `on.Stop`)
  where the browser's `navigate` event has `sourceElement` (Chrome from 135 on;
  without it the browser loads the document). For a stopped click the runtime
  cancels a replacing link's navigation and starts its own from the `navigate`
  event, which was tried in Chrome only. Without the Navigation
  API the runtime does not hear that click and the browser loads the document:
  the page's state is lost, and a leave guard asks with the browser's own
  dialog. A click a `document` listener cancels (`preventDefault()`) is left alone
  under both. A `navigate` listener's cancel is honoured in full only when that
  listener was added before the runtime's: one added later cancels a navigation
  the runtime already began, so the page and its address stay and the pending
  mark ends, but a leave guard has asked and the page's leave work may have run.
  Such a late cancel still counts as a newer navigation: a back or forward that
  was loading then stays unloaded, and the address and the page differ until the
  next navigation or a reload. After a cancel in time, or a Stop, the page the
  address shows loads (`docs/leaving.md` has the leave guard's limits).
  Without the Navigation API the page's `document` listeners, and
  its `window` listeners added before the runtime's, run before the runtime
  follows a link: they see the old address and may cancel the click.
  `Bind` respects a stop too: it listens for `input` and `change` on the field
  itself, so text whose `input` the page stops on the `document` is not written
  into the signal. The bookkeeping itself misses only what the page stops in a capture
  listener on the `window`, added before the runtime's, which the runtime adds
  as it first needs them.

- `templstack:error` when a request of the runtime failed and its `Failed()`
  was set to a non-empty text. `detail: { kind, name, status, reason }`:
  `kind` is `procedure`, `stream`, `shard`, `resource` or `form`; `reason` is the text
  `Failed()` shows (`visitor changed`, with the status 412, for an act of
  another visitor's page, also one that was not sent: `docs/visitorcheck.md`); `status` is the answer's
  HTTP status as a number once its headers arrived, also when reading its body failed and `reason` is
  `network`; it is 0 when no answer arrived (no connection, a `timeout`
  whatever arrived before it, `docs/timelimits.md`; a request
  refused in the browser as `too large`, fired when a shard first goes over
  the limits and again only after a request fit). A form submission the
  runtime refuses before sending it (over a limit) fires it too, with
  `reason` `too large` and `status` 0, besides setting `Failed()`. Not fired for a form's well-formed 422
  (its errors, one of the whole form under the key `""` included, are shown
  by the form; a 422 the runtime cannot read fires it as `malformed
  response`), a call that was dropped (superseded, replaced by its policy,
  redirected, a stream whose part of the page was released, or a procedure
  whose page was released), a
  form submission stopped by `f.Cancel()` or by the release of its page, a
  form of a page already replaced in place, a request whose page reloads
  for another build, or an error of a stream's own function, which
  `Failed()` does not show either. A stream declared with `ui.Restart` fires
  once for each run of failed attempts, and not for `["shutdown"]`. A form's state is per page: it fires
  while its page is shown, also after a shard render replaced the form.
- `templstack:flash` when an answer of a procedure call or a form
  submission in place carries a flash (`ui.Flash`, `X-Templstack-Flash`).
  `detail: { kind, text }`. Once per answer: after a procedure's result is
  in and its call's bookkeeping ended, before its application events; after a form's 422 is shown and its
  `Pending()` is false; after a stay's shards were asked for and its form is
  no longer pending, before its application events. A value that breaks the
  rules of `ui.Flash` is reported in the console and fires nothing
  (`docs/sessions.md`).
- `templstack:content` when content appeared or changed on the page: the one
  event a script listens to for setting up what it adds to elements
  (`docs/scripts.md`, Running a script when content appears or changes).
  `detail: { cause, elements }`, `elements` the elements to set up, in
  document order; no listed element is inside another. `cause` is `ready` right after `templstack:ready`
  (`elements`: the body); `navigate` right after a `templstack:navigate`
  that swapped something, whichever side rendered the page (the page
  region's top-level elements for `swap` `page`, the body for `body`; none
  for `none`); `shard` right after `templstack:shard`, with the same
  elements in a list of its own, less those its listeners removed from the
  page, and the shard's `name` and `instance`; `block` when blocks rendered again in the
  browser (`docs/structure.md`): the rows of a loop added or changed, or,
  when the markup outside rows or the whole block was rendered, the
  block's top-level elements alone; an untouched row, a removed row and an
  element no longer in the page are not listed. One `block` event per
  update of the page's state, once every binding of the update ran, for
  every block it rendered: writes in one task make one event, three live
  answers three; an update that changed nothing in the page fires none. A
  block's first render, when its content was just put on the page (a
  navigation, a shard's answer, the block around it), is part of that
  moment's event: a view's region rendered in the browser fires `navigate`,
  never also `block`. A listener may change the elements: the runtime does
  not watch the page; a later render of a changed row resets what it wrote,
  as for shards, but for the attributes `Keep` names. With no listed element
  left in the page there is no event: a shard whose answer rendered no
  element (text only, or nothing) and a navigation that swapped nothing
  (`swap` `none`) fire none.

`templstack:shard` and `templstack:error` are dispatched after the runtime's
bookkeeping: `Failed()` is set, `Pending()` is false and the request's policy
turn has ended, so a listener may send the request again. Markup bound to
`Failed()` or `Pending()` updates in the microtask after the event: a listener
that reads the page sees the old text. `templstack:flash` of a procedure's result and
the procedure's application events come after the call's bookkeeping too
(`Pending()` false, `Failed()` cleared, the policy turn ended, so a listener
may call it again), flash first, before the code that awaits the call
resumes; that of a form's 422 or stay comes after its `Pending()` ended and
its busy count stopped. For every one of them, a listener and an `on.Flash`
or `on.Failure` handler read `Pending()` false while the markup still shows
pending: it updates in the next microtask. `templstack:beforeshard` comes
before that bookkeeping: its listeners read `Pending()` true and the old
markup.

`on.Flash` and `on.Failure` handlers (`docs/triggers.md`, Flash and
failure handlers) run for `templstack:flash` and `templstack:error` without
listening to them: the runtime calls them after the document's listeners
returned, each with its own copy of the values, read before the event.
Through these events a script cannot forge, replay, change or stop what a
handler receives; a script that patches built-ins before the runtime starts
is outside this.

Application events (`rx.Dispatch`, `cx.Emit`) cannot use the `templstack:`
prefix.
