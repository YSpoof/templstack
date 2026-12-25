## MODIFIED Requirements

### Requirement: First run never rewrites server output
The first run of a binding SHALL NOT rewrite the text or attributes the
server wrote. It SHALL only set the live `value`, `checked` and `selected`
state of form fields from the binding's value, since the browser may have
restored a different state; a value that no option of a `select` holds is not
written there ("Form field bindings start from the signal"). A binding that
reads a storage signal (`storage-signals`) SHALL write on its first run,
because the server rendered its initial value, save such a value of a
`select`.

#### Scenario: Text left as rendered
- **WHEN** the runtime starts on a page whose reactive text the server rendered
- **THEN** the text node is the same node with the same content

#### Scenario: Restored input value
- **WHEN** the browser restored an input bound to `value` with text that differs from the server's value
- **THEN** after start the input shows the binding's value and its `value` attribute is unchanged

#### Scenario: Stored value
- **WHEN** a reactive text reads a `LocalStorage` signal whose stored value differs from its initial value
- **THEN** after start the text shows the stored value

### Requirement: Form field bindings start from the signal
On start the runtime SHALL set the live state of every field bound with
`Bind` from its signal (`value`, `checked`, or the selected option, for
inputs, `textarea` and `select` alike), without rewriting the server's
attributes, so a field the browser restored from an earlier visit shows the
signal's value. A `select`
bound with `Bind` or by a reactive `value` attribute SHALL follow these rules,
also where its binding reads a value the server did not render (a storage
signal, an optimistic layer).
A value that no option holds SHALL mark no option on either side. As the
page starts, and while the value is the same, also when a render binds the
select anew or a one-way value is computed again, an option the browser
restored or the visitor chose SHALL stay where no option holds the value, and
the signal SHALL stay as it is; a mark a shard's answer wrote for another value
of the signal SHALL NOT show in a select the page keeps.
When the signal of a single `select`, bound two-way or by `value={ … }`,
takes a value no option holds after the start, the `select` SHALL show what the
server's page shows for it, also in place of the visitor's choice: the last
option its author marked `selected`, else the first enabled one (an option of a
disabled `optgroup` is not enabled, a hidden one is), and in a list box (`size`
above 1) without such a mark none; the signal SHALL keep its value.
In a `select` bound two-way, a mark on an option whose value the signal
held when the `select` itself was last rendered SHALL count as the binding's,
not the author's; a block or a shard rendered again inside the `select` SHALL
NOT count as such a render.
While no option holds the value, a `select` without a choice of the
visitor's SHALL follow its options as they change, and the option of the
signal's value SHALL show as it arrives.

#### Scenario: Restored field
- **WHEN** the browser restores a bound text input with the text `old` and the signal holds `new`
- **THEN** after start the field shows `new`

#### Scenario: A select that holds no option of the value
- **WHEN** a select is bound to a signal holding `z` and its options hold `a` and `b`, and the runtime starts
- **THEN** the select's value is not written and the signal still holds `z`; an option without a `value` counts by its text, stripped and collapsed (`browser` `boundSelect.test.mjs`, "as the page starts, a select whose options hold none of the value is left alone")

#### Scenario: A one-way select with no option of the value at the start
- **WHEN** a select of the options `a` and `b`, `b` marked `selected` or not, has its `value` bound one way to page state `z`, to a storage signal `z` with nothing stored, or to a storage signal whose stored value is `z`, and the runtime starts
- **THEN** the select's value is not written, it shows `b` where that is marked and else `a`, and its `value` attribute holds `z` (`browser` `boundSelect.test.mjs`, "as the page starts, a select bound one way whose options hold none of the value is left alone")

#### Scenario: A one-way select and a stored value an option holds
- **WHEN** a select of `a` and `b` has its `value` bound one way to a storage signal of initial value `a` whose stored value is `b`, and the runtime starts
- **THEN** the select shows `b` (`browser` `boundSelect.test.mjs`, "as the page starts, a select bound one way whose options hold none of the value is left alone")

#### Scenario: One-way selects in the page as served
- **WHEN** Chrome loads a page with selects bound one way to page state and to a storage signal, each holding a value no option has, one select of each with an option marked `selected`, and a block inside each then renders again without that mark and with an option added above
- **THEN** once the page is bound each shows what the document as served shows, the marked option or else the first, and the `value` attribute of those reading the storage signal holds the stored value; after the render each shows the added option (`browser/e2e` `TestBoundSelectKeepsItsSignalInTheBrowser`, cases `oneWayNoOption`, `oneWayMarked`, `oneWayStored`, `oneWayStoredMarked`)

#### Scenario: A value no option holds after the start
- **WHEN** a block that reads the signal renders a `select` bound two-way or by `value`, around it or inside it, its options rows or plain markup, and its signal takes a value none of the options `a` and `b` holds, once or twice running, the select showing the signal's option or the visitor's choice
- **THEN** it shows `a`, and the signal keeps its value (`browser/e2e` `TestBoundRowsShowTheSignalInTheBrowser`, cases `gone`, `goneAgain`, `goneChosen`, `noneChosen`, `chosenGoneBack`; `browser` `boundSelect.test.mjs`, "after the start a value no option holds shows the server's option, and the signal keeps it"; `browser` `runtime.boundRows.test.mjs`)

#### Scenario: What the server's page shows
- **WHEN** the signal of a two-way select takes `zz`, which no option holds, the select's options holding an option of `""`, an option a component marks `selected`, a disabled first option, a disabled `optgroup` before an enabled one, a hidden first option, or options without a `value`
- **THEN** the select shows the first option, the marked one, the first enabled one, the first of the enabled group, the hidden one and the first, as a select of the same options without a binding does (`browser/e2e` `TestBoundRowsIgnoreTheMarkOfAnOldValueInTheBrowser`, cases `empty`, `first`, `author`, `disabled`, `disabledGroup`, `hidden`, `hiddenStyle`, `text`)

