"Row" cases are those of `browser/e2e`
`TestOptionRowsKeepTheChoiceInTheBrowser`. Node tests are in
`browser/test/boundSelect.test.mjs` unless a file is named.

## 1. A mark of another value

- [x] 1.1 As the page starts (`browser/e2e` `TestBoundRowsKeepARestoredChoiceInTheBrowser`; `as the page starts, the mark of the server's value does not show for a stored one no option holds, a choice made before does`)
- [x] 1.2 In a select the page keeps and one an answer adds (`browser/e2e` `TestBoundRowsAnswerMarksAnOldValueInTheBrowser`)

## 2. The visitor's option at the start

- [x] 2.1 An option the browser restored (`browser/e2e` `TestBoundRowsKeepARestoredChoiceInTheBrowser`)
- [x] 2.2 A choice made before the runtime started (`browser/e2e` `TestBoundRowsKeepAnEarlyChoiceInTheBrowser`; the Node test of 1.1)

## 3. The signal's option given another value in place

- [x] 3.1 Written by the binding, there or as it arrived (row cases `boundRenamed`, `oneWayRenamed`, `boundRenamedArrived`, `oneWayRenamedArrived`; `browser/test/runtime.boundRows.test.mjs`: `the signal's option given another value in place shows no more, a one-way choice does`)
- [x] 3.2 Chosen two-way (row cases `boundRenamedChosen`, `boundRenamedChosenInside`; the same Node test)
- [x] 3.3 A one-way choice that never showed it stays (row case `oneWayRenamedChosen`; the same Node test)
- [x] 3.4 A one-way choice that came to show it gives way (row cases `oneWayRenamedCaughtUp`, `oneWayRenamedTwice`; the same Node test)
- [x] 3.5 An option of the value chosen before the start gives way (the same Node test)
- [x] 3.6 The signal's own option chosen again, or once it arrived, gives way (row cases `oneWayRenamedChosenAgain`, `oneWayRenamedArrivedChosen`; the same Node test)

## 4. Docs

- [x] 4.1 `docs/bindings.md`: no test, read against the code
