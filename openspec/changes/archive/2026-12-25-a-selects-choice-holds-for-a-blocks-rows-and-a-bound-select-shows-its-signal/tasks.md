Row cases are those of `browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`;
bound cases are those of `browser/e2e`
`TestBoundSelectKeepsItsSignalInTheBrowser`; Node tests are in
`browser/test/runtime.blockRowsSelect.test.mjs` and
`browser/test/morph.test.mjs`.

## 1. Option rows rendered again alone

- [x] 1.1 The choice stays among moved, added and removed rows (cases `prepend`, `append`, `reverse`, `reverseFirst`, `otherRemoved`, `disabledChoice`, `listbox`, `inGroup`, `whole`; Node `the chosen row stays selected, one added above does not arrive selected`)
- [x] 1.2 A select never changed (cases `untouchedPrepend`, `untouchedAppend`, `untouchedReverse`, `untouchedRemoved`, `untouchedEmptied`, `untouchedPlaceholder`, `untouchedGroup`, `untouchedGroupRows`, `untouchedTwoLists`, `untouchedUnkeyed`, `untouchedWhole`, `untouchedOutside`)
- [x] 1.3 A select never changed, with marks, a list box and a multiple one (cases `untouchedMark`, `untouchedMarkMoved`, `untouchedMarkGone`, `untouchedMarkAbove`, `untouchedNewMarkAbove`, `untouchedListbox`, `untouchedMultiple`)
- [x] 1.4 The chosen row removed (cases `removed`, `removedNewFirst`, `removedAll`, `removedReordered`, `removedDefault`, `removedTwice`, `removedListbox`, `removedInGroup`, `removedGroupRow`, `removedMarkInLaterList`, `removedNewFirstInLaterList`)
- [x] 1.5 Removed after other options were chosen (cases `removedDefaultChosenBefore`, `removedFirstChosenBefore`, `removedChangedChosenBefore`, `removedMarkGoneInLaterList`; Node `the chosen row removed: the marked one is selected, though the visitor had chosen it before`)
- [x] 1.6 The chosen option removed outside the rows (cases `removedOutside`, `removedOutsideWhole`, `removedOutsideMarkGone`, `removedOutsideMarked`)
- [x] 1.7 Marked rows, multiple selects and rows without a key (cases `newSelected`, `oldSelected`, `oldSelectedChosenBefore`, `sameSelected`, `twoSelected`, `multiple`, `multipleRemoved`, `unkeyed`)
- [x] 1.8 The options end with the render's attributes, and an untouched or removed case shows what a page loaded now shows (the checks of every row case)

## 2. A select a signal writes

- [x] 2.1 The signal's option stays or wins over the render's marks (cases `boundFirst`, `boundSecond`, `boundMarkGone`, `boundOtherMarked`, `boundNewMarked`, `boundUnkeyed`, `boundGroup`, `boundOtherList`, `boundRowsAround`; bound cases `markGone`, `otherMarked`; Node `a select a signal writes keeps the option it showed when the rows lose its mark`, `a select a signal writes keeps the option it showed when the answer's marks take it, while it is there`)
- [x] 2.2 The signal's option arrives (cases `boundArrives`, `boundArrivesMarked`, `boundArrivesOtherMarked`, `boundFilled`, `boundArrivesWhole`, `oneWayArrives`, `boundGroupArrives`, `boundLaterList`, `boundRowsAroundArrives`; bound cases `arrives`, `arrivesMarked`; Node `a select a signal writes moves to the signal's option when that arrives, not from the visitor's choice`)
- [x] 2.3 The signal's option leaves, and returns, or no option holds the value (cases `boundGone`, `boundBack`, `boundNoOption`, `oneWayNoOption`; bound cases `noOption`, `oneWayNoOption`, the latter also as served and as the page started)
- [x] 2.4 A one-way `value` (cases `oneWayChosen`, `oneWayChosenGone`, `oneWayChosenArrives`, `oneWayChosenArrivesMarked`, `oneWayChosenBack`, `oneWayBack`)
- [x] 2.5 Two options of one value, and an option whose value changes (cases `twinShown`, `twinArrives`, `valueMoves`, `valueFollowed`, `valueLeft`)
- [x] 2.6 The signal changes in the update that renders (cases `changedArrives`, `changedLeft`, `changedOneWay`, `changedRowsAround`, `changedAround`, `changedAroundChosen`, `changedAroundOneWay`)
- [x] 2.7 A form reset in the update (case `scriptReset`)
- [x] 2.8 A `value` attribute alone is no signal's (cases `strayArrives`, `strayPrepend`, `strayMarked`, `strayChosen`; Node `a value attribute alone, which HTML ignores on a select, is no signal's`, `a value attribute without its binding leaves the select unbound: it follows the answer's marks`)
- [x] 2.9 Every bound row case shows its signal's value, or names why not (the checks of every bound row case)
- [x] 2.10 An option a render left showing under a one-way `value` gives way to the signal's (cases `oneWayLeftByPosition`, `oneWayLeftWritten`, `oneWayLeftTwice`, `oneWayLeftTwoLists`)
- [x] 2.11 A choice made while the signal's option is gone stays, and the accepted gap (cases `oneWayLeftThenChosen`, `oneWayGoneThenChosen`, `oneWayLeftAndBack`)

## 3. Docs

- [x] 3.1 `docs/bindings.md`, `docs/shardstate.md`: no test, read against the code
