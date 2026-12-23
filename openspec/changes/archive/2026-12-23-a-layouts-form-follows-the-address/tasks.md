## 1. The frame

- [x] 1.1 The frame digest leaves out the address in the `action` of a form without `ui.Action`, for every visitor (`ui` `TestFrameDigestLeavesAFormsAddressOut`)
- [x] 1.2 The rest of the form counts, that it has an `action` included, and so does an `action` written by hand (`ui` `TestFrameDigestCountsTheRestOfAForm`, `TestFrameDigestCountsAWrittenAction`)

## 2. The runtime

- [x] 2.1 The actions are written after a region swap; a form with `ui.Action` and a hand-written form stay (`browser/test/navigate.formAction.test.mjs`: `a region swap writes the kept forms' actions for the address shown`)
- [x] 2.2 The actions are written after a change of URL state alone, by a link or a write (`browser/test/navigate.formAction.test.mjs`: `a change of URL state alone writes the actions of the layouts' and the region's forms`, `a write of URL state to the address writes the actions`, `a write of URL state before the navigation is installed writes the actions`)
- [x] 2.3 An `action` that neither the server nor the runtime wrote stays (`browser/test/navigate.formAction.test.mjs`: `an action the server did not write is left alone`; `browser/test/navigate.formActionKept.test.mjs`: `an action a script wrote stays, with the form's own _form too; the runtime's own is written again`, `the server's action under a path prefix the address has is the server's`)
- [x] 2.3.1 The server's `action` is known as its own when a script cleaned the address before the page was bound (`browser/test/navigate.formActionKept.test.mjs`: `the server's action stays the server's when a script cleaned the address before the page was bound; one to another path is the script's`)
- [x] 2.4 The forms in elements kept across a swap of the body, and in one that waited for a Component island, are written (`browser/test/navigate.formActionKept.test.mjs`: `a form in an element kept across a swap of the body gets the new page's address`, `a form in a kept element that waits for a Component island gets the page's address`; `browser/e2e` `TestKeepAcrossNavigationInTheBrowser`)
- [x] 2.5 The forms in templates and in open shadow trees are written (`browser/test/navigate.formActionKept.test.mjs`: `the forms in templates and in open shadow trees follow the address, nested ones too; a closed tree is not reached`)
- [x] 2.6 A form a layout's block writes during a redirect gets the redirect's address (`browser/test/navigate.formActionKept.test.mjs`: `a form a layout's block writes during a redirect gets the redirect's address`)

## 3. In a browser

- [x] 3.1 A layout with forms stays across navigations, its `State` with it, and the browser's own submit reaches the page on screen (`internal/browsercases` `TestLayoutFormFollowsTheAddress`: `apiServer`, `apiView`, `historyServer`, `historyView`)

## 4. Docs

- [x] 4.1 `docs/layouts.md`, `docs/forms.md` ("Where a form posts") and `docs/urlstate.md`: no test, read against the code
