Chrome cases are those of `browser/e2e` `TestOptionsKeepTheChoiceInTheBrowser`;
Node tests are in `browser/test/morph.test.mjs`; bound cases are those of
`browser/e2e` `TestBoundSelectKeepsItsSignalInTheBrowser`.

## 1. The visitor's choice

- [x] 1.1 Options added around the choice leave it (cases `only`, `before`, `middle`, `after`, `several`, `listbox`, `disabledFirst`, `inGroup`, `newGroup`)
- [x] 1.2 A choice that moves, with or without its group, or is disabled, stays (cases `moved`, `movedDown`, `movedPastMarked`, `movedGroup`, `disabledChoice`, `disabledChoiceMarkStays`)
- [x] 1.3 An added option does not arrive selected by the parser and stays clean (Node `an option added to a select does not arrive selected by the parser, unless it carries selected`)
- [x] 1.4 Without a key, or with a repeated one, the choice stays at its position (cases `unkeyed`, `repeatedKey`)

## 2. The answer's `selected`

- [x] 2.1 A newly marked option is shown, the last of several (cases `newSelected`, `oldSelected`, `twoNewSelected`, `twoOldSelected`, `movedSelected`, `laterSelected`)
- [x] 2.2 One chosen before, or marked already, leaves the choice (cases `oldSelectedChosenBefore`, `sameSelected`, `movedPastMarked`, `shownMarkGone`, `shownMarkGoneChosen`, `markAboveChosen`, `markAboveChosenBefore`)
- [x] 2.3 A `multiple` select (cases `multiple`, `multipleSelected`, `multipleRemoved`, `multipleMarks`)

## 3. Else what a page loaded now shows

- [x] 3.1 A select never changed (cases `untouched`, `untouchedGroup`, `untouchedReordered`, `untouchedDisabledFirst`, `untouchedDisabled`, `untouchedPlaceholder`, `untouchedMarked`, `untouchedMarkMoved`, `untouchedMarkGone`, `untouchedShownMarkGone`, `untouchedMarkAbove`, `untouchedMarkAboveSecond`, `untouchedMarkAboveInGroup`, `untouchedTwoMarks`, `untouchedMark`, `untouchedListboxShownMarkGone`, `untouchedListbox`, `untouchedListboxMarkGone`, `untouchedMultiple`, `untouchedMultipleMarks`, `untouchedUnkeyed`)
- [x] 3.2 The chosen option removed (cases `removed`, `removedNewFirst`, `removedAll`, `removedReordered`, `removedDefault`, `removedDefaultChosenBefore`, `removedUnmarkedInLaterGroup`, `removedTwice`, `removedFirstChosenBefore`, `removedListbox`, `removedInGroup`, `removedGroup`)
- [x] 3.3 No attribute written where nothing has to change, and every select's attributes end as the answer's (cases `untouchedTwoMarks`, `untouchedMark`, `multipleMarks`)
- [x] 3.4 The shown option of an unmarked select is marked and unmarked; a removed choice leaves the marked one, chosen before or not (Node `the unmarked option a select shows is deselected unless it was chosen, and carries no mark after`, `the chosen option removed: the marked one is selected, also when it was chosen before`)
- [x] 3.5 A select the answer adds (cases `new`, `newDefault`; Node `a select the answer adds keeps what the parser selected`)

## 4. A select a signal writes

- [x] 4.1 A block or shard inside it adds an option above the shown one (bound cases `first`, `second`, `firstOneBlock`, `secondOneBlock`, `marked`, `valueAttribute`, `shardInside`)
- [x] 4.2 No option holds the signal's value (bound case `noOption`); a select without a binding follows the server (`unbound`)
- [x] 4.3 A bound select in a shard's answer (selects `shardA`, `shardB`)

## 5. The other controls and docs

- [x] 5.1 Text fields keep their live state, defaults are written (Node `value and checked attributes change defaults: a changed control keeps its state, an untouched one follows`, `selected attributes are defaults: written on kept options, an untouched select follows`; `browser/e2e` `TestMorphInTheBrowser`; `browser/test/runtime.morph.test.mjs` `the server resets a bound field of a scope signal the visitor left alone`)
- [x] 5.2 `docs/shardstate.md`: no test, read against the code
