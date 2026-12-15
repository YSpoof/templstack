# Tasks

## 1. The scroll jump

- [x] 1.1 Reproduce in headless Chrome first: `examples/language` Chrome test, page taller than the window, scrolled to 150, refresh with the focus in the open modal dialog's field, in a field near the top, in a box far below, and nowhere; scrollY before, at `templstack:navigate` and after (fails before the fix)
- [x] 1.2 Find the cause in Chrome (scroll anchoring during the blur of the removed body's focused element; design.md decision 1)
- [x] 1.3 carry.js `noteScroll` and `rescroll`, called by `refresh`; fake DOM `scrollingElement` and `scrollTo`; node test of a scroll moved by the swap
- [x] 1.4 Shard update checked in Chrome: no jump, nothing changed

## 2. Open dialogs and popovers

- [x] 2.1 Fake DOM: `showModal`, `show`, `close`, `showPopover`, `hidePopover`, `:modal` and `:popover-open`, throwing as browsers do
- [x] 2.2 carry.js `noteOpen` and `reopen`; `refocus` sets the selection on an element focused already; `refresh` notes at the swap and reopens after the mount handlers, before the focus
- [x] 2.3 Node tests: modal, non-modal and popover reopened; no id, repeated id, element gone, other tag, popover attribute gone stay closed; opened by the new page not opened again; focus and text inside the reopened dialog; mount handler after a queued update; save and close ends closed
- [x] 2.4 `examples/language`: the note dialog saves through a procedure that refreshes; Chrome test: open, modal, text, focus, selection, scroll, no close event; save and close ends closed

## 3. Docs

- [x] 3.1 `docs/navigation.md` Refreshing the page (now `docs/refresh.md`); `docs/refs.md` pointer; `examples/language/README.md`; every touched file under 800 lines
- [x] 3.2 `openspec validate --all --strict`, `scripts/test.sh -count=1`, `scripts/e2e.sh -count=1`

## 4. After the audit

- [x] 4.1 A header rule for one path covers it followed by `%2F` again (the exclusion dropped headers from a page a mux beside the tree serves); tests through `ui.Rules` alone and with a mux beside it; `docs/routing.md`
- [x] 4.2 `rescroll` with `behavior: "instant"`, falling back to two numbers; fake DOM records and can refuse the options; node tests
- [x] 4.3 Not rendered dialogs and popovers stay closed; a kept modal dialog moved without `moveBefore` is modal again; fake DOM removing steps and closed `<details>`; node tests
- [x] 4.4 Node test: a form in a dialog that stays and refreshes leaves it open; a handler of the answer's event closes it before the swap; docs
- [x] 4.5 `carryView.js` (`noteView`, `restoreView`) split from `carry.js`; `refocus` without `restoreFocus`; imports table; `TestCanonicalTable` for the generated helper
- [x] 4.6 `docs/refresh.md` out of `docs/navigation.md`; references
