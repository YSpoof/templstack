## 1. URL state leaves the frame

- [x] 1.1 Text, attribute, class toggle, style value, input value, checkbox, rewritten derived value and a handle's `Use` share a digest across addresses; what else differs still counts (`ui` `TestFrameDigestLeavesURLStateOut`)
- [x] 1.2 The entry is identity, type and binding, without a named visitor too; whole for a shard's argument and after a `Set`, live state's too (`internal/render` `TestFrameTableURLState`)
- [x] 1.3 Which captures a marker's span is left out for; a derived value not rewritten counts (`internal/render` `TestFollowed`)
- [x] 1.4 The binding counts: key, initial value, `flag`, `shared`, `render`; a `State` and a snapshot differ (`ui` `TestFrameDigestCountsTheBinding`)
- [x] 1.5 A snapshot counts by its initial value (`ui` `TestFrameDigestOfASnapshot`)
- [x] 1.6 A page's `Set` of a shared key leaves the layout's frame (`ui` `TestFrameDigestOfASharedHandle`)
- [x] 1.7 Live state, a live resource and a live shard beside URL state count for no named visitor only (`ui` `TestFrameDigestURLStateBesideLive`)
- [x] 1.8 A block's body on URL state counts for every visitor, plain reads and `State`s of the request too (`ui` `TestFrameDigestOfABlockOnURLState`)
- [x] 1.9 Live state beside URL state still cuts a block for a named visitor (`ui` `TestFrameDigestOfABlockOnLiveAndURLState`); a marker inside a counted block is cut (`TestFrameDigestOfAMarkerInACountedBlock`)

## 2. What still counts

- [x] 2.1 Plain Go reads, a shard's and a resource's argument, a bound select and textarea, a `Set` on the server (`ui` `TestFrameDigestKeepsURLStateReads`)
- [x] 2.2 A navigation between two keys keeps the layouts, and replaces the body for a plain read (`ui` `TestNavigationKeepsALayoutOfURLState`)
- [x] 2.3 A span over a signal the server `Set`, directly or through a derived value, beside URL state and live state (`ui` `TestFrameDigestCountsASetCapture`; `internal/render` `TestFollowed`)
- [x] 2.4 A span with a form whose outcome the page shows (`ui` `TestFrameDigestCountsAFormsValues`; `internal/render` `TestFollowedForm`)
- [x] 2.5 A live block's body over a signal the server `Set` and over a form's outcome (`ui` `TestFrameDigestCountsASetCapture`, `a block after the Set`; `TestFrameDigestCountsAFormsValues`, `live state in a block`)

## 3. A kept layout in the browser

- [x] 3.1 Link, back, a write by the layout's box, typing ahead, a view's render (`browser/test/navigate.layoutKey.test.mjs`)
- [x] 3.2 Chrome, four modes: a followed key keeps the layout, a key read in Go replaces the body (`internal/browsercases` `TestLayoutBoxWritesARenderKey`)
- [x] 3.3 The example's filter box (`examples/page_modes` `TestTypingRendersTheReportAgain`)

## 4. The note of a key

- [x] 4.1 Which of 27 shapes of use the frame counts (`internal/templgen` `TestLayoutFrameCountsAKey`)
- [x] 4.2 A shared handle's key that layouts follow, and one a layout reads (`internal/templgen` `TestSharedKeyLayoutWrites`, `TestPageWritesLayoutKey`)
- [x] 4.3 The note's words (`cmd/templstack` `TestRenderKeyWriteNotes`, `TestExamplesExplainAll`)
