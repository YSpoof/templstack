# Tasks

- [x] 1.1 A popover and a dialog whose new render is `hidden` stay closed; one rendered shown opens again; one the new page opened itself is left (`browser` `carryView.test.mjs`)
- [x] 1.2 In Chrome, a refresh that renders a toast `hidden` leaves it closed (`browser/e2e` `refreshhidden_e2e_test.go`)
- [x] 2.1 `ui.CopyTextOf` copies an element's text trimmed, and the value of an input or a textarea as it is (`browser` `device.copyTextOf.test.mjs`)
- [x] 2.2 It reads the element of a captured ref, and is false for an element not in the page, a refused write and a page without a clipboard (`browser` `device.copyTextOf.test.mjs`)
- [x] 2.3 It translates for a ref, an element by id, a condition and an Effect function; it is refused in a reactive expression, a nested literal, a package function and after the event was handled (`internal/transpile` `TestCopyTextOf`, `testdata/rejected/copytextof.go`)
- [x] 2.4 On the server it panics, as `ui.CopyText` does (`ui` `TestCopyTextOfPanicsOnTheServer`)
- [x] 2.5 The docs describe it (`docs/browsercalls.md`, `docs/refs.md`, `docs/expressions.md`, `docs/reference.md`)
- [x] 3.1 No `templstack:content` when every element a shard's event listed was removed by a listener, or the answer has no element; one lists what is left (`browser` `contentEvent.none.test.mjs`)
- [x] 3.2 No event of any cause when all its elements are out of the page; one element in the page is listed; a block whose elements were removed before the update ends dispatches none, and the next update is announced (`browser` `contentEvent.none.test.mjs`)
- [x] 3.3 The docs say when the event does not fire (`docs/reference.md`, `docs/scripts.md`)
