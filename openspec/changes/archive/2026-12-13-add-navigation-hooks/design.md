# Design

## Context

Two drivers follow navigations in place (`browser/navigateApi.js`,
`browser/navigateHistory.js`) over the shared `createPages`
(`browser/navigatePage.js`). The Navigation API driver decides in the
`navigate` event: it intercepts push and replace navigations from page links
and `go` (`info: goInfo`), and traversals to entries of other pages it showed;
a traversal to an unknown entry is intercepted with a handler that calls
`location.reload()`. The History driver takes clicks (`preventDefault`, then
`pushState` once the page is fetched) and reacts to `popstate`, which fires
after the address has changed; an unknown entry gets `location.reload()`.
`go(to, {replace, external})` in each driver is the one entry for `ui.Go`,
`ui.Replace` and the redirects of procedures, shards and (soon) forms.
Attribute markers are `data-ts-REF="TOKEN KIND NAME PAYLOAD"` with the kinds
pinned in `browser/testdata/markers.json`. `add-pending-state` (built) put
`begin(link)` and `end()` around each navigation in place; `begin` also
drops the waiting prefetches of `browser/prefetch.js`
(`add-prefetch-triggers`, built). `go` and `follow` resolve to `false` when
a destination is refused (`add-redirects`). `add-forms` (designed) takes
POST submissions of forms that carry `f.Attrs()`.

Status: the four open questions below are decided as recommended; the
corrections found against the built code are folded into decisions 2, 5, 6
and 8.

## Goals / Non-Goals

**Goals:** one written form that keeps unsaved input from being lost to every
navigation the runtime or the browser can stop; an honest list of what cannot
be stopped; replace and keep-scroll links; GET forms in place. No JavaScript
for authors, both drivers alike where the browsers allow it.

**Non-Goals:** code that runs before a navigation, the destination as a
value, a dialog drawn by the application, guarding server redirects,
cancelling a document unload in browsers that show no dialog.

## Decisions

### 1. A declarative guard, not a hook with code

```templ
<form { ConfirmLeave(dirty.Get(), "Discard your changes?")... }>
```

`ConfirmLeave(condition bool, message string) templ.Attributes`, package
`rx`, spread directly on any element like `Class`. The guard holds while that
element's part of the page is live (its owner, as `on.Window`) and the
condition is true. Several guards: any true one guards; the message is that
of the first true guard in document order.

Rejected: `@BeforeNavigate(func(n Nav) { if dirty.Get() { n.Cancel() } })`.
It needs a type `Nav`, its methods, a synchronous-only handler (no `await`,
no procedure call, since `beforeunload` and `navigate` must be answered in
the same task) and still could not stop more than the declarative form: the
limits are the browser's, not the form's. Every use seen is "ask while
dirty". One name against three.

### 2. What is asked, per navigation and driver

| Navigation | Navigation API driver | History driver |
| --- | --- | --- |
| link, GET form, `ui.Go`, `ui.Replace` shown in place | `confirm` in `navigate` before `intercept`; Cancel calls `preventDefault()` | `confirm` in the click, submit or `go` before `preventDefault`/fetch; Cancel does nothing more |
| back, forward, `ui.Back` to an entry shown in place | asked when `event.cancelable`; Cancel calls `preventDefault()` | **not asked**: `popstate` fires after the address changed and cannot be cancelled |
| back, forward to an entry that loads a document (unknown entry) | asked when `event.cancelable`, before the `reload` handler; else not asked | **not asked**: the address already moved |
| link with `data-templstack-reload`, external link, a path that is not a page, reload, closing the tab, typing an address | `beforeunload`: the browser's own dialog | same |
| redirect of a procedure, shard or form post | **never asked**, also when it loads a document | same |
| link that only changes URL state (`add-url-state`), fragment link | not asked: the page stays | same |

What cannot be cancelled, exactly:

- History driver: every back and forward, and `ui.Back`. Reverting with
  `history.go(±n)` would need an index per entry that the driver does not
  keep for the application's entries, fires a second `popstate` the
  application also sees, and loops when two guards disagree. Rejected.
- Navigation API driver: a traversal whose `navigate` event has
  `cancelable` false. Browsers make a same-document traversal cancelable at
  most once per user activation (an anti-trap rule) and never for some
  traversals that cross documents; those the browser handles with its own
  `beforeunload` dialog when the traversal unloads the document, and not at
  all when it stays in the document.
- Both: a document unload in a browser that shows no `beforeunload` dialog
  (no user activation on the page since it loaded; many mobile browsers),
  and the page being discarded by the browser.

`add-snapshots` is the companion for these holes: a draft kept with the
entry comes back on forward.

