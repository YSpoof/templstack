Node tests are in `browser/test/navigate.navigationMark.test.mjs`, each under
both drivers (`history:`, `api:`) unless it is named whole.

## 1. The mark

- [x] 1.1 Set before the swap's first change with the navigation's types, whatever the transition attribute (`each swap is marked with its types from its first change (transition mark …)`)
- [x] 1.2 `ui.Go` and a redirect answer that navigates set it (`ui.Go and a redirect answer that navigates are marked`)
- [x] 1.3 CSS matches it as the content is inserted, with no view transition (`browser/e2e` `TestNavigateMarkWithoutTransition`)

## 2. Its removal

- [x] 2.1 Two frames after the swap (`the mark is removed two frames after the swap`)
- [x] 2.2 After 200 ms where no frame comes, the content styled first (`where no frame comes the mark is removed after 200 ms, the new content styled first`)
- [x] 2.3 At the view transition's end (`in a view transition the mark stays until it has finished`)
- [x] 2.4 A transition never started (`a transition the browser never starts leaves the mark to the frames`)
- [x] 2.5 An older navigation leaves a newer one's (`an older navigation's frames leave the newer one's mark`, `an older transition's end leaves the newer navigation's mark`)

- [x] 2.6 A swap that throws (`a swap that throws releases the mark after its frames`, `… with its transition`)
- [x] 2.7 A refused and a skipped transition (`where the browser refuses both forms of a transition the frames remove the mark`, `a skipped transition removes the mark, skipped before its update or during the animation`)
- [x] 2.8 A traversal the browser animated (`a traversal the browser animated itself is marked`)
- [x] 2.9 A swap of the page region alone (`a swap of the page region alone is marked`)

## 3. What does not set it

- [x] 3.1 A navigation superseded before its swap (`a navigation superseded before its swap marks nothing`)
- [x] 3.2 A fragment and a refresh (`a move to a fragment and a refresh mark nothing`)
- [x] 3.3 A write of URL state or of a render key (`a write of URL state and the render a render key asks for mark nothing`)
- [x] 3.4 A move of a render key (`a move, a Set of a render key, marks nothing`)
- [x] 3.5 URL state the browser follows (`a link that changes only URL state the browser follows, and back from it, mark nothing`)
- [x] 3.6 A navigation the leave guard keeps the page from (`a navigation the visitor keeps the page from marks nothing`)
- [x] 3.7 A shard's update (`a shard's update marks nothing`)

## 4. The attributes of `html`

- [x] 4.1 Neither copied nor removed by the swap (`a navigation never copies the mark between the pages`, `the sync of html's attributes keeps the runtime's mark and copies none`)
- [x] 4.2 The other attributes written as before (`browser/test/navigate.htmlHandlers.test.mjs` `a destination whose html element has the same handler is shown in place`; `browser/test/navigate.pending.test.mjs` for `data-templstack-pending`)

## 5. Lists and docs

- [x] 5.1 The name among the protocol's (`browser/testdata/protocol.json`), the one write among the scanned ones (`browser/test/trusted.scan.test.mjs`)
- [x] 5.2 `docs/transitions.md` "Without a view transition", `docs/reference.md`, `docs/navigation.md`: no test, read against the code
