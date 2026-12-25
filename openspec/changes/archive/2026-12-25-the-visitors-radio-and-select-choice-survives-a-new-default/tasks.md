Specification only: the code is built. Chrome cases are in `browser/e2e`:
"live" rows are those of `TestLiveStateAgainstANewDefaultInTheBrowser`,
"block" rows of `TestLiveStateOfABlocksRowsInTheBrowser`, "render" rows of
`TestLiveStateOfAChoiceThatRendersInTheBrowser`, "option" cases of
`TestOptionsKeepTheChoiceInTheBrowser` and "row" cases of
`TestOptionRowsKeepTheChoiceInTheBrowser`. Node tests are in
`browser/test/morphChoice.test.mjs` unless a file is named.

## 1. Selects

- [x] 1.1 A changed single select and checkbox against new defaults (live rows `selectNewMark`, `boxChecked`, `boxUnchecked`)
- [x] 1.2 A newly marked option leaves the choice (option cases `newSelected`, `oldSelected`, `movedSelected`, `laterSelected`, `twoNewSelected`, `twoOldSelected`; live rows `selectNewMark`, `selectMarkReturns`, `selectKeptThroughMarks`, `selectMarkPickedBefore`)
- [x] 1.3 The same for option rows (row cases `newSelected`, `oldSelected`, `oldSelectedChosenBefore`, `sameSelected`, `twoSelected`, `chosenAfterRemoved`; block rows `optionNewMark`, `optionAddedMarked`)
- [x] 1.4 A choice that renders (render row `choose`)
- [x] 1.5 The choice removed, and later answers (live rows `selectRemoved`, `selectRemovedNoMark`; block row `optionRemoved`)
- [x] 1.6 Multiple selects (option cases `multiple`, `multipleSelected`, `multipleRemoved`; live rows `multiClickNewMark`, `multiCtrlNewMark`, `multiUntouched`)

## 2. Radio groups

- [x] 2.1 A mark elsewhere leaves the pick (live rows `radioNewMark`, `radioMarkMoved`, `radioMarkOnChoice`, `radioMarkGone`, `radioMarkReturns`, `radioMarkPickedBefore`, `radioAddedMarked`, `radioKeptThroughMarks`, `radioPickedMarkedOne`; block rows `rowNewMark`, `rowAddedMarked`, `rowMoved`; `the picked radio stays checked when only its mark goes, an untouched one follows its mark`)
- [x] 2.2 A group never changed (live rows `radioUntouched`, `radioUntouchedNone`, `radioUntouchedMarkBack`; block row `rowUntouched`)
- [x] 2.3 The pick removed (live rows `radioRemoved`, `radioRemovedNewMark`, `radioRemovedPickedBefore`, `radioRemovedNoMark`; block row `rowRemoved`; `the picked radio removed: the marked one shows, though dirty, and gives way to the next answer's`)
- [x] 2.4 A radio the answer showed, then picked (`a radio the answer showed is the visitor's once they pick it`)
- [x] 2.5 A pick that renders (render rows `pick`, `pickShown`)
- [x] 2.6 Forms (live rows `radioFormAndNone`, `radioFormUntouched`, `radioTwoForms`, `radioFormAdded`)
- [x] 2.7 One group in two shards (live rows `radioPickBeside`, `radioPickOverBeside`, `radioUntouchedBeside`)
- [x] 2.8 Groups a signal writes (live rows `radioOneWay`, `radioOneWayUntouched`; block rows `rowBound`, `rowBoundUntouched`; `a group a signal writes is left to its binding`)
- [x] 2.9 A script emptied the group (`a group a script emptied stays empty while its mark does`)
- [x] 2.10 A pick made with the arrow keys (`TestLiveStateOfAnArrowKeyPickInTheBrowser`)
- [x] 2.11 An option a script selected (option cases of `TestOptionsKeepTheChoiceInTheBrowser`, whose choices a script makes: `newSelected`, `oldSelected`)

## 3. Docs

- [x] 3.1 `docs/shardstate.md`, `docs/forms.md`: no test, read against the code

## 4. Sensitive controls given back

`TestSensitiveChoiceGivenBackIsNotTheVisitors` answers both a 422 in place
and a stay that keeps the values.

- [x] 4.1 A select and a radio group follow a later mark (rows `SelectUntouched`, `SelectChanged`, `RadioUntouched`, `RadioChanged`, `SelectNoMark`, `SelectNoMarkChanged`, `RadioNoMarkChanged`; `browser/test/form.field.test.mjs`: `a sensitive select and radio group, …`)
- [x] 4.2 Chosen again (rows `SelectChosenAfter`, `RadioChosenAfter`)
- [x] 4.3 Untouched controls follow (rows `TextUntouched`, `AreaUntouched`, `BoxUntouched`, `MultiUntouched`; `a sensitive control that shows its author's is not written after …`)
- [x] 4.4 Changed controls keep what they were given (rows `TextTyped`, `AreaTyped`, `BoxChanged`, `MultiChanged`)
- [x] 4.5 Nothing entered stays on screen (rows `PasswordTyped`, `NumberUnread`, `DateHalf`, `TimeHalf`, `MonthHalf`, `WeekHalf`, `DateTimeHalf`, `TextComposing`; `a sensitive control that may show text its value hides is written after …`)

## 5. A block binds a select to a value no option holds

"Bound" cases are those of `browser/e2e`
`TestBoundRowsShowTheSignalInTheBrowser`.

- [x] 5.1 None shows where the block renders the select, one way (bound cases `gone`, `goneAgain`, `goneChosen`, `noneChosen`; `browser/test/runtime.boundRows.test.mjs`: `a value no option holds shows none, and a value one holds shows that again`)
- [x] 5.2 Also where the same render changes the options (bound cases `goneAdded`, `goneRemoved`, `goneMarked`)
- [x] 5.3 Two-way selects and blocks inside a select (bound cases `gone`, `goneAgain`, `goneChosen`, `noneChosen`; in a two-way select the block renders with rows, `goneAdded`, `goneRemoved`)
- [x] 5.4 The value held again, options added, the signal's option kept (bound cases `arrives`, `arrivesAtOnce`, `goneBack`, `goneThenAdded`, `goneThenChosen`, `stays`, `startNone`)
- [x] 5.5 A render that binds the select no more (`browser/test/runtime.boundRows.test.mjs`: `a select the render binds no more keeps the option it showed`)
