# Proposal

## Why

An application that refreshes the page (`ui.RefreshPage()`,
`cx.RefreshPage()`) while a modal dialog is open reported two things. The
dialog is closed after the swap, as the new body's dialog has no `open`, so
focus cannot return by id into it: the application found the dialog in the
old, detached body on `templstack:navigate`, opened it again and focused by
id. And with the focus inside the dialog, `scrollY` jumped to the end of the
page during the swap, before `templstack:navigate`, though a refresh keeps
the scroll position.

## What Changes

- A refresh notes the scroll position of the document's scrolling element
  before the swap and puts it back after the new page is bound and the focus
  restored, when it moved (the defect, below).
- A refresh notes each open `<dialog>`, modal or not, and each shown popover
  whose non-empty `id` no other element has, and opens the new page's
  element with that `id` and tag the same way (`showModal`, `show`,
  `showPopover`), in document order, unless the new page's code opened it
  already; then focus returns by id, also into the reopened dialog.
- The dialog's state at the swap decides: a handler that saves and closes
  (`save.Call(x); dialog.Close()`, `save` answering `cx.RefreshPage()`) ends
  closed.
- A dialog the new page does not render stays closed; a kept modal dialog
  stays modal. A form in a dialog that stays and refreshes leaves the
  dialog open unless a handler of its answer's event or flash closes it.
- Only a refresh; a navigation carries no open dialog. An unbound `<details>`
  is not part of it. No new public API.
- `examples/language` gains a note dialog; `docs/refresh.md` (moved out of
  `docs/navigation.md`) and `docs/refs.md`.

## Capabilities

### Modified Capabilities

- `client-navigation`: what a refresh keeps gains open dialogs and popovers;
  the scroll position stays also when the swap moved it.

## Impact

`browser/carry.js`, `browser/carryView.js`, `browser/navigatePage.js` (`refresh`), node tests and the
fake DOM (`browser/test`), `examples/language`, docs.
