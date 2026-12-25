## 1. As the page starts and when bound anew with the value unchanged

- [x] 1.1 A select bound with `Bind` is not written and keeps its signal (Node `as the page starts, a select whose options hold none of the value is left alone`)
- [x] 1.2 So is one bound one way, page state and storage signals; its `value` attribute holds the value (Node `as the page starts, a select bound one way whose options hold none of the value is left alone`; `browser/e2e` `TestBoundSelectKeepsItsSignalInTheBrowser`, cases `oneWayNoOption`, `oneWayMarked`, `oneWayStored`, `oneWayStoredMarked`)
- [x] 1.3 Bound anew with the value unchanged, a choice stays (`TestOptionRowsKeepTheChoiceInTheBrowser`, cases `oneWayBoundAnewSame`, `boundAnewSame`)

- [x] 1.4 A one-way value computed again keeps the choice where no option holds it, and a held value shows its option (Node `a value written one way that is computed anew and stays the same leaves the visitor's choice, but where an option holds it`)
- [x] 1.5 A shard answer's mark for another value does not show, and a choice stays through it (`browser/e2e` `TestBoundRowsAnswerMarksAnOldValueInTheBrowser`)

## 2. A value no option holds after the start

- [x] 2.1 The server's option shows, also in place of a choice, and the signal keeps the value (`TestBoundRowsShowTheSignalInTheBrowser`, cases `gone`, `goneAgain`, `goneChosen`, `noneChosen`, `chosenGoneBack`, `disabledFirst`, `marked`, `markedChosen`, `markedWritten`; Node `after the start a value no option holds shows the server's option, and the signal keeps it`)
- [x] 2.2 What is enabled, and whose mark counts (`browser/e2e` `TestBoundRowsIgnoreTheMarkOfAnOldValueInTheBrowser`; Node `the mark on the option of the value the server rendered is no author's`)
- [x] 2.3 A list box (cases `listbox`, `listboxChosen`, `listboxMarked`)
- [x] 2.4 The same update changes the options (cases `goneAdded`, `goneRemoved`, `goneMarked`)
- [x] 2.5 A select bound anew to such a value (`TestOptionRowsKeepTheChoiceInTheBrowser`, cases `oneWayBoundAnew`, `oneWayBoundAnewAround`, `boundAnew`, `boundAnewRow`; Node `runtime.boundRows.test.mjs`)

- [x] 2.6 A mark counts as the binding's by the last render of the select itself (`TestBoundRowsShowTheSignalInTheBrowser`, cases `markedWritten`, `markedHeld`)
- [x] 2.7 A choice a handler takes back at once gives way (Node `a choice a handler takes back at once gives way to the server's option`)

## 3. While no option holds the value

- [x] 3.1 A select without a choice follows its options, a choice stays (cases `goneThenAdded`, `startNone`, `startMarked`, `markMoves`, `markMovesOther`, `goneThenChosen`, `startChosen`; rows `oneWayNoOption`, `boundNoOption`, `oneWayNoOptionMarked`, `valueLeft`)
- [x] 3.2 The value's option shows as it arrives (cases `arrives`, `arrivesWritten`, `arrivesAtOnce`, `goneBack`; rows `oneWayArrives`, `oneWayBoundAnewArrives`, `boundAnewArrives`; `browser/e2e` `TestBoundRowsLeftOptionGivesWayInTheBrowser`)
- [x] 3.3 A choice made again after a render counts (`TestOptionRowsKeepTheChoiceInTheBrowser`, cases `oneWayLeftThenChosen`, `oneWayLeftAndBack`)

## 4. Sensitive fields

- [x] 4.1 An emptied bound select shows its option of `""`, else its first enabled one (`browser/e2e` `TestBoundRowsSensitiveSelectShowsItsDefaultInTheBrowser`; `browser` `form.sensitiveBound.test.mjs`, the row `select, string`)

## 5. Docs

- [x] 5.1 `docs/bindings.md`, "A bound select or textarea": no test, read against the code