The guard asks before `begin()`: a refused navigation leaves no pending
mark and keeps the waiting prefetches. Once the visitor accepted, the page counts as left
until that navigation ends (`end()`): a second click or a `ui.Go` while the
destination loads is not asked again. After a refusal the runtime does
nothing about focus; the browser leaves it where it was.

A redirect cannot be told from `ui.Go` by its destination: both pass
`external: true` for an absolute URL. So `go(to, { replace, external,
redirect })` and `follow` take `redirect: true` from every caller that
follows a server's redirect answer, and a navigation with it is never
asked: the procedure call (`browser/wire.js`), the shard answer
(`browser/runtime.js`) and the form answer of `add-forms`
(`browser/form.js`), which must pass it too.

### 3. The in-place dialog is `window.confirm(message)`

Options considered:

- (A, chosen) `confirm(message)` with the author's text, rendered on the
  server (so it can be localized), for every navigation in place; the
  browser's own dialog for unloads. Covers back and forward in the
  Navigation API driver.
- (B) No text: a guarded navigation in place is turned into a document load,
  so the browser's `beforeunload` dialog asks. Smaller (one argument), but it
  cannot ask for back and forward at all (a same-document traversal never
  unloads, and turning it into `location.reload()` leaves address and page
  apart when the visitor stays).
- (C) Cancel silently. A dead link or back button. Rejected.

The message is a `string` expression that reads no state; it is rendered
once into the marker. The generator refuses one that reads state (`the
message of ConfirmLeave is rendered once on the server; it cannot read
state`).

### 4. `beforeunload` only while guarded

The runtime adds one `beforeunload` listener on the window when the first
guard turns true and removes it when none is true, so pages without a live
guard keep the back-forward cache in browsers where such a listener blocks
it. The listener calls `preventDefault()` and sets `returnValue` to `""`.

### 5. Never ask twice, never ask after the fact

Every document load the runtime starts suspends the `beforeunload` guard:
the fallback of a navigation the visitor confirmed (a destination that is
not HTML, another head) does not ask again; a load that brings the page in
line with an address that already changed (the `location.reload()` of an
unknown entry, a failed traversal) and every document load of a redirect
cannot leave the old page without address and page parting. The suspension
is a flag on the guard registry. `end()` runs just before every such load,
so it cannot lift the flag: one helper of `createPages` suspends the guard
and then assigns, replaces or reloads, and every document load and reload
of both drivers goes through it. The flag is lifted at the next `begin()`
or on `pageshow` with `persisted`. A load whose answer keeps the document (a
download or attachment, a 204, a redirect to a download, a slow load the
visitor stopped with Stop or Escape) would leave the input unguarded: a
one-shot trusted `pointerdown` or `keydown` on the window lifts the flag too,
since input means the document stayed.

### 6. Marker and translation

`data-ts-REF="TOKEN g leave PAYLOAD"`: kind `g` (guard) joins
`browser/testdata/markers.json`; the referenced expression gives the
condition, the payload holds its captures and, as its last entry, the
message as a JSON string. The kind has its own payload parser in
`browser/bind.js`, which takes the message off before the captures are
read. The binding is an owned computed read untracked
when a navigation starts (`browser/guard.js`), so a handler that runs
`dirty.Set(false); ui.Go("/posts")` leaves unasked. A guard on an element of
a shard is released with that content, as every binding.

Generator: `ConfirmLeave` only as a direct spread (`ConfirmLeave can only be
spread directly into an element, as <form { ConfirmLeave(...)... }>`), the
condition a `bool`, the message a `string` that reads no state.

### 7. Link options

| Attribute | On | Meaning |
| --- | --- | --- |
| `data-templstack-replace` | link, GET form or ancestor, any value | the navigation in place replaces the current entry |
| `data-templstack-noscroll` | link, GET form or ancestor, any value | the destination is shown at the current scroll position |

Presence on the element or any ancestor counts and no value turns it off
again, as for `data-templstack-reload`: data placed inside can only make a
navigation replace or keep its position, never more. Both join `attributes`
in `browser/testdata/protocol.json`. They act only on navigations shown in
place; a link that loads a document is the browser's (a replace there would
need taking over clicks the runtime leaves alone). A replace whose fallback
loads a document uses `location.replace`. `noscroll`: the History driver
skips its `scrollTo`; the Navigation API driver does not call
`event.scroll()`. Focus is reset as for any navigation. Going back to the
entry restores that entry's own position, as today.

Rejected: one attribute with values (`data-templstack-history="replace"`).
Two presence attributes read like `reload` and need no value table.

### 8. GET forms in place

A submission is followed in place when all hold:

- the method, the submitter's `formmethod` first, is `get` (also when absent
  or invalid, as HTML defaults); `dialog` and `post` are left alone;
