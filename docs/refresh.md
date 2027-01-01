# Refreshing the page

How the page on screen is fetched again and swapped in place, keeping what
the visitor entered (`browser/navigatePage.js`, `browser/carry.js`,
`browser/carryView.js`, `openspec/specs/client-navigation/`).

`ui.RefreshPage()`, in an event handler, a trigger or an `Effect` function,
fetches the page on screen again and swaps it in place: the server renders it
afresh, while what the visitor entered stays in the browser. It is
`router.refresh()` of Next.js and `invalidateAll()` of SvelteKit. A procedure,
or a form's function that stays (`cx.Stay`), calls `cx.RefreshPage()`: its
answer carries `X-Templstack-Refresh-Page: 1`, and the page is refreshed in
place of the shards `cx.Refresh` named. `cx.Redirect` wins over it; a form
that does not stay goes to its destination, and one submitted without
JavaScript loads its page anyway.

```go
var setLanguage = ui.NewProc1("app.setLanguage", func(cx *ui.Cx, lang string) struct{} {
	ui.SetCookie(cx, "lang", lang, 365*24*time.Hour)
	cx.RefreshPage() // layout, texts, <html lang> and title from one fetch
	return struct{}{}
})
```

The page is fetched as a navigation fetches it, never taken from the pages
fetched ahead, which are forgotten, and swapped as a navigation swaps it: the
head region or the title, the `html` element's attributes, the body (the page
region alone when the layouts are the same, and their state survives:
`docs/layouts.md`), kept elements, bindings started anew. No history entry is added, the address and
the scroll position stay, the leave guard is not asked, `templstack:leave` is
not dispatched and no view transition runs; `templstack:navigate` fires with
`refresh: true`.

Something is kept only in a page of the same visitor, or when the page left is
still no one's (typed while signed out, then signed in elsewhere): the visitor's
tag decides. It is the one the page on screen sends now: the one it was rendered
with (`data-templstack-visitor`, `docs/layouts.md`), until a sign-in that stays
on the page or a renewal gives it another (`docs/visitorcheck.md`). So what A
typed after signing in on a page rendered for no one is kept in A's page and
never put into B's. In another visitor's
page, the session changed in another tab or ended meanwhile, only the scroll
is, so what one visitor typed is not put into another's form. A page whose
session became another visitor's is refused what it asks to do and offers this
refresh itself, and one that got the other's content is replaced whole, with
nothing typed kept, whoever is signed in by then: `docs/visitorcheck.md`. The tag stands for
a session or a name, not for a person, so mind three cases:

- An application with a session cookie of its own that never calls
  `ui.SnapshotVisitor` has no tag on any page. The rule cannot tell its
  visitors apart, and everything is kept, also in another visitor's page: call
  `ui.SnapshotVisitor` (`docs/securitystorage.md`, "Snapshots").
- With `ui.StartSession` the tag comes from the session, not the account. A new
  session over another stands for another person (`docs/sessions.md`), so a
  refresh after that drops the typed text, the open dialog and the focus. After
  `ui.RenewSession`, for the same person, the page that asked keeps them; the
  other open tabs drop them, and so does that page when the answer that renews
  refreshes it too (`cx.RefreshPage`). An application that renews names
  the visitor with `ui.SnapshotVisitor` by a value that survives the renewal: a
  random one made at sign-in and copied to the new session, never a user id.
  Development mode reports once that this name replaces the session's: here that
  is meant.
- A switch of tenant that keeps the session's id keeps everything: start a new
  session, or name the visitor per tenant.

On a shared computer, text typed into a signed-out page goes into the page of
whoever signs in next.

What is kept, then: what the visitor entered into a control with a two-way binding
(`Bind`, `BindField`, `BindAt`, `BindGroup`, a `details` bound to a bool) that
has an `id`, when the new page has a control with that `id` and the same kind
of binding, and the server rendered the same value for it as before. Give such
controls an `id`; a row's control takes one from the row's key
(`id={ "task-" + strconv.Itoa(task.Key) }`), so a list that changed on the
server keeps each value on its own row. A write a `Lazy` or `Debounce` field
still holds back is made first, also one typed while the page was fetched.
An open `<dialog>` or a shown popover whose `id` no other element has stays
open, in a page of the same visitor or when the page left named none: the new page's element with that `id` and tag is opened the same way
(`showModal`, `show`, `showPopover`; in document order, firing the browser's
`toggle`, no `close`), unless the new page's code opened it or the new page
does not render it (under a `hidden` element or in a closed `<details>`).
Focus and selection return, under the same condition, to the element with the
same `id`, also in that dialog (the render after a write of a render key also finds a field without
one: `docs/urlstatewrites.md`, "Writing a render key"). Of auto popovers that are not nested in the document, only the last
stays: reopened, they have no invoker. A dialog's `on.Toggle` handler runs
when the refresh opens it again, so one that calls a procedure which
refreshes the page loops, held by the brake to one refresh a second.

A form in a dialog whose function stays and refreshes the page
(`cx.Stay()`, `cx.RefreshPage()`) leaves the dialog open: emit an event
(`cx.Emit("note:saved")`) and close the dialog in its handler
(`on.Window(on.Event("note:saved", func() { dialog.Close() }))`), or in an
`on.Flash` handler. The answer's events and flash are handled when it
arrives, before the new page, whose fetch takes one more round trip.

An `id` that repeats on the page is not carried, and one that comes from a
position (`row-2`) puts a value on another control when rows move: ids must be
unique and come from the data. A value the server renders unchanged stays too,
as a field left empty after a procedure saved it: set its signal in the
handler. A control the new page renders disabled or read-only, and a select
that no longer has the option, keep the server's value.

Not kept, the server's value shows instead:

- anything but the scroll, in another visitor's page: also after a renewal of
  the session that the page was not told of, though the person is the same;
- a control without an `id`, or without a binding;
- a control the server rendered another value for: the server changed it on
  purpose;
- state that handlers set: set it again, or keep it in the address with
  `Query` or on the server. Open dialogs and popovers are the exception
  (above), not the signals that follow them; one the new page renders
  `hidden` (a toast whose state went back to its start) is not opened
  again. A dialog closed before the new
  page arrives stays closed: call `dialog.Close()` right after the call that
  refreshes (`save.Call(x); dialog.Close()`). After a second call it may
  never run: the page that arrives first ends the handler, and the dialog
  opens again. An unbound `<details>` shows as the server renders it: bind
  it to a bool;
- a `Defer` or `Lazy` shard not loaded yet when the refresh ends;
- the scroll of a scrolled container inside the page: only the page's own
  scroll is put back;
- optimistic guesses.

A refresh that arrives while a navigation in place is under way is dropped: the
navigation shows a fresh page. A refresh that a navigation aborted is lost, also
when the visitor then cancels that navigation. A page that cannot be shown in
place (another head, a `noscript` outside the head, another build), or a failed
fetch, is reloaded as a document after the leave guard asks, and what was
entered is lost; a visitor who stays ends the refresh. Before navigation runs a
refresh is that reload; a failure once the new page is in reloads without the
question, since the old page is gone. A redirect answer is followed as a
replace, nothing kept. Of two refreshes the later wins. A page that refreshes
itself again and again (a kept value or an `on.Mount` handler calls a procedure
that refreshes) is slowed after five refreshes in a row to one a second, said
once in the console.

Prefer a shard's refresh (`cx.Refresh`, `docs/shards.md`) when one part of the
page changed: it keeps everything else as it is, handler state included; a
live shard (`docs/liveshards.md`) when the server should push the change.
Refresh the page when what changed is everywhere, as the language
(`examples/language`).
