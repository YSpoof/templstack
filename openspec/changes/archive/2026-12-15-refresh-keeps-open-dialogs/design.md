# Design

## Context

A refresh (navigatePage.js `refreshNow`) fetches the page, swaps it as a
navigation does (`swapPage`: the new body is inserted before the old one,
kept elements move, the old body is removed), binds it through runtime.js
`startPage` (collect, dispose, start, apply) and then, in `whenFlushed`,
restores the focus by id and announces `templstack:navigate`. The values of
bound controls are carry.js's; what is kept of the view (open dialogs and
popovers, focus, scroll) is carryView.js's: `noteView` before the swap,
`restoreView` after it.

## Decisions

1. **The scroll jump, as observed.** Headless Chrome 159, window 800x400,
   page 3000 px tall, scrolled to 150. Chrome dispatches `blur` on the focused
   element of the old body while `removeChild` removes that body, the new
   body already in above it. A listener that reads the layout there (the
   page's, an extension's; in the test the script's own) makes Chrome lay out
   both bodies: scroll anchoring keeps the anchor of the old body in place
   and shifts the scroll by the new body's height (150 -> 3158); the removal
   then clamps it to the end of the page (2759). `overflow-anchor: none` on
   the html element removes the jump; a blurred page, or one where nothing
   reads the layout during the blur, shows none. The modal dialog is not part
   of the cause: a focused field anywhere on the page jumps the same way.
   What read the layout in the reporting application is not known.
   The fix: a refresh notes the scrolling element's position before the swap
   and puts it back, if it moved, after the new page is bound, dialogs are
   reopened and focus is restored, before the event, in the same task (no
   frame shows the jump). It scrolls with `behavior: "instant"`, so a page
   with `scroll-behavior: smooth` does not animate back from the jumped
   position; an engine that refuses the options object gets `scrollTo(left,
   top)`. Only the scrolling element is put back, not a scrolled container
   inside the page. Blurring before the swap was not chosen: it covers
   one trigger only and would drop the focus of a kept element without an id.
   A shard's update was checked in Chrome the same way (focused field removed
   by the morph, a blur listener reading the layout): no jump; nothing
   changed there (`restoreFocus` already uses `preventScroll`).
2. **What is noted.** At the swap, in the same task: each `dialog` with the
   `open` attribute (`showModal` when it matches `:modal`, else `show`) and
   each element matching `:popover-open` (`showPopover`), whose non-empty id
   occurs once in the document. A selector the browser does not know counts
   as not matching.
3. **Order.** The top layer's order cannot be read; the elements are opened
   in document order. A modal dialog opened after a popover that precedes it
   in the document closes that popover (`showModal` hides auto popovers that
   are not its ancestors), and of two modal dialogs the later in the
   document ends on top.
4. **When they open.** In a microtask queued after the swap, so the new
   page's `on.Mount` handlers (a microtask after the binding pass,
   triggers.js) ran, and then in `whenFlushed`, so effects ran: an element
   open by then is left alone. Then focus returns by id; opening a modal
   dialog focuses its first field with the caret at the end, so `refocus`
   sets the noted selection also on an element that has the focus already.
   Then the scroll (decision 1), then the event. Errors of the calls are
   caught: the element stays closed.
5. **Save and close.** Sequence in procedure.js: the call's answer arrives;
   `queueMicrotask(refreshPage)` is queued; the call returns its value, and
   the handler's code after `await save.call(...)` resumes a few microtasks
   later. The refresh's microtask starts the page fetch and awaits it; the
   handler's `dialog.close()` runs in the same task as the answer, long
   before the fetch is answered (a network round trip, a later task); the
   swap then finds the dialog closed. Verified in a node test (the page
   request held, the order `closed`, `swapped`) and in Chrome
   (`examples/language`: the dialog ends closed, the note saved). The rule
   that keeps it: the state at the swap decides. Code after a second awaited
   call (`save.Call(x); other.Call(); dialog.Close()`) resumes after that
   call's own answer, which may come after the swap: the old page's disposal
   then stops the handler (procedure.js aborts a released owner's call), the
   dialog was open at the swap and opens again. This is read from the code,
   not tested.
6. **The two-call trap.** The docs say it in these words: a dialog closed
   before the new page arrives stays closed: call `dialog.Close()` right
   after the call that refreshes; after a second call it may never run, the
   page that arrives first ends the handler, and the dialog opens again.
7. **A form in a dialog.** A form inside a modal dialog, submitted in place,
   whose function answers `cx.Stay()` and `cx.RefreshPage()`: form.js
   handles the stay answer by resetting the form, calling `refreshPage()`
   (which starts the page fetch), ending pending, then dispatching the
   answer's flash (`on.Flash` handlers) and its events (`cx.Emit`, window
   listeners such as `on.Window(on.Event(...))`), all in the task of the
   answer. No handler of the page closes the dialog, so it is open at the
   swap and opens again. What closes it with what exists: the function
   emits an event (`cx.Emit("note:saved")`; an application event name needs
   `-`, `:` or `.`) and the page closes the dialog in its handler, or an
   `on.Flash` handler does. Both run before the swap, which waits for the
   page fetch's round trip. Verified in a node test under both drivers (the
   page request held; order `saved`, `swapped`; the dialog closed after,
   open again without the handler).
8. **What is not opened again.** A dialog or popover the new page does not
   render: its parent fails `checkVisibility()`, or it is the content (not
   the summary) of a closed `<details>`. `showModal` on such a dialog makes
   the page inert with nothing on screen (the dialog has no box under a
   `display: none` ancestor or in a closed details' content). Without
   `checkVisibility` the parent counts as rendered.
9. **A kept modal dialog without `moveBefore`.** A `Keep()` element moved
   with `insertBefore` is removed first; the dialog's removing steps take it
   out of the top layer and end its modality, while `open` stays. It would
   then count as opened by the new page and stay open but not modal. The
   noted entry keeps the element: when the same node is found, was modal,
   and is open but not modal, `open` is removed (no `close` event; the
   dialog is not modal, so nothing stays blocked) and `showModal` runs.
   Seen with the fake DOM, which follows the removing steps; with
   `moveBefore` the dialog stays in the top layer and is left alone.
10. **Popovers and toggle handlers.** Of auto popovers that are not nested
    in the document, only the last stays: each `showPopover` closes the
    others, and reopened ones have no invoker. A dialog's `on.Toggle`
    handler runs when the refresh opens it again; one that calls a
    procedure which refreshes the page loops, held by the brake to one
    refresh a second.
11. **Only a refresh.** A navigation's swap does not note dialogs. Unbound
   `<details>` are not carried; a bound one is, through its binding.

## Risks

- A signal that tracks a dialog's state (`open` set by the handler that
  opened it) keeps the server's value while the dialog opens again.
- Ids must be unique on both pages, as for carried values.