#### Scenario: The mark on the option of a rendered value
- **WHEN** the server marked the option of the two-way signal's value `b`, also one of a struct's field or of a keyed row, and the signal later takes a value no option holds
- **THEN** that mark is no author's and the select shows its first enabled option, also where that is `b` itself (`browser` `boundSelect.test.mjs`, "the mark on the option of the value the server rendered is no author's"; `browser/e2e` `TestBoundRowsIgnoreTheMarkOfAnOldValueInTheBrowser`, case `own`)

#### Scenario: A mark in a one-way select
- **WHEN** a select bound by `value` alone to `b` has its author's `selected` on `b`, and the signal becomes `a` and then `zz`
- **THEN** it shows `b` again (`browser/e2e` `TestBoundRowsShowTheSignalInTheBrowser`, case `markedWritten`)

#### Scenario: A list box
- **WHEN** the signal of a bound `select` with `size="3"` takes a value no option holds
- **THEN** it shows none without an author's mark, and the marked option with one (`browser/e2e` `TestBoundRowsShowTheSignalInTheBrowser`, cases `listbox`, `listboxChosen`, `listboxMarked`)

#### Scenario: The same update changes the options
- **WHEN** the update whose value no option holds also adds an option above, removes one, or marks one
- **THEN** the select shows what the server's page shows for the new options (`browser/e2e` `TestBoundRowsShowTheSignalInTheBrowser`, cases `goneAdded`, `goneRemoved`, `goneMarked`)

#### Scenario: Options change while no option holds the value
- **WHEN** no option holds the signal's value, from the start or since it changed, the visitor chose nothing, and a render adds an option above or moves the author's mark
- **THEN** the select shows the added or the newly marked option (`browser/e2e` `TestBoundRowsShowTheSignalInTheBrowser`, cases `goneThenAdded`, `startNone`, `startMarked`, `markMoves`, `markMovesOther`; `browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, cases `oneWayNoOption`, `boundNoOption`, `oneWayNoOptionMarked`)

#### Scenario: A choice while no option holds the value
- **WHEN** no option holds the signal's value, the visitor chooses `b`, and a render adds an option above
- **THEN** the select stays on `b` (`browser/e2e` `TestBoundRowsShowTheSignalInTheBrowser`, cases `goneThenChosen`, `startChosen`)

#### Scenario: The option of the value arrives
- **WHEN** no option holds the signal's value and a render adds its option, with the value or after it, or the signal takes back a value an option holds
- **THEN** the select shows that option (`browser/e2e` `TestBoundRowsShowTheSignalInTheBrowser`, cases `arrives`, `arrivesWritten`, `arrivesAtOnce`, `goneBack`; `browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, case `oneWayArrives`; `browser/e2e` `TestBoundRowsLeftOptionGivesWayInTheBrowser`, cases `left`, `leftChosen`, `leftThenChosen`, where a choice made instead stays)

#### Scenario: A kept select bound anew to another value
- **WHEN** a block that renders a bound `select`, or one around it while a block inside holds the options, binds it anew for a value no option holds
- **THEN** the kept select shows what the server's page shows, and the option of the value as it arrives (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, cases `oneWayBoundAnew`, `oneWayBoundAnewAround`, `oneWayBoundAnewArrives`, `boundAnew`, `boundAnewRow`, `boundAnewArrives`)

#### Scenario: A kept select bound anew to the same value
- **WHEN** a render binds anew a `select` whose signal keeps a value no option holds
- **THEN** a choice of the visitor's stays, and a select without one follows the new options (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, cases `oneWayBoundAnewSame`, `boundAnewSame`)

#### Scenario: A shard's answer marks another value of the signal
- **WHEN** a shard holds two-way bound selects of `a`, `b` and `c`, one of page state and one of a storage signal, both holding `zz` in the browser, a one-way one whose value is `zz` and where the visitor chose `c`, and its answers mark `b` in each
- **THEN** the two-way selects show `a` and the one-way one stays on `c` (`browser/e2e` `TestBoundRowsAnswerMarksAnOldValueInTheBrowser`)

#### Scenario: A mark of the value the select was last rendered with
- **WHEN** the signal of a two-way select whose author marked `b` holds `b` as the select is rendered, and then becomes `a` and `zz`
- **THEN** with a block inside the select it shows `a`, and with a block around it that rendered it again for `zz` it shows `b` (`browser/e2e` `TestBoundRowsShowTheSignalInTheBrowser`, case `markedWritten`)

#### Scenario: A mark of a value the signal held only since
- **WHEN** a select's author marked `b`, the signal holds `a` as the select is rendered, and then becomes `b` and `zz`
- **THEN** the select shows `b`, bound either way, with the block around it or inside it (`browser/e2e` `TestBoundRowsShowTheSignalInTheBrowser`, case `markedHeld`)

#### Scenario: A one-way value computed again
- **WHEN** a one-way value is computed again and stays the same, the visitor having chosen `c`
- **THEN** `c` stays where no option holds the value, and where one does the select shows that option (`browser` `boundSelect.test.mjs`, "a value written one way that is computed anew and stays the same leaves the visitor's choice, but where an option holds it")

#### Scenario: A choice a handler takes back at once
- **WHEN** no option holds the signal's value `z`, the visitor chooses `b` in a two-way select, and the signal is `z` again before any binding saw `b`
- **THEN** the select shows the server's option `a`, and the signal holds `z` (`browser` `boundSelect.test.mjs`, "a choice a handler takes back at once gives way to the server's option")
