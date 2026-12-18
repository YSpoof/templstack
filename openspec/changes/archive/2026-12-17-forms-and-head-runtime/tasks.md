# Tasks

- [x] 1 The browser's form action, the server's twin (`internal/render` `TestFormActionTable`; `browser/test/formAction.test.mjs`: "the action is the server's for each case of formaction.json", "each target that is not raw is what a browser's location holds", "an empty search is no query")
- [x] 2 Forms and raw HTML in a render the browser makes (`ui` `TestFormRenderTable`; `browser/test/formRender.test.mjs`, all its tests)
- [x] 3 `formRender.js` loads only where used (`ui` `TestFormsImportOnlyWhereUsed`; `browser/test/formRender.lazy.test.mjs`)
- [x] 4 Member `d`, the descriptors of a page's forms, and the view's handles (`internal/render` `TestFormMember`, `TestFormMemberForABrowserView`, `TestFormDescriptorMarker`; `ui` `TestViewHandlesForms`, `TestViewNavigationFormDescriptors`)
- [x] 5 Member `o`, the outcome of a failed submission (`internal/render` `TestOutcomeMemberLeavesSecretsOut`, `TestOutcomeMemberLeavesStoredOut`; `ui` `TestOutcomeMemberOnPage`)
- [x] 6 The table's members together (`internal/render` `TestTableLiveViewFormMembers`; `browser/test/signalTable.members.test.mjs`)
- [x] 7 A view's forms are placed at navigation (`ui` `TestViewNavigationFormPlaced`, `TestViewNavigationLiveReadAndForm`)
- [x] 8 `ui.NotFound` on a view navigation (`ui` `TestNotFoundInView`)
- [x] 9 The head region in two parts, the merge equal to the whole (`ui` `TestFrameDocumentHeadSplit`, `TestMergeHeadSplitEquivalence`, `TestHeadMergeTable`)
- [x] 10 The browser's head of a view navigation (`browser/test/viewHead.test.mjs`, `viewHead.navigate.test.mjs`, `viewHead.load.test.mjs`, `navigate.viewCheckHead.test.mjs`)
- [x] 11 Islands in a view (`browser/test/blockIsland.test.mjs`, `blockIsland.navigate.test.mjs`, `blockIsland.live.test.mjs`, `blockIsland.check.test.mjs`; `rx/ref` `TestIslandsTwins`)
- [x] 12 URL state and a storage signal in a view (`browser/test/blockIsland.state.test.mjs`: the four tests)
- [x] 13 Documentation: `docs/forms.md`, `docs/pageviews.md`