- the target (submitter's `formtarget`, the form's `target`, the first
  `base` element's) is empty or `_self`;
- the form and its ancestors carry no `data-templstack-reload`; the submit
  event was not cancelled and is trusted (a submit event a script
  dispatches loads nothing in a browser; `requestSubmit` fires a trusted
  one);
- the action URL (submitter's `formaction`, the form's `action`, else the
  document's URL) passes `followsInPlace` with the form as the link.

The destination is the action URL with its query replaced by the form's
fields, serialized as `application/x-www-form-urlencoded` from
`FormData(form, submitter)`, a file field as its file name, line breaks in
names and values as CRLF, as browsers do;
the action's fragment is kept. Then it is an ordinary navigation in place:
push (replace with `data-templstack-replace`, or when the destination equals
the current URL, as for a link to the shown page), guard, prefetched pages,
pending marks of `add-pending-state`: `data-templstack-pending` on the form
element, with the ownership rules of a link's mark (the runtime's own mark,
never an attribute the application wrote), ended like a link's; the html
element's mark after 200 ms as for any navigation.

Both drivers listen for `submit` on the window, in the bubble phase,
registered at install: the handlers of the form, its ancestors and the
document have decided before. The History driver calls `preventDefault()`
and navigates. The Navigation API driver (as built, instead of recording
the form and intercepting the browser's own push) calls `preventDefault()`
and starts its own navigation with `navigation.navigate`, a push, or a
replace for the URL on screen or with `data-templstack-replace`; a link with
`data-templstack-replace` is taken the same way on the window's `click`. So a
window-level listener registered after the runtime that cancels the submit
or the click comes too late for GET forms and replacing links; plain links
in that driver still honour it, since the browser's own navigation follows
the whole dispatch. The rule is pure
(`getFormDestination` in `browser/getForm.js`) and pinned by
`browser/testdata/getforms.json` (method, targets, action forms, fields,
verdict, URL); it is JavaScript only, so only node tests read the table.

With `add-forms`: that change owns POST; `f.Attrs()` writes
`method="post"` and the generator refuses another `method`, so a form is
never both. With `add-url-state`: a GET form to the page on screen that
changes only its declared query keys sets the signals without a fetch.

Rejected: leaving GET forms to the browser. A search box is the most common
form and its destination is a page: a document load loses the in-place
behavior for nothing.

### 9. Tests

Node tests with the fakes of both drivers (`navigateApiFake.mjs`,
`navigateHistoryFake.mjs`): each row of the table in decision 2, `confirm`
stubbed to accept and refuse; `beforeunload` listener present only while
guarded; suspension after a confirmed navigation and for redirects; replace
and noscroll for links and forms; the GET-form table. Go: `ConfirmLeave`
renders the marker with the message, generator errors (golden), markers and
protocol tables. Headless Chrome, once per driver: a dirty form, a link,
Cancel then OK; back in the Navigation API driver (with a user activation),
back in the History driver goes through; a GET search form in place; a tab
bar with `data-templstack-replace`.

## Risks / Trade-offs

- [`confirm` is modal and plain] It cannot be styled. → A styled dialog needs
  a hook with code, which this change rejects; the text is the author's.
- [Unguarded back in the History driver] → Stated in the docs and the spec;
  the driver serves browsers without the Navigation API only.
- [A GET form now navigates in place] A form whose response must load as a
  document (a download) → `data-templstack-reload` on it, as for links.
- [Data carrying `data-templstack-replace`] → It can only make a navigation
  replace or keep its position.

## Migration Plan

Additive; no regeneration needed except for templates that use
`ConfirmLeave`. Rollback: remove the listeners; nothing persists.

## Open Questions

All four are decided as recommended.

1. **In-place dialog: `confirm(message)` or a document load that lets the
   browser ask?** Options: A `confirm` with the author's message; B no
   message, document load (back and forward never asked). Recommended: A; it
   is the only one that can ask on back and forward. Affects: "Leave guard
   on navigations in place", `ConfirmLeave`'s second argument.
2. **Are server redirects guarded?** Options: never; always; only those
   that load a document. Recommended: never. The server accepted the work
   (a save that redirects); asking after it would ask about input already
   saved. Affects: "What the leave guard never asks".
3. **Back and forward when the event is cancelable: ask, or let them go in
   both drivers alike?** Options: ask in the Navigation API driver (drivers
   differ); never ask on traversals (drivers alike). Recommended: ask; most
   visitors run the Navigation API driver, and a back swipe is the commonest
   loss. Affects: "Leave guard on back and forward".
4. **GET forms in place by default, or only with an attribute?** Options:
   default (off with `data-templstack-reload`); opt-in. Recommended: default,
   as links. Affects: "GET forms followed in place".
