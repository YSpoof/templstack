# browser-runtime Specification

## Purpose

Makes a server-rendered page interactive in the browser: holds the signals,
runs the translated expressions and updates the document when a signal
changes.

## Requirements

### Requirement: Start from the server HTML
On load the runtime SHALL find every binding in the document, create each
signal once with the value the server wrote, and leave the rendered content
as it is. It SHALL need no inline script and no `eval`.

#### Scenario: Same signal in two bindings
- **WHEN** two bindings capture the same signal
- **THEN** a change through one is seen by the other

#### Scenario: Nothing changes on load
- **WHEN** the runtime starts on a freshly rendered page
- **THEN** the visible text and attributes are the same as before it started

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

### Requirement: Text follows signals
When a signal read by a reactive value changes, the runtime SHALL evaluate
the expression again and replace the rendered text with the text form of the
new value. Expressions that did not read the signal SHALL NOT run.

#### Scenario: Counter text
- **WHEN** a signal shown by `@Text(count.Get())` changes from `1` to `2`
- **THEN** the text changes from `1` to `2`

#### Scenario: Unrelated binding
- **WHEN** signal `a` changes and a binding reads only signal `b`
- **THEN** that binding's expression is not evaluated

### Requirement: Attributes follow signals
When a signal read by a reactive attribute changes, the runtime SHALL update
the attribute: a boolean adds or removes it, any other value sets its text
form. For `value`, `checked` and `selected` the element's live state SHALL be
set as well. An input the user is typing in SHALL keep its cursor position
when the new value equals what it already shows.

#### Scenario: Hidden toggled
- **WHEN** the expression of `Attr("hidden", !open.Get())` becomes `false`
- **THEN** the `hidden` attribute is removed

#### Scenario: Two-way input
- **WHEN** an input has `Attr("value", name.Get())` and an input handler that sets `name`, and the user types in the middle of the text
- **THEN** the cursor stays where the user typed

### Requirement: Event handlers
The runtime SHALL attach each event handler to its element and call the
translated function when the event fires. A handler with an `Event`
parameter SHALL receive a snapshot taken when the event fired: the value and
checked state of the element the handler is attached to, not of the element
the event started on, and the key of a keyboard event.

#### Scenario: Click handler
- **WHEN** an element with a click handler is clicked twice
- **THEN** the handler runs twice

#### Scenario: Click on a child element
- **WHEN** a click handler on `<button value="b">` reads `e.Value()` and the visitor clicks a `span` inside the button
- **THEN** `e.Value()` returns `b`

#### Scenario: Snapshot while waiting
- **WHEN** a handler on an input waits for a procedure call and the user types more before it reads `e.Value()`
- **THEN** `e.Value()` returns the text the input held when the event fired

### Requirement: Updates are batched
Signal changes made in one event handler SHALL lead to one update of each
affected binding, after the handler returns. A binding that keeps triggering
itself SHALL be stopped after a fixed number of runs and reported in the
console.

#### Scenario: Two writes, one update
- **WHEN** a handler sets a signal twice
- **THEN** each binding reading it updates once, with the last value

### Requirement: Failures stay local
An expression or handler that throws SHALL be reported in the console and
SHALL NOT stop other bindings from updating.

#### Scenario: Panic in one binding
- **WHEN** one binding's expression divides by zero after a signal change
- **THEN** the other bindings reading that signal still update

### Requirement: Computed values are consistent
When signals change, every binding SHALL see derived values computed from the
new signal values; no binding SHALL be updated from a mix of old and new
values. A derived value SHALL be computed before the bindings that read it in
the same update.

#### Scenario: Value and its double
- **WHEN** a text shows `a.Get() + double.Get()`, with `double` derived as `a.Get() * 2`, and `a` changes from `1` to `2`
- **THEN** the text changes from `3` to `6` and never shows another value

### Requirement: Effects run after the page is updated
The functions of effects SHALL run after the bindings of the same update
have been applied to the document: bindings first, then the effects'
functions in document order. Signals an effect's function sets SHALL lead to
a further round of updates.

#### Scenario: Effect sees the new document
- **WHEN** a signal change updates a reactive text and triggers an effect whose function reads that text from the document
- **THEN** the function reads the new text

### Requirement: Effects are limited and isolated
An effect that keeps triggering itself SHALL be stopped by the same run limit
as bindings and reported in the console. An effect's function that throws or
whose procedure call fails SHALL be reported in the console, SHALL NOT stop
other bindings or effects, and SHALL run again on the next change.

#### Scenario: Failing effect
- **WHEN** one effect's function throws after a change that also updates a text
- **THEN** the text is updated and the error is in the console

### Requirement: Effects belong to their page part
An effect SHALL have an owner like any binding: when its part of the page is
replaced or left by navigation, its function SHALL NOT be called again, and a
call waiting for the server SHALL not be followed by another one.

#### Scenario: Navigation stops an effect
- **WHEN** a visitor navigates in place away from a page with an effect and a signal of the old page changes later
- **THEN** the effect's function does not run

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
the signal SHALL stay as it is; a mark the server or a shard's answer wrote for
another value of the signal SHALL NOT show, neither as the page starts, nor
in a `select` the page keeps, nor in one an answer inserts.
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
An option that shows the signal's value, whether the binding or a render wrote
it, the browser restored it or the visitor chose it, SHALL NOT count as the
visitor's choice: where a render gives it another value in place and no option
holds the signal's value, the `select` SHALL show what the server's page shows.
While no option holds the value, a `select` without a choice of the
visitor's SHALL follow its options as they change, and the option of the
signal's value SHALL show as it arrives.

#### Scenario: Restored field
- **WHEN** the browser restores a bound text input with the text `old` and the signal holds `new`
- **THEN** after start the field shows `new`

#### Scenario: A select that holds no option of the value
- **WHEN** a select is bound to a signal holding `z` and its options hold `a` and `b`, and the runtime starts
- **THEN** the select's value is not written and the signal still holds `z`; an option without a `value` counts by its text, stripped and collapsed (`browser` `boundSelect.test.mjs`, "as the page starts, a select whose options hold none of the value is left alone")

#### Scenario: The mark of the server's value as the page starts
- **WHEN** a page holds two-way bound selects of `a`, `b` and `c`, one of page state and two of storage signals, those two with `b` marked by the server, and a one-way one whose value is `zz`, each signal holding `zz` in the browser, and the runtime starts
- **THEN** each shows `a`, also those that showed `b` before the start, and the signals hold `zz` (`browser/e2e` `TestBoundRowsKeepARestoredChoiceInTheBrowser`; `browser` `boundSelect.test.mjs`, "as the page starts, the mark of the server's value does not show for a stored one no option holds, a choice made before does")

#### Scenario: An option the browser restored
- **WHEN** the visitor chooses `c` in all of those selects but one of a storage signal, leaves, and comes back through the history to a page Chrome loads anew, not from its back/forward cache
- **THEN** after the start the chosen ones show `c`, the other one `a`, and the signals hold `zz` (`browser/e2e` `TestBoundRowsKeepARestoredChoiceInTheBrowser`)

#### Scenario: A choice made before the runtime started
- **WHEN** the visitor chooses `c` in all of those selects but one of a storage signal before the runtime starts
- **THEN** after the start the chosen ones show `c`, the other one `a`, and the signals hold `zz` (`browser/e2e` `TestBoundRowsKeepAnEarlyChoiceInTheBrowser`; `browser` `boundSelect.test.mjs`, "as the page starts, the mark of the server's value does not show for a stored one no option holds, a choice made before does")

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
- **WHEN** a shard holds selects of `a`, `b` and `c` whose option of `b` is marked: a two-way one of page state at `b`, a two-way one of a storage signal whose stored value is `zz`, and a one-way one whose value is `zz`; the page starts, the visitor chooses `c` in the one-way one, the page state becomes `zz`, and two answers each mark `b` in every select, adding a two-way one of the page state
- **THEN** as the page starts they show `b`, `a` and `b`; after the choice and the change `a`, `a` and `c`; and after each answer the same, the added select showing `a` (`browser/e2e` `TestBoundRowsAnswerMarksAnOldValueInTheBrowser`)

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

#### Scenario: The signal's option takes another value in place
- **WHEN** an option that shows the signal's value, written by the binding or chosen by the visitor, is given another value in place, so that no option holds the signal's, and in a one-way select the same is done to a choice that never showed the signal's value
- **THEN** the select shows the server's option and the signal keeps its value, but the choice that never showed it stays (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, cases `boundRenamed`, `oneWayRenamed`, `boundRenamedArrived`, `oneWayRenamedArrived`, `boundRenamedChosen`, `boundRenamedChosenInside`, `oneWayRenamedCaughtUp`, `oneWayRenamedTwice`, `oneWayRenamedChosenAgain`, `oneWayRenamedArrivedChosen`, `oneWayRenamedChosen`; `browser` `runtime.boundRows.test.mjs`, "the signal's option given another value in place shows no more, a one-way choice does")

#### Scenario: An option of the signal's value chosen before the start
- **WHEN** the visitor chooses the option of the signal's value `b` in a one-way select before the runtime starts, and a render then gives that option the value `c` in place
- **THEN** the select shows the server's option `a` (`browser` `runtime.boundRows.test.mjs`, "the signal's option given another value in place shows no more, a one-way choice does")

### Requirement: Procedure state per page
Each procedure SHALL have one pending and one failure state per page. A page
reached by in-place navigation SHALL start with `false` and the empty
string.

#### Scenario: Navigation resets state
- **WHEN** a call of `save` failed on one page and the visitor navigates in place to another page that shows `save.Failed()`
- **THEN** the new page shows the empty string

### Requirement: Markers need the page's token
The runtime SHALL accept a marker only when it carries the token announced by
the script element that loaded the runtime, and SHALL ignore every other
marker. Markup that reaches a page as data SHALL NOT bind expressions, run
handlers, call procedures or set signal values.

#### Scenario: Forged attribute
- **WHEN** user HTML on the page holds a binding attribute with a guessed or missing token
- **THEN** no expression is bound and no handler is attached for it

#### Scenario: Forged effect comment
- **WHEN** user HTML on the page holds an effect comment naming a procedure call, without the page's token
- **THEN** no effect is created and no procedure request is sent

#### Scenario: Forged end comment inside a shard
- **WHEN** user HTML inside a shard's content holds a shard end comment without the token
- **THEN** the shard's content ends at the real end comment and a re-render replaces all of it

#### Scenario: Second script element with the runtime's src
- **WHEN** a second script element with the runtime's `src` announces another token
- **THEN** nothing binds, because the announcements conflict, and one report says so

#### Scenario: Second script element in the body
- **WHEN** user HTML adds a script element announcing another token, with markers carrying that token
- **THEN** those markers are ignored; only the token of the script element that loaded the runtime counts

### Requirement: The runtime fails closed
The runtime SHALL find its own script element by the element's `src`
resolved against the document's URL or against the document base (in
navigation, against the fetched page's URL). A document in which it finds no
script element of its own with an announced token SHALL bind nothing at all;
there is no form without a token. One console message per document SHALL say
so, also in production.

#### Scenario: Base element in body content
- **WHEN** user HTML in the body of a page with a token adds a `base` element, and the page holds real markers and a forged one
- **THEN** the real markers bind and the forged one does not

#### Scenario: Own script not found
- **WHEN** the runtime finds no script element of its own while an element of the document carries a token announcement
- **THEN** no marker binds

#### Scenario: Document without a token
- **WHEN** a document announces no token at all
- **THEN** nothing binds and one console message says so, also in production

### Requirement: Data cannot derail the runtime through names
Content that reaches a page as data SHALL NOT make the runtime skip markers,
bind a marker twice or fail to start by the names of its elements: form
controls or images named like properties of DOM nodes (`nextSibling`,
`firstChild`, `attributes`, `querySelector`) SHALL have no such effect.

#### Scenario: Form control named like a node property
- **WHEN** user HTML holds a form with a control named `attributes` and, in the form, a real marker
- **THEN** the runtime starts and binds the real marker once

#### Scenario: Image named firstChild
- **WHEN** user HTML holds an image named `firstChild` before a real marker
- **THEN** the marker is not skipped

### Requirement: Token per page and per shard response
A page reached by in-place navigation SHALL be bound with that page's own
token. Content a shard renders again SHALL be bound with the token named in
that response's header; on a page with a token, a shard response without one
SHALL bind nothing.

#### Scenario: Navigation to a page with another token
- **WHEN** a visitor navigates in place to a page announcing another token
- **THEN** the new page's markers with its token are bound, and markers carrying the old page's token in it are ignored

#### Scenario: Shard response without the header
- **WHEN** a shard response arrives without the token header
- **THEN** its content is shown and nothing in it is bound

### Requirement: Short references to derived values
A short reference to a derived value SHALL resolve when its full entry stands
earlier in the same payload, at any nesting level, also when that derived
value is already known from an earlier marker.

#### Scenario: Chain of derived values
- **WHEN** `a` is a signal, `b` is derived from `a`, `c` from `b`, one text reads `c` and a second text reads `c + b`
- **THEN** both texts follow `a` when it changes

### Requirement: Two-way listeners before event handlers
On one element, the listeners of the two-way binding SHALL be added before
the event handlers, so a handler for `input` or `change` sees the signal
already updated, whatever the order of the attributes.

#### Scenario: Handler for input beside Bind
- **WHEN** an input has `{ on.Input(func() { seen.Set(name.Get()) })... }` written before `{ Bind(name)... }` and the user types `Ana`
- **THEN** `seen` holds `Ana`, not the text before the keystroke

### Requirement: Bindings between effect functions
After each effect's function, bindings SHALL be brought up to date before the
next function runs. An effect whose function has not run yet in the update
SHALL run once with the latest value.

#### Scenario: Second effect sees updated bindings
- **WHEN** the first effect's function sets a signal that a reactive text reads, and the second effect's function reads that text
- **THEN** the second function sees the new text

#### Scenario: Effect not yet run
- **WHEN** a signal changes twice in one update and an effect has not run yet
- **THEN** it runs once with the latest value

### Requirement: Effects that feed themselves
An effect whose function keeps changing the effect's own value, also across
awaited calls, SHALL be stopped after a fixed number of such self-caused runs
and reported, until the value changes for another reason.

#### Scenario: Function writes its own input
- **WHEN** an effect's function sets the signal its watched value reads, on every run
- **THEN** the effect is stopped after the fixed number of runs, reported in the console, and runs again after the value changes by another cause

### Requirement: What counts as an effect's own write
A change SHALL count as the effect's own only when its function wrote a signal
that the effect's watched value reads, directly or through derived values, and
the write changed the watched value. Writes SHALL be attributed to the effect
whose function made them through the signals that function was given, never
by timing.

#### Scenario: Write that leaves the value as it was
- **WHEN** an effect's function sets a signal its watched value reads to the value it already has
- **THEN** the write does not count toward the guard

#### Scenario: Autosave with a status signal
- **WHEN** an effect watches `draft`, and its function awaits a save and writes `status` around it, which the watched value does not read
- **THEN** the effect is never slowed or stopped, however often it runs

### Requirement: Asynchronous effect functions
Changes that arrive while an asynchronous effect function is under way SHALL
be handled as one more call with the latest value. A function still under way
after 30 seconds SHALL be reported once.

#### Scenario: Changes during a call
- **WHEN** the watched value changes three times while the function waits for a procedure
- **THEN** one more call follows with the latest value

#### Scenario: Function stuck
- **WHEN** a function is still under way after 30 seconds
- **THEN** one report is logged, not one per second

### Requirement: Click on a bound checkbox or radio
A `click` handler on a bound checkbox or radio button SHALL see the signal
already updated.

#### Scenario: Click handler beside Bind
- **WHEN** a checkbox bound to `done` has a click handler that reads `done.Get()` and the visitor checks it
- **THEN** the handler reads `true`

### Requirement: Cancelled click on a radio group
A cancelled click on a radio of a group in which none was checked SHALL leave
none checked and the signal unchanged. A handler that reads a bound signal
during a click that is then cancelled sees the value that is about to be put
back; this is known behavior.

#### Scenario: Cancelled click, none checked
- **WHEN** the visitor clicks a radio of a group with none checked and a handler cancels the click
- **THEN** no radio is checked and the signal keeps its value

#### Scenario: Handler reads during a cancelled click
- **WHEN** a click handler on a bound checkbox reads its signal and then cancels the click
- **THEN** it saw the value that is about to be put back

### Requirement: The development flag comes from the runtime's own script
The runtime SHALL read the development flag (`data-templstack-dev`) only from its
own script element.

#### Scenario: Flag on another element
- **WHEN** user HTML adds a script element with `data-templstack-dev` that is not the runtime's own
- **THEN** the runtime does not enter development mode

### Requirement: Bindings have an owner
Every binding SHALL belong to the part of the page it was found in. When
that part is replaced, or the page is left through in-place navigation, its
bindings SHALL stop and its event handlers SHALL be removed.

#### Scenario: Navigation releases the old page
- **WHEN** a visitor navigates in place to another page
- **THEN** no expression of the old page is evaluated afterwards

### Requirement: Asynchronous handlers
A handler that waits for the server SHALL not block the page. A failure
while it waits SHALL be reported in the console like any handler failure.

#### Scenario: Page stays usable
- **WHEN** a handler is waiting for a procedure
- **THEN** other handlers still run

### Requirement: Server requests refuse redirects
Procedure and shard requests from the browser SHALL NOT follow an HTTP
redirect (status 3xx). Such a response SHALL count as a failed request. The
framework's 204 answer with `X-Templstack-Redirect` is not an HTTP redirect:
it is handled as "Redirected calls in the browser" (procedures) and "Shard
redirects" (shards) say.

#### Scenario: Redirected call
- **WHEN** the server answers a procedure request with a redirect
- **THEN** the redirect is not followed, the handler stops at the call and the failure is reported in the console

#### Scenario: Framework redirect answer
- **WHEN** the server answers a procedure request with 204 and `X-Templstack-Redirect: /account`
- **THEN** the browser goes to `/account` and reports no failure

### Requirement: A handler's run ends with its page
The run of an event handler, and of the triggers `mount`, `flash` and
`failure`, SHALL belong to its page: when its part of the page is replaced
while it waits for a procedure call, the statements after the call SHALL
run, and its later calls SHALL be sent; its writes SHALL reach the signal
of the same identity. When the page is left by in-place navigation, the
code after a wait under way, a procedure call's or `ui.CopyText`'s, SHALL
NOT run, and nothing SHALL be reported.

#### Scenario: Shard replaced during a call
- **WHEN** a click handler inside a shard runs `msg.Set(save.Call(id))` and the shard's content is replaced before the result arrives
- **THEN** `msg` is set when the result arrives and the new content shows it

#### Scenario: Second call after the render
- **WHEN** the same handler then calls another procedure and sets a signal after it
- **THEN** the second call is sent with the page's token and the statement after it runs

#### Scenario: Row removed during the call
- **WHEN** the shard's new content no longer holds the handler's row
- **THEN** the handler runs to its end, writes to signals the content still holds show, and nothing is reported

#### Scenario: Page left during a call
- **WHEN** a handler waits for a procedure and the page is left by in-place navigation before the result arrives
- **THEN** the statements after the call do not run, nothing is reported and nothing of the answer is announced

#### Scenario: Page left during a copy
- **WHEN** a handler runs `ok := ui.CopyText(t); ui.Go("/next")` and the page is left by in-place navigation before the clipboard answers
- **THEN** nothing navigates, dispatches, writes or acts on an element afterwards, and nothing is reported

### Requirement: Structs and slices compared by value
Setting a signal to a struct or slice equal to its value SHALL change
nothing. An effect whose watched value is an equal struct SHALL NOT run its
function again, and a derived value that returns an equal struct or slice
SHALL NOT notify its readers.

#### Scenario: Equal struct set
- **WHEN** a handler sets a struct signal to a new struct with the same fields
- **THEN** no binding reading the signal runs again

#### Scenario: Derived equal slice
- **WHEN** a derived value recomputes to a slice with the same elements
- **THEN** its readers do not run again

### Requirement: Disposal before the waiting code resumes
When part of a page is disposed after a procedure answered but before the
handler waiting for it resumed, the synchronous statements after the awaited
call MAY run once when the answer and the replacement land in the same tick;
the next call from that handler SHALL be refused. No check is added to
translated code.

#### Scenario: Shard replaced between answer and resume
- **WHEN** a procedure's answer has arrived and the handler's part of the page is replaced before the handler continues
- **THEN** at most the statements up to the next call run, and that next call is refused

#### Scenario: Replaced before the answer
- **WHEN** a handler's part of the page is replaced while its call is under way
- **THEN** the statements after the call do not run

### Requirement: Runtime loaded twice binds once
A page that loads the runtime twice SHALL be bound once: every handler SHALL
run once per event and every binding SHALL update once per change.

#### Scenario: Two script elements
- **WHEN** a page includes the framework's script element twice and a button is clicked
- **THEN** its handler runs once

### Requirement: Handlers on the window and the document
A handler marker of the window kind SHALL add its listener to the window of
the element's document, and one of the document kind to that document. The
marker SHALL stay an attribute on the element and SHALL carry the page's
token like every marker.

#### Scenario: Key on the window
- **WHEN** an element carries a window handler for `keydown` and a `keydown` fires on the window
- **THEN** the handler runs with the event's key

#### Scenario: Forged window marker
- **WHEN** user HTML holds a window handler marker without the page's token
- **THEN** no listener is added to the window

### Requirement: Window and document listeners belong to the element's part
A window or document listener SHALL be removed when the part of the page its
element belongs to is released (navigation in place, a shard rendered
again, disposal of the page) and added again when new content binds the
marker again. A listener removed during a dispatch SHALL NOT call its
handler.

#### Scenario: Navigation in place
- **WHEN** a page with a window `keydown` handler is left by navigation in place for a page without one
- **THEN** the window has no listener of the old page left, and a `keydown` runs no handler of the old page

#### Scenario: Shard rendered again
- **WHEN** a shard whose content carries a window handler is rendered again three times
- **THEN** the window has exactly one listener for it, that of the current content

### Requirement: Marker kinds are shared
The kinds of the attribute markers (`b` attribute, `c` class, `y` style,
`e` element handler, `w` window handler, `d` document handler, `t` trigger,
`g` leave guard) SHALL be the
same for the server and the runtime, pinned by one table both sides test
against. The runtime SHALL skip and report a marker of any other kind.

#### Scenario: Unknown kind
- **WHEN** a marker with the page's token has the kind `x`
- **THEN** nothing is bound for it and the console names the reference

### Requirement: Updated content holds only the new render's markers
After a shard's content is updated in place, every marker in it, attribute or
comment, SHALL be the response's, carrying the token of the response's
header; a marker a kept element had and the response lacks SHALL be removed.
The content SHALL be bound with that token only, so a marker carrying the
token of an earlier render binds nothing.

#### Scenario: Kept element with an old marker
- **WHEN** a kept element carried a reactive attribute marker with the old response's token and the new response renders the element without it
- **THEN** the marker attribute is gone and nothing on the element follows that signal

#### Scenario: Kept element with a new marker
- **WHEN** a kept element gains a handler marker carrying the new token
- **THEN** the handler fires on the next click

### Requirement: An update binds as a replacement does
An update in place SHALL release the old content's owner before it changes
any node, and SHALL bind the content under a new owner afterwards, in the
same task, with the same rules for kept browser values, redeclared signals
and the follow-up request as a replacement. Nested shards in the content
SHALL be released with it and bound anew, sending no request of their own.

#### Scenario: Nested shard after an update
- **WHEN** a shard holding a nested shard is updated in place
- **THEN** the nested shard's old bindings are stopped, its content is bound anew and it sends no request

#### Scenario: Kept value through an update
- **WHEN** the visitor toggles a scope signal during the request and the response renders the old value
- **THEN** the binding that reads it shows the browser's value and one follow-up request is sent, as with a replacement

### Requirement: Live shard instances per page
The runtime SHALL keep, per page, the live instances of each shard by name.
An instance SHALL join when it is bound and leave when its owner is
released, so instances of content that a render replaced or updated are
replaced by their successors. A page reached by in-place navigation SHALL
start with no instances but its own.

#### Scenario: Instance of replaced content
- **WHEN** a nested shard's parent renders again and a handler then refreshes the nested shard
- **THEN** only the nested shard's new instance sends a request

#### Scenario: Navigation
- **WHEN** a visitor navigates in place from a page with `results` to a page without it, and a procedure answer there names `hello.results`
- **THEN** no shard request is sent

### Requirement: Refresh on a shard capture
The object the runtime gives an expression for a shard capture SHALL have a
`refresh()` method that renders that shard's live instances on the page
again. A payload entry that is not a non-empty string SHALL make the binding
fail with a console report, as for any malformed capture.

#### Scenario: Malformed shard capture
- **WHEN** a handler's payload holds `5` for a capture of descriptor `h`
- **THEN** the binding is skipped and the console names its reference

### Requirement: The deferred shard marker
A shard start comment SHALL mark a deferred shard with the word `defer`
between the instance and the payload: `ts# TOKEN NAME INSTANCE defer
PAYLOAD`. The server's writer and the runtime's reader SHALL agree on both
forms through a shared table. A deferred marker without the page's token, or
of a malformed form, SHALL bind no shard and send no request.

#### Scenario: Marker forms
- **WHEN** the shared table lists an ordinary and a deferred start comment
- **THEN** the server writes exactly those forms and the runtime reads the deferred one as deferred and the other as ordinary

#### Scenario: Forged deferred marker
- **WHEN** a comment `ts# hello.results 1 defer []` without the page's token stands in the page
- **THEN** no shard request is sent for it

### Requirement: Words of a shard marker
The fields between a shard start comment's instance and its payload SHALL be
a list of words, each a lower-case name optionally followed by `=` and a
decimal number; the payload SHALL be the first field that starts with `[`. A
word the runtime does not know SHALL make the marker malformed: the shard is
reported as skipped and sends no request. A marker without words SHALL keep
today's form.

#### Scenario: Unknown word
- **WHEN** a start comment with the page's token reads `ts# TOKEN hello.results 1 later []`
- **THEN** the console reports the shard as skipped and no shard request is sent

#### Scenario: No words
- **WHEN** a shard is placed with `Component` and has no options
- **THEN** its start comment is `ts# TOKEN NAME INSTANCE PAYLOAD`, as before this change

### Requirement: Overlapping calls by default
With the policy `overlap` every call SHALL be sent at once and each answer
SHALL reach its own handler.

#### Scenario: Overlap by default
- **WHEN** a handler calls a procedure declared without a policy twice before the first answer
- **THEN** two requests are sent and each handler gets its own result

### Requirement: Dropping calls
With the policy `drop` a call made while a call of the procedure is under way
on the page SHALL NOT be sent. The policy SHALL be kept per procedure, not
per arguments: the second of two calls with different arguments, made in a
row, SHALL be dropped.

#### Scenario: Dropped double click
- **WHEN** a button calls `pay`, declared with `ui.Drop`, and is clicked twice before the first answer arrives
- **THEN** one request is sent and the first click's handler gets the result

#### Scenario: Two different arguments
- **WHEN** one button calls a `ui.Drop` procedure with `2` and another with `3`, and both are clicked in a row before the first answer
- **THEN** only the call with `2` is sent, and the page ends on `2` once it answers (`browser/test/runtime.policy.test.mjs` `drop sends the first of two calls with different arguments, latest the last`)

### Requirement: Latest call wins
With the policy `latest` a new call SHALL be sent at once and the request of
the call under way SHALL be aborted; that call's answer, result or redirect,
SHALL be ignored. A new call with other arguments SHALL replace the one under
way as one with the same arguments does.

#### Scenario: Replaced search
- **WHEN** an input handler calls `search`, declared with `ui.Latest`, for `a` and then for `ab` before the first answer arrives
- **THEN** the request for `a` is aborted, and only the result for `ab` reaches a handler

#### Scenario: Two different arguments
- **WHEN** one button calls a `ui.Latest` procedure with `2` and another with `3`, and both are clicked in a row
- **THEN** both are sent, and once the call with `3` answers the page ends on `3` (`browser/test/runtime.policy.test.mjs` `drop sends the first of two calls with different arguments, latest the last`)

### Requirement: Queued calls
With the policy `queue` a call SHALL be sent only after every earlier call of
the procedure on the page has ended, in the order the calls were made. A
failed call SHALL NOT stop the calls behind it; a call answered with a
redirect SHALL drop every call waiting behind it; a waiting call whose page
is left SHALL NOT be sent, nor one of an `Effect` function or a restarting
trigger whose part of the page is released.

#### Scenario: Queued saves
- **WHEN** a handler calls `save`, declared with `ui.Queue`, three times in a row
- **THEN** the second request is sent after the first answer and the third after the second

#### Scenario: Failure in a queue
- **WHEN** the first of two queued calls fails
- **THEN** the second is sent after it

#### Scenario: Redirect in a queue
- **WHEN** the first of two queued calls is answered with a redirect
- **THEN** the second is not sent and its handler stops

#### Scenario: Handler's part rendered again while its call waits
- **WHEN** a click handler inside a shard makes a queued call that waits behind another, and the shard renders again
- **THEN** the waiting call is sent when the earlier one ends, and one of an `Effect` of that shard is not

### Requirement: Dropped and replaced calls stop the handler quietly
A call that is dropped or replaced SHALL reject with an error that stops the
handler at the `Call`, as a redirected call does: the statements after it
SHALL NOT run, nothing SHALL be reported in the console, and `Failed()`
SHALL NOT change. An effect function that made the call SHALL stop the same
way.

#### Scenario: Statement after a dropped call
- **WHEN** a handler runs `n.Set(pay.Call(1)); done.Set(true)` and its call is dropped
- **THEN** neither `n` nor `done` change and the console holds nothing

#### Scenario: Failure of a replaced call
- **WHEN** a call of a `ui.Latest` procedure is replaced and its aborted request fails
- **THEN** `Failed()` keeps its value

### Requirement: Pending under a policy
`Pending()` SHALL be `true` while a call of the procedure is under way or
waiting in its queue. A dropped call SHALL NOT change it. Under `latest` it
SHALL stay `true` from the first call until the latest call ends.

#### Scenario: Pending across a replacement
- **WHEN** a `ui.Latest` procedure is called, called again before the answer, and the second answer arrives
- **THEN** `Pending()` is `true` until the second answer and `false` after it

### Requirement: Procedure entries are checked
The runtime SHALL accept as a procedure's payload entry only a non-empty name,
or a pair of a non-empty name and `drop`, `latest` or `queue`, or `null`, the
zero procedure (A zero handle reads at rest), and these forms MAY end with
the time limit: a whole number of milliseconds from 1 to 2^31-1, or `0` for no
limit (`ui.NoLimit`; no payload carries a negative number); the
policy is written before it then (`overlap` for the default one). It SHALL
skip, with a console error, a binding whose entry has another form (a limit
below 0, above 2^31-1 or not a whole number, a limit not in last place or
twice, a limit in an entry of a restarting trigger), and one whose entry gives
a procedure another policy or another time limit than an earlier entry of the
same page, the console naming the limits.

#### Scenario: Unknown policy
- **WHEN** a payload holds `["shop.pay","overlap"]` for a procedure
- **THEN** the binding is skipped and the console names it

#### Scenario: Two policies on one page
- **WHEN** one binding gives `shop.pay` the policy `drop` and another on the same page `queue`
- **THEN** the second binding is skipped and the console names it

#### Scenario: Malformed limits
- **WHEN** a payload holds `["p","drop",-1]` or `["p","overlap",-2]` for a procedure, or an entry whose limit is `1.5` or `2147483648`
- **THEN** the binding is skipped, no request is sent and the console names it (`browser` `runtime.policy.test.mjs`: `a procedure entry of another form skips its binding`; `limit.wire.test.mjs`: `a table comment's procedures and forms without a limit read as none`, which refuses `-1`, `-2`, `1.5` and `2^31`)

#### Scenario: A limit of 0 is no limit
- **WHEN** a payload holds `["app.save","drop",0]`, `["c","queue",[],["s"],0]` and `["d","overlap",["sh"],0]` for procedures
- **THEN** each entry is read, with no limit, and the entries without a limit member read the default 30000 (`browser` `limit.wire.test.mjs`: `a table comment's procedures and forms without a limit read as none`; `procedure.limit.test.mjs`: `call limits follow the shared table`)

#### Scenario: Two time limits on one page
- **WHEN** one binding gives `app.save` the entry `["app.save","overlap",100]` and another on the same page `"app.save"`
- **THEN** the second binding is skipped and the console says `time limit 100 on this page, not 30000` (`browser` `procedure.limit.test.mjs`: `an entry that gives a procedure a second time limit skips its binding`)

#### Scenario: The table's entries
- **WHEN** the entries of the table's `timeLimits` are read, with the limit left out or not
- **THEN** a valid entry reads its limit (the default 30000 when none) and an invalid one is refused with `procedure expected` (`browser` `procedure.limit.test.mjs`: `call limits follow the shared table`; `singleflight.declare.test.mjs`, `stream.restart.test.mjs`: the entry's `limit` member; `runtime.events.test.mjs` the shared table's key `timeLimits`)

### Requirement: Emitted events are dispatched on the window
The runtime SHALL dispatch each event of a call's `X-Templstack-Emit` header
on the page's window, in order, as a custom event that does not bubble, with
the detail text. For a 200 answer it SHALL do so after the result decoded,
after the call's pending state and policy turn ended, and before the call
resolves; for a redirect answer after the destination is shown in place. It
SHALL dispatch none for another status, none for a redirect whose own page
was not shown because another navigation took its place ("A redirect whose
place another navigation takes", capability `procedures`), and none for a
call that was dropped, replaced or whose page part was released.

#### Scenario: Before the handler resumes
- **WHEN** a handler runs `n.Set(save.Call(1))` and the answer emits `app:toast`
- **THEN** the window listeners of `app:toast` have run when `n` is set

#### Scenario: After the bookkeeping
- **WHEN** a window listener of an event emitted by a `drop` procedure's answer reads its pending state and calls it again
- **THEN** it reads not pending and the new call is sent

#### Scenario: After a redirect
- **WHEN** a call is answered with a redirect and an emitted `app:toast`
- **THEN** the event is dispatched after the destination is shown

#### Scenario: Failed call
- **WHEN** an answer with status 500 carries the header
- **THEN** no event is dispatched

#### Scenario: Another navigation's page
- **WHEN** a call is answered with a redirect and an event, and another navigation's page is shown in place of the redirect's
- **THEN** no event is dispatched (`browser/test/redirectSuperseded.test.mjs`: `<driver>, procedure: the page of the navigation that took its place gets none of its events`, `history, procedure: a page shown while the redirect's waits in its view transition gets none of its events`)

### Requirement: The emit header is checked
The runtime SHALL accept the header only when its value is at most 4096
characters of JSON, an array of at most 8 pairs of texts, each name following
the application event name rule and each detail at most 256 bytes of UTF-8.
Otherwise it SHALL dispatch no event of the answer, report it once in the
console, and still deliver the call's result.

#### Scenario: Forged standard event
- **WHEN** an answer's header holds `[["click",""]]`
- **THEN** no event is dispatched, the console names the header, and the handler receives the result

#### Scenario: Object as detail
- **WHEN** an answer's header holds `[["app:toast",{"a":1}]]`
- **THEN** no event is dispatched

### Requirement: Reading a stream
`Each` SHALL pass each value of the stream to its function, in order,
decoded strictly as a result is, and SHALL resolve after the `["end"]`
frame, so the statements after `Each` run when the stream has ended.

#### Scenario: Rows appended
- **WHEN** a handler runs `feed.Each("a", func(r Row) { rows.Set(Append(rows.Get(), r)) }); done.Set(true)` and three rows arrive
- **THEN** `rows` gains the rows in order, and `done` is set after the third

### Requirement: Back-pressure
The runtime SHALL not read the next part of the body before the function
has returned for every value already read.

#### Scenario: Slow function
- **WHEN** the function of `Each` is still running
- **THEN** the runtime has not asked the body for more data

### Requirement: Stream failures
A `["fail"]` frame, a malformed frame, a value of another type than the
first, a line over the frame limit, a body that ends without a last frame,
data after it, or a status other than 200 or 204 SHALL be a failure: the
request is aborted, `Failed()` gives a short text, the handler stops at
`Each`, and the failure is reported. A function that throws SHALL abort the
request and stop the handler with its error.

#### Scenario: Failure frame
- **WHEN** a stream sends one value and then `["fail"]`
- **THEN** the function got the value, `Failed()` is `stream failed`, and the statements after `Each` do not run

#### Scenario: Cut off
- **WHEN** a stream's body ends after a value frame
- **THEN** the handler stops and `Failed()` is `stream failed`

### Requirement: Streams end with their page part
A stream SHALL be aborted, without a report, when the handler's part of the
page is released, by navigation in place too, and when a call policy drops
or replaces it.

#### Scenario: Navigation away
- **WHEN** a stream is under way and the visitor follows a link that is shown in place
- **THEN** the request is aborted and the server's `send` returns an error

#### Scenario: Latest stream
- **WHEN** `Each` of a stream declared with `ui.Latest` runs again while the first runs
- **THEN** the first request is aborted and its function gets no more values

### Requirement: Stream redirects and pending state
A stream answered with a redirect SHALL be followed as a call's redirect, but
for one that another tab's news led to: a restarting stream whose live
connection the news ended, also by a names update that its content caused and
the server refused, with no loss, shutdown or hidden page since (an attempt
for the news that the server answered below 500 is no loss), or a
stream an `Effect` starts while such an answer is put in place. Its redirect SHALL NOT be followed and the handler stops
("What only another tab's news makes a tab ask never navigates it", capability `live-shards`).
`Pending()` SHALL be `true` while a stream runs and, after a followed
redirect, as long as after a call's ("Redirected calls in the browser",
capability `procedures`).

#### Scenario: Redirect
- **WHEN** a stream answers 204 with `X-Templstack-Redirect: /login`
- **THEN** the runtime follows `/login` and the handler stops without a report

#### Scenario: A stream news cut
- **WHEN** news ended the live connection of a restarting stream and its next request is answered 204 with `X-Templstack-Redirect: /login`
- **THEN** nothing navigates and the handler stops without a report (`browser/test/stream.attach.test.mjs`: `a stream whose redirect was not followed starts anew by the visitor, and follows then`)

#### Scenario: An attempt the server answered is no loss
- **WHEN** news ended the live connection of a restarting stream, the next attempt is answered with a redirect, and the stream's next request is answered 204 with `X-Templstack-Redirect: /login`
- **THEN** nothing navigates (`browser/test/stream.attach.test.mjs`: `a stream that news cut is followed once the connection was lost meanwhile`)

### Requirement: Handler options at dispatch
When an event fires, the runtime SHALL first apply the filters of the
handler's options (`self`: the target is the element; `outside`; `keys`;
`notEditable`); an event that fails one SHALL have no other effect. Then
`prevent` SHALL call `preventDefault` and `stop` SHALL call
`stopPropagation`, also for a debounced or throttled handler; `once` SHALL
remove the listener; and the event's snapshot SHALL be taken. `capture` and
`passive` SHALL be options of the listener.

#### Scenario: Prevent only for the filtered key
- **WHEN** an input has a `keydown` handler with `keys:enter` and `prevent`, and the visitor types `a` then Enter
- **THEN** the default action of `a` happens, that of Enter is prevented, and the handler runs once

#### Scenario: Once
- **WHEN** a click handler with `once` is clicked twice
- **THEN** it runs once and the element has no listener left

#### Scenario: Self
- **WHEN** a click handler with `self` is on a backdrop and the visitor clicks a child of the backdrop
- **THEN** the handler does not run

### Requirement: Debounced and throttled handlers
A handler with `debounce:N` SHALL run N milliseconds after the last event
that passed its filters, with that event's snapshot. A handler with
`throttle:N` SHALL run at the first event, then at most once per N
milliseconds, with one more run at the end of a window in which events
fired, with the latest snapshot. A pending run, debounced or throttled,
SHALL be dropped when the element's part of the page is released or its
content is updated (a shard swapped in, a block or a row rendered again, a
navigation), whatever the update keeps: keyed or unkeyed rows, an element
with an id, a handler with the same captures. No run SHALL fire for another
record. The handler of the updated content SHALL run as usual for the next
event. A waiting write of a bound field is not a pending run: it survives
the update (Pending field writes on release).

#### Scenario: Debounce
- **WHEN** a `debounce:300` input handler gets events at 0, 100 and 200 ms
- **THEN** it runs once, at 500 ms, with the value of the last event

#### Scenario: Throttle
- **WHEN** a `throttle:1000` handler gets events at 0, 100 and 900 ms
- **THEN** it runs at 0 ms and at 1000 ms, the second time with the snapshot of 900 ms

#### Scenario: Debounced run waiting at an update
- **WHEN** a debounced handler's shard is rendered again 100 ms into its wait and the new content keeps the element with the same handler and captures
- **THEN** the run is dropped, and the next event runs the new handler (`browser` `model.handover.test.mjs`)

#### Scenario: Released while pending
- **WHEN** a debounced handler's shard is rendered again before its delay ends and the new content no longer has the element
- **THEN** the handler does not run (`browser` `model.handover.test.mjs`)

#### Scenario: Throttle released while pending
- **WHEN** a throttled handler's part of the page is released while its trailing run waits
- **THEN** the trailing run does not happen (`browser` `runtime.options.test.mjs`)

#### Scenario: An unkeyed row removed inside the wait
- **WHEN** the rows of an unkeyed list have a debounced handler capturing their id, row A has a pending run, and the update removes row A, so the morph gives its element to row B
- **THEN** nothing runs; the next event runs row B's handler (`browser` `handler.pendingRunDropped.test.mjs`)

#### Scenario: An index captured in an unkeyed list
- **WHEN** the rows of an unkeyed list have a debounced handler capturing their index, row A (index 0) has a pending run, and the update removes row A, so row B, now index 0, keeps A's element with the same capture
- **THEN** nothing runs: no save of A's text under index 0 (`browser` `handler.pendingRunDropped.test.mjs`)

#### Scenario: Unkeyed rows reordered inside the wait
- **WHEN** the update reorders unkeyed rows A and B while A has a pending run
- **THEN** nothing runs (`browser` `handler.pendingRunDropped.test.mjs`)

#### Scenario: Keyed rows reordered inside the wait
- **WHEN** the update reorders keyed rows A and B while A has a pending run
- **THEN** nothing runs; the next event runs the row's handler (`browser` `handler.pendingRunDropped.test.mjs`)

#### Scenario: A handler that captures another record
- **WHEN** a field's debounced handler captured record A, and the update keeps the field with a handler that captures record B
- **THEN** the run is dropped (`browser` `handler.pendingRunDropped.test.mjs`)

#### Scenario: A field with an id outside any list
- **WHEN** a search field with an id and a debounced handler has a pending run, and an update keeps it with the same handler and captures
- **THEN** the run is dropped; the next event runs the handler (`browser` `handler.pendingRunDropped.test.mjs`)

#### Scenario: The same signal rendered with another value
- **WHEN** the update keeps the element with a handler that captures the same signal, rendered with another value
- **THEN** the run is dropped; the next event runs the new handler (`browser` `handler.pendingRunDropped.test.mjs`)

### Requirement: Outside handlers
A handler with `outside` SHALL listen on the element's document in the
capture phase and run for an event whose target is neither the element nor
inside it, while the element is in the document and shown.

#### Scenario: Click elsewhere
- **WHEN** a menu has a click handler with `outside` and the visitor clicks the page outside the menu
- **THEN** the handler runs; a click inside the menu does not run it

#### Scenario: Hidden menu
- **WHEN** the menu is hidden and the visitor clicks elsewhere
- **THEN** the handler does not run

### Requirement: Option forms are strict
The runtime SHALL accept a handler marker's event field `EVENT/OPTIONS` and
a model marker's options part only in the canonical form the server writes,
pinned for both sides by `browser/testdata/markers.json`. A marker with an
unknown, repeated, out-of-order or malformed option, or a refused
combination, SHALL bind nothing and be reported in the console with its
reference.

#### Scenario: Unknown option
- **WHEN** a marker with the page's token has the event field `click/prevent,later`
- **THEN** no listener is added and the console names the reference

#### Scenario: Marker without options
- **WHEN** a handler has no options
- **THEN** its marker is byte-identical to the marker written before this change

### Requirement: Pending field writes
A two-way binding with `lazy` SHALL write the signal on `change` only; one
with `debounce:N` SHALL write it N milliseconds after the last `input` and
at once on `change`; the write of
a `change`, and of a delay that ends, waits for a press held on another
element (capability `client-reactivity`, "Debounced and lazy fields"). A
pending write SHALL be made before a handler of the same element runs, before
any handler while the field has the focus or the write waits for a press, and
before the form's `submit` reaches any handler. Each
listener of an event SHALL be a turn of its own: on one `change` the binding
writes its signal and the page updates, then a handler on the same element
runs and the page updates again. On a
checkbox, radio button or select, such a binding SHALL be skipped and
reported.

#### Scenario: Enter reads the typed text
- **WHEN** a field is bound with `debounce:300` and has a `keydown` handler that reads the signal, and the visitor types `ab` and presses Enter at once
- **THEN** the handler reads `ab`

#### Scenario: Submit flushes
- **WHEN** a lazy field's form is submitted before the field fires `change`
- **THEN** a submit handler of the form reads the typed text

### Requirement: Pending field writes on release
A write that `lazy` or `debounce:N` holds back SHALL belong to the field,
not to its binding, and SHALL pass only to a binding of the same target: the
same signal and, for a row or struct field, the same key and field. When the
field's part of the page is released and bound again by an update (a shard or
block rendered again) and the update keeps the field's element bound to the
same target, the field's new binding SHALL take the write over with the rest
of its wait: the field keeps its focus, caret and typed text, the signal keeps
its value until the wait ends (a lazy field: until `change`), and the effects
of the new content SHALL see the value, once, as a change. An update that
removes the field, binds it no more, or binds it to another target (an
unkeyed list pairs its rows by position, so a row's kept field may now be
another row's; a field may be bound to another record's signal) SHALL make the
write into its own target once the update is bound, not during the release,
and the field SHALL show its new target's value, never the old text. The text
of a keyed row that is gone SHALL be dropped, without a development-mode
console error. Changes made by several updates inside one wait SHALL still
give one write.

#### Scenario: Shard rendered again while a write is pending
- **WHEN** a lazy field in a shard holds typed text and the shard is rendered again, keeping the field
- **THEN** the field shows the typed text, the signal still holds the old value, and `change` writes the typed text (`browser` `runtime.modeloptions.test.mjs`)

#### Scenario: Update inside a debounce
- **WHEN** a field bound with `debounce:400`, whose signal an effect saves, gets typed text, its shard is rendered again 100 ms later keeping the field, and 300 ms pass
- **THEN** the field is the same element with the typed text and its focus and caret, the effect is not called before the wait ends, and is called once with the typed text when it ends (`browser` `model.handover.test.mjs`)

#### Scenario: Block rendered again inside a debounce
- **WHEN** a debounced field is inside a block the browser renders again inside the wait
- **THEN** the block's new effect is called once with the typed text when the wait ends (`browser` `model.handoverBlock.test.mjs`)

#### Scenario: Two updates inside one debounce
- **WHEN** a shard is rendered again twice inside one debounce wait
- **THEN** the effect is called once, at the end of the original wait (`browser` `model.handover.test.mjs`)

#### Scenario: An update between two keys
- **WHEN** the visitor types, the shard is rendered again, and the visitor types again inside the new wait
- **THEN** the effect is called once with the final text when the wait since the last key ends (`browser` `model.handover.test.mjs`)

#### Scenario: A page signal bound inside the shard
- **WHEN** the debounced field is bound to a signal of the page and an effect inside or outside the shard reads it
- **THEN** the effect is called once with the typed text (`browser` `model.handover.test.mjs`)

#### Scenario: Update that removes the field
- **WHEN** a debounced field's shard is rendered again without the field, 100 ms into its wait
- **THEN** the signal is written with the typed text once the update is bound, the new content's effect is called with it, once, and the wait's end writes nothing more (`browser` `model.handover.test.mjs`)

#### Scenario: Field gone
- **WHEN** a debounced field's part of the page is released after the field was removed from the page
- **THEN** the signal is not written during the release and holds the typed text after it (`browser` `runtime.modeloptions.test.mjs`)

#### Scenario: An unkeyed row removed inside a debounce
- **WHEN** a debounced field of row A in an unkeyed list holds typed text, and the update removes row A, so the morph gives its field to row B
- **THEN** the field shows row B's value, B's signal is not written, the text is written to A's own signal, and the wait's end writes nothing more (`browser` `model.handoverTarget.test.mjs`)

#### Scenario: Unkeyed rows reordered inside a debounce
- **WHEN** an update reorders unkeyed rows A and B while A's debounced field holds typed text
- **THEN** each field shows its row's value, A's text is written to A's own signal, whose effect is called once, and no row shows another row's text (`browser` `model.handoverTarget.test.mjs`)

#### Scenario: Keyed rows reordered inside a debounce
- **WHEN** an update reorders keyed rows A and B while A's debounced field holds typed text
- **THEN** the field moves with its row and keeps the typed text, the effect is not called before the wait ends, and is called once with the text when it ends (`browser` `model.handoverTarget.test.mjs`)

#### Scenario: A field bound to another record
- **WHEN** a debounced field bound to record A's signal holds typed text, and the update binds the same element to record B's signal
- **THEN** the field shows B's value, A's signal is written with the text once the update is bound, B's signal is not written, and the wait's end writes nothing more (`browser` `model.handoverTarget.test.mjs`)

#### Scenario: A keyed row that is gone
- **WHEN** a debounced field bound to a key of a list holds typed text, and the update removes that key's row, so the morph gives the field to another key's binding
- **THEN** the field shows the other row's value, the text is dropped, the list keeps the rows the update gave, and the console shows no error in development (`browser` `model.handoverTarget.test.mjs`)

### Requirement: Visible trigger
A `visible` trigger SHALL run its handler each time its element goes from
not intersecting the viewport to intersecting it, by any pixel, an element
in view when bound included; with `once` it SHALL stop after the first run.

#### Scenario: Scrolled into view
- **WHEN** an element with a `visible` trigger below the fold is scrolled into view, out, and in again
- **THEN** the handler runs twice, or once with `once`

### Requirement: Size trigger
A `size` trigger SHALL run its handler with the element's `offsetWidth` and
`offsetHeight` when it is bound and whenever the pair changes, with
`debounce` and `throttle` applied as for handlers.

#### Scenario: First size and a change
- **WHEN** an element of 200 by 50 pixels with a `size` trigger is bound and later becomes 300 pixels wide
- **THEN** the handler runs with 200, 50 and then with 300, 50

### Requirement: Interval trigger
An `interval` trigger SHALL run its handler every `every` milliseconds,
counted from the end of the previous run, never while a previous run awaits,
and never while the document is hidden; when the document shows again a
run whose time has passed SHALL happen at once.

#### Scenario: Hidden document
- **WHEN** a page with a 1-second interval is hidden for 5 seconds and shown again
- **THEN** the handler does not run while hidden and runs once when shown

#### Scenario: Slow handler
- **WHEN** an interval's handler awaits a procedure that takes longer than the interval
- **THEN** the next run starts only after it settled

### Requirement: Triggers belong to the element's part
Each trigger SHALL stop (observer disconnected, timer cleared, listeners
removed) when the element's part of the page is released. A trigger marker
SHALL carry the page's token, and one with an unknown name or malformed
options SHALL bind nothing and be reported. The kind `t` SHALL be in the
shared table of marker kinds.

#### Scenario: Navigation in place
- **WHEN** a page with an interval is left by navigation in place
- **THEN** the handler never runs again

#### Scenario: Kept element of a shard rendered again
- **WHEN** a shard is rendered again and its morph keeps an element with a `visible/once` trigger that already ran, and one with a `size` trigger
- **THEN** both are bound anew from the new content: `visible` runs again when the element enters the viewport, and `size` reports the size again

### Requirement: Ref marker and methods
The runtime SHALL bind `data-ts-ref="TOKEN ID"` to the element under the
element's owner and SHALL decode a capture of type `r` to an object whose
methods call the DOM method on the element the identity names when the
method runs. A method SHALL do nothing, and throw nothing, when that element
is not in the page, lacks the method, or the method refuses the element's
state; in development mode the last two SHALL be logged once per ref and
method.

#### Scenario: Element gone
- **WHEN** a handler calls a ref's `Focus` after its element's part of the page was released
- **THEN** nothing happens and nothing is thrown

#### Scenario: Method the element refuses
- **WHEN** a handler calls `menu.ShowPopover()` and then sets a signal, and the element has no `popover` attribute
- **THEN** nothing is shown, the signal is set and no failure is reported in production

#### Scenario: Shard rendered again
- **WHEN** a shard whose content holds a ref's element is rendered again and a handler of the new content calls `Focus`
- **THEN** the element of the new content gets the focus

#### Scenario: Forged ref marker
- **WHEN** a `data-ts-ref` attribute without the page's token stands on another element
- **THEN** the ref still names the element the server rendered

### Requirement: Debug module loaded only in development
The runtime SHALL load `debug.js` only for a `data-ts-debug` marker with the
page's token on a page that announces development mode, and SHALL ignore
the marker otherwise.

#### Scenario: Forged marker on a production page
- **WHEN** a page without development mode carries `data-ts-debug` with or without the token
- **THEN** `debug.js` is not loaded and the element stays empty

### Requirement: Debug list content
The list SHALL show one line per signal and derived value the page holds,
`ID TYPE = VALUE`, in identity order, with values as text, and SHALL be
rewritten when a value changes; identities added later, and entries
replaced under a known identity, SHALL appear within a second.

#### Scenario: Value as text
- **WHEN** a string signal holds `<b>x</b>`
- **THEN** the list shows the quoted text `"<b>x</b>"` and no element is created

### Requirement: Option words of a shard marker
The start comment of a shard with options SHALL carry them as words after
the placement word: `debounce=MS`, `every=MS`, `limit=MS` and `live=GEN`, in
that order, MS the delay or the time limit in whole milliseconds (`limit=0`
meaning no limit), GEN a whole number below 2^53; a lazy placement SHALL carry
`lazy`. A number outside the limits of the shared table (`limit` from 0 to
2^31-1), a word that takes a number without one, or a word given twice SHALL
make the marker malformed: no shard is bound and no request is sent.

#### Scenario: Marker of a debounced shard
- **WHEN** a shard registered with `ui.Debounce(300*time.Millisecond)` is placed with `Component` as instance 1
- **THEN** its start comment reads `ts# TOKEN hello.results 1 debounce=300 PAYLOAD`

#### Scenario: Out of range
- **WHEN** a start comment with the page's token carries `every=10`
- **THEN** the console reports the shard as skipped and no timer is started

#### Scenario: Marker of a live polled shard
- **WHEN** a shard registered with `ui.Every(5*time.Second), ui.Live()` is placed lazily as instance 2
- **THEN** its start comment reads `ts# TOKEN tool.cards 2 lazy every=5000 live=GEN PAYLOAD`, GEN the shard's generation

#### Scenario: Live without a generation
- **WHEN** a start comment with the page's token carries `live`
- **THEN** the console reports the shard as skipped and its name is not listed on a live connection

#### Scenario: The browser reads the limit word
- **WHEN** a start comment reads `every=5000 limit=300 live=2` or `defer limit=0`, and others read `limit`, `limit=-1`, `limit=2147483648`, `live=1 limit=3` or `limit=3 debounce=5`
- **THEN** the first two give the limits 300 and 0 and the others are malformed; a shard without the word has the default limit 30000 and `limit=0` means none (`browser` `limit.wire.test.mjs`: `a shard's limit word reads in its place and range`, `a limit word's milliseconds: the default without it, none for 0`)

#### Scenario: Limited shards
- **WHEN** shards are declared with `ui.Every(5*time.Second), ui.TimeLimit(300*time.Millisecond), ui.Live()`, with `ui.TimeLimit(ui.NoLimit)` and placed with `Defer`, and with `ui.TimeLimit(2147483647*time.Millisecond)`
- **THEN** the start comments read `ts# TOKEN tool.slow 5 every=5000 limit=300 live=1 []`, `ts# TOKEN tool.patient 6 defer limit=0 []` and `ts# TOKEN tool.longest 7 limit=2147483647 []`, they read back in document order, and the table's malformed forms (`limit`, `limit=-1`, `limit=2147483648`, `limit=300 limit=300`, `limit=300 every=1000`, `live=1 limit=300`) are skipped (`internal/render` `TestShardStartsSharedTable`; the table `browser/testdata/shards.json`)

### Requirement: Bounded timers per shard instance
The runtime SHALL keep, per shard instance, at most one debounce timer, one
poll timer, one `visibilitychange` listener and one `IntersectionObserver`,
and SHALL release each when the instance's owner is released.

#### Scenario: Instance replaced
- **WHEN** a polled shard's parent renders again and places a new instance
- **THEN** only the new instance's timer remains

### Requirement: A kept element is not bound
The runtime SHALL bind no marker on or inside an element whose mark of the
whole form (`Keep()`) carries the token of its render, in a page's first
binding and after a shard's update alike, and SHALL mark no link inside it as
current. In development mode a kept element that contains a marker the walk
binds (an element's, or the comment of a text, an effect, a shard, a block, a
block's rows or the page region) SHALL be reported, in one report per document.
An element whose `data-templstack-keep` lacks the token SHALL be bound as any
other.

#### Scenario: Reactive text inside a kept element
- **WHEN** a page has `<div id="w" { Keep()... }>` holding a reactive text
- **THEN** the text is not bound, and in development mode the console says once that bindings inside a kept element are not bound

#### Scenario: A block, rows or the page region alone
- **WHEN** a kept element holds the comments of a block, of a block's rows or of the page region, and no other marker
- **THEN** in development mode the console says once that bindings inside a kept element are not bound (`browser/test/runtime.keep.test.mjs`: `development reports a kept element that holds a block alone`, `... rows alone`, `... the page region alone`)

### Requirement: Optimistic values are a layer
`SetOptimistic(v)` SHALL NOT change the signal's value. It SHALL add a layer
owned by the run that set it, and every reader in the browser (text,
attributes, toggles, derived values, effects, two-way bindings and `Get` in
handlers) SHALL see the newest live layer, or the value when there is none.
`Set` during a layer SHALL write the value, which SHALL show when the layers
end.

#### Scenario: Shown at once
- **WHEN** a handler runs `done.SetOptimistic(true)` before an awaited call, with `done` holding `false`
- **THEN** a text bound to `done` shows `true` before the call is answered

#### Scenario: Reads see the layer
- **WHEN** a handler runs `count.SetOptimistic(count.Get() + 1)` twice in quick succession with `count` holding 10
- **THEN** the page shows 12

#### Scenario: Set under a layer
- **WHEN** another handler runs `done.Set(false)` while a layer of `done` shows `true`
- **THEN** the page keeps showing `true` until the layer ends, then shows `false`

### Requirement: Runs
Each invocation of an event handler (on an element, the window or the
document), of a trigger (`on.Visible`, `on.SizeChange`, `on.Interval`) and
each execution of an `Effect` function SHALL be a run of its own, passed to
the translated function after its arguments.

#### Scenario: A trigger's run
- **WHEN** an `on.Interval` handler runs `status.SetOptimistic("saving")` and awaits a call that fails
- **THEN** `status` shows `saving` while the call is under way and its value after the failure

#### Scenario: An effect's run
- **WHEN** an `Effect` function layers `saved` with `true` and awaits a call that answers
- **THEN** `saved` shows `true` while the call is under way, and the value the function wrote afterwards once the run has ended

### Requirement: How long an optimistic value shows
A run's layers SHALL end together once the run has ended (returned, or
stopped at any call) and every shard request of the document that is
pending once the run's last writes are applied has ended (answered, failed,
refused, not sent, or superseded). Pending SHALL mean what a shard's
`Pending()` means. A request queued after that moment SHALL NOT be waited
for, and the wait SHALL last at most 30 seconds. A layer that waited for a
request whose wait ends without one (the change undone, or covered by the
request under way or by the content shown) SHALL end with the request under
way, or at once when there is none, and not after the limit. A ride that
takes over a wait SHALL take over its waiters: the layer ends when the ride's
entry lands.

#### Scenario: Result written by the handler
- **WHEN** a handler runs `done.SetOptimistic(true); done.Set(toggle.Call(id))` and the call answers `true`
- **THEN** the page shows `true` throughout, with no moment showing `false`

#### Scenario: Refresh caused by the call
- **WHEN** the call's answer names a shard in `X-Templstack-Refresh`
- **THEN** the layer shows until that shard's new content is shown, and both change in the same task, before the page is painted

#### Scenario: Failed call
- **WHEN** the call answers 500
- **THEN** the handler stops at the call and the page shows the value the signal held before, once the shard requests of that moment have ended

#### Scenario: Redirected call
- **WHEN** the call answers with a redirect
- **THEN** the layer shows until the destination replaces the page

#### Scenario: Later request not waited for
- **WHEN** the visitor types into a search shard after the run ended
- **THEN** the layer ends without waiting for that search's request

#### Scenario: Shard request that never answers
- **WHEN** a run ends while a shard request is under way that never answers
- **THEN** the layer ends 30 seconds later

#### Scenario: Dropped call
- **WHEN** a procedure with the `Drop` policy has a call under way and a second click layers `done` and calls it again
- **THEN** the second call is dropped, its layer ends, and the first click's layer shows again

#### Scenario: Replaced call
- **WHEN** a procedure with the `Latest` policy has a call under way from a run that layered `query` with `a`, and a second run layers it with `ab` and calls it again
- **THEN** the first run ends when its call is replaced, and `ab` shows until the second run's layers end

#### Scenario: Stream
- **WHEN** a handler layers `status` with `loading` and reads a stream with `Each`
- **THEN** the layer shows until the stream has ended and the shard requests of that moment have ended

#### Scenario: Debounced shard
- **WHEN** the run's last write changes an argument of a shard whose requests wait for a delay
- **THEN** the layer shows until that delay has passed and the request that follows has ended

#### Scenario: Lazy shard not loaded
- **WHEN** the run's last write changes an argument of a lazy shard instance that has not loaded
- **THEN** the layer does not wait for that instance

#### Scenario: A change undone by the next listener
- **WHEN** a handler layers `shown` and changes a shard's argument, and the next listener of the same event changes it back to the value of the request last sent
- **THEN** nothing is sent and the layer ends with the event (`browser/test/optimistic.waitEnded.test.mjs`: `a layer over a change the next listener of the event undoes ends with the event`)

#### Scenario: Debounced change undone
- **WHEN** a handler layers `shown` and changes an argument of a shard with a debounce of 300 ms, and the argument changes back inside the delay
- **THEN** nothing is sent and the layer ends when the change is undone, not after the limit (`browser/test/optimistic.waitEnded.test.mjs`: `a layer over a debounced change undone inside the debounce ends when it is undone`)

#### Scenario: Change undone while a request is in flight
- **WHEN** a request for `a` is under way, a handler layers `shown` and changes the argument to `go`, and the next listener changes it back to `a`
- **THEN** nothing is sent and the layer ends when the answer of `a` lands (`browser/test/optimistic.waitEnded.test.mjs`: `a layer over a change undone to the values of the request in flight ends when its answer lands`)

#### Scenario: A change the run caused
- **WHEN** a handler layers `shown` and changes an argument of a shard, which sends once the task is over
- **THEN** the layer shows until that request's answer is shown (`browser/test/shard.oneTaskKeeps.test.mjs`: `an optimistic layer ends after the request its run's change caused`)

#### Scenario: A ride takes the wait
- **WHEN** a handler layers `shown`, changes an argument of a debounced shard, and a call that declares the shard takes the change as its ride
- **THEN** the layer ends when the ride's entry lands, and no shard request leaves (`browser/test/optimistic.waitEnded.test.mjs`: `a layer over a debounced change a call takes as its ride ends when the ride's entry lands`)

### Requirement: Overlapping optimistic values
A signal's layers SHALL be ordered by their last `SetOptimistic`; a run that
sets the signal again SHALL replace its own layer and make it the newest. A
run that ends SHALL remove only its own layers.

#### Scenario: Two clicks, answers in order
- **WHEN** click 1 layers `done` with `true` and calls A, click 2 layers it with `false` and calls B, then A answers `true` and its handler writes it, then B answers `false` and its handler writes it
- **THEN** the page shows `true`, then `false` from click 2 until the end, and never `true` again after click 2

#### Scenario: First call fails
- **WHEN** click 1 layers `count` with 11 and click 2 with 12, and call 1 fails while call 2 is under way
- **THEN** the page keeps showing 12 until run 2 ends, then shows the signal's value

### Requirement: Bound fields end optimistic values
The visitor's input into a field bound to a signal SHALL write the signal's
value and end every layer of that signal. With `Lazy` or `Debounce` the
layers SHALL end when the waiting write is made; a click on a checkbox or
radio SHALL end them once it is not cancelled, and a cancelled click SHALL
change neither the value nor the layers.

#### Scenario: Typing during a layer
- **WHEN** a handler layered `title` with `Draft` and the visitor types `Notes` into the field bound to `title`
- **THEN** the field and every reader show `Notes`

#### Scenario: Cancelled click over a guess
- **WHEN** a handler layered `done` with `true` over `false`, the visitor clicks the bound checkbox and a listener cancels the click, then the handler's call fails
- **THEN** `done` keeps the value `false` throughout and shows `false` once the run has ended

#### Scenario: Debounced field
- **WHEN** a handler layered `title` with `Draft` and the visitor types into a field bound to `title` with `Debounce`
- **THEN** the layer shows until the delay has passed, then the field's text shows everywhere

### Requirement: Optimistic values end with their page
Layers SHALL belong to the page's signals: navigation in place SHALL drop
them with the page, and a page restored from the back-forward cache SHALL
show no layer.

#### Scenario: Back to a cached page
- **WHEN** a call redirected while a layer showed, the destination loaded as a document, and the visitor goes back
- **THEN** the restored page shows the signal's value, not the layer

### Requirement: Runtime requests carry the page's build
Every request the runtime makes with `X-Templstack-Request: 1` SHALL carry
`X-Templstack-Page` with the build the page announces on its script element;
a page that announces none SHALL send none. Other requests SHALL NOT get it.

#### Scenario: Procedure call
- **WHEN** a page of build `b1` calls a procedure
- **THEN** the request carries `X-Templstack-Page: b1`

#### Scenario: Poll
- **WHEN** a polled shard of that page renders again through the fetch of loads
- **THEN** the request carries `X-Templstack-Page: b1` too

### Requirement: A stale page reloads once
When a runtime request is answered with status 412 and an `X-Templstack-Page`
other than the page's build, the runtime SHALL reload the document and leave
the request unsettled: the waiting handler SHALL NOT continue, `Failed()`
SHALL NOT change, `Pending()` SHALL stay true until the page goes.

#### Scenario: Deploy while the page is open
- **WHEN** the server was deployed as build `b2` and a handler of a `b1` page calls a procedure
- **THEN** the document reloads once and the code after the call does not run

#### Scenario: Requests answered together
- **WHEN** a call and a shard request of a `b1` page are both answered 412 with `b2`, and a third request is sent while the reload begins
- **THEN** the page reloads once and all three stay pending; if the visitor keeps the page, all three fail

### Requirement: No reload loop
When the tab reloaded twice for stale pages within the last 60 seconds,
whatever the builds, or when `sessionStorage` is unavailable, the runtime
SHALL NOT reload: it SHALL report once and let the request fail as a stale
page (`Failed()` reads `stale page`).

#### Scenario: Rolling deploy
- **WHEN** each reloaded page meets a server of the other build, by turns
- **THEN** the tab reloads twice, and the third stale answer fails the request

#### Scenario: Old page served again
- **WHEN** after that reload the page is again of build `b1` and its next call is answered 412 with `b2`
- **THEN** no reload happens, the console reports it, and the call fails: its `Failed()` reads `stale page`

### Requirement: The leave guard before a stale reload
The reload SHALL go through the navigation's document load, so a true leave
guard asks once and the browser does not ask again. When the visitor keeps
the page, the request SHALL fail, every later request of that page SHALL fail
without asking again, and `x.Failed()` SHALL read `stale page`.

#### Scenario: Unsaved draft
- **WHEN** a guard holds for an unsaved draft and a call of the stale page is answered 412 with another build
- **THEN** the guard's question is asked once; kept, the page stays, and the call's `Failed()` reads `stale page`

### Requirement: Registering the announced service worker
When the framework's script element carries `data-templstack-worker`, the
runtime SHALL, after the window's `load` event (at once when the document
has loaded already), call `navigator.serviceWorker.register` with
`/_templstack/serviceWorker.js` and `{ type: "module", scope: "/",
updateViaCache: "none" }`, once per document. A page without the attribute
SHALL NOT load the registration module. The runtime SHALL NOT call
`update()`.

#### Scenario: After load
- **WHEN** a page announcing the worker boots before its `load` event
- **THEN** `register` is called once, after `load`, with those options

#### Scenario: No attribute
- **WHEN** a page without `data-templstack-worker` boots
- **THEN** `workerRegister.js` is not loaded and `register` is not called

#### Scenario: Navigation in place
- **WHEN** the page then follows a link in place
- **THEN** `register` is not called again

### Requirement: Registration failures are contained
Without `navigator.serviceWorker`, or when reading it throws, nothing SHALL
happen; a rejected registration SHALL be reported once in the console and
SHALL NOT be an unhandled rejection.

#### Scenario: Insecure origin
- **WHEN** `navigator.serviceWorker` is undefined
- **THEN** nothing is called and nothing is reported

#### Scenario: Registration refused
- **WHEN** `register` rejects (a policy, a missing scope header)
- **THEN** the console shows `templstack: the service worker did not register` once and no rejection is unhandled

### Requirement: Active handlers
A handler marker with the option `active` SHALL be registered with
`passive: false`, and the event view its handler receives SHALL hold the
live event's `preventDefault`, which the handler may call until its first
await. A handler without `active` SHALL be registered as before and SHALL
get no `preventDefault`. A marker with `active` beside `prevent`, `passive`,
`outside`, `debounce` or `throttle` SHALL bind nothing.

#### Scenario: Prevented only when the handler calls it
- **WHEN** a `keydown` handler with `active` calls `e.preventDefault()` for Enter only, and the visitor types `a` then Enter
- **THEN** the default of Enter is prevented and that of `a` is not

#### Scenario: Wheel on the window
- **WHEN** a `wheel` handler of the window has `active`
- **THEN** its listener is registered with `passive: false`

#### Scenario: Active with a delay
- **WHEN** a marker carries `input/active,debounce:300`
- **THEN** the runtime binds nothing and reports the reference

### Requirement: Event after a shard update

The runtime SHALL dispatch `templstack:shard` on the page's `document` after a shard's markup was replaced by an answer (a deferred shard's first load, every render again), once the update is complete, also in a view transition or a hold. The detail SHALL be `{ name, instance, elements }`, `elements` the shard's top-level elements on the page, in document order. A superseded or dropped answer and a 204 with the digest sent SHALL dispatch nothing. The event SHALL NOT bubble nor be cancelable.

#### Scenario: Render again

- **WHEN** a signal argument of shard `search` changes and the answer is put on the page
- **THEN** one `templstack:shard` with detail `{ name: "search", instance, elements }` reaches a listener on `document`, which already sees the new markup

#### Scenario: Elements of the shard

- **WHEN** an answer of a text, a `p` element and a comment replaces the shard's content
- **THEN** `detail.elements` holds that `p` element alone, as it is in the document; an answer without elements gives an empty array

#### Scenario: Superseded answer

- **WHEN** a second request of the shard is sent before the first one's answer arrives
- **THEN** the first answer dispatches nothing and the second one dispatches one event

#### Scenario: In a view transition

- **WHEN** the shard's update runs inside a view transition
- **THEN** the event is dispatched after the update ran, not before, also when the update queued a follow-up request for a value the visitor changed meanwhile

#### Scenario: Unchanged answer

- **WHEN** a poll of shard `search` is answered 204 with the digest it sent
- **THEN** no `templstack:shard` is dispatched

#### Scenario: Held update

- **WHEN** a listener of `templstack:beforeshard` held the update
- **THEN** `templstack:shard` is dispatched once the update was applied, after the hold ended

### Requirement: Event on a failed request

The runtime SHALL dispatch `templstack:error` on the page's `document` when a request of a procedure, stream, shard, resource or form failed, after its `Failed()` was set and its pending state and policy turn ended. The detail SHALL be `{ kind, name, status, reason }`: kind `procedure`, `stream`, `shard`, `resource` or `form`; status the HTTP status once headers arrived, else 0, and 0 for a `timeout` whatever arrived before it, and 412 for an act a page with another visitor's content did not send ("A page with another visitor's content sends no act"); reason the text `Failed()` shows. It SHALL NOT bubble nor be cancelable.

#### Scenario: Procedure answered 500

- **WHEN** a call of procedure `posts.remove` is answered with status 500
- **THEN** one `templstack:error` with detail `{ kind: "procedure", name: "posts.remove", status: 500, reason: "status 500" }` reaches a listener on `document`

#### Scenario: Retry from the listener

- **WHEN** a listener of `templstack:error` for a `drop` procedure calls it again
- **THEN** `Pending()` is false inside the listener and the new call is sent

#### Scenario: No answer

- **WHEN** a shard request fails without an answer, or a form submission is refused in the browser as too large
- **THEN** the event's status is 0 and its reason is `network` or `too large`

#### Scenario: A timeout after the headers

- **WHEN** a shard's, a resource's or a form's answer has its headers but its body does not end within the limit
- **THEN** the event's status is 0 and its reason is `timeout` (`browser` `shard.limit.test.mjs`: `an answer whose body never ends times out`; `resource.limit.test.mjs`: `an answer whose body never ends times out`; `form.limit.test.mjs`: `an answer whose body never ends times out`)

### Requirement: No error event without a failure

The runtime SHALL NOT dispatch `templstack:error` for a form's 422 answer with field errors, a call that was dropped (superseded, replaced by its policy, redirected, its owner released), a superseded shard answer, a form of a page already replaced in place, a request that never settles because the page reloads for another build, or an error of a stream's own function.

#### Scenario: Form errors

- **WHEN** a form submission is answered 422 with field errors
- **THEN** no `templstack:error` is dispatched

#### Scenario: Call replaced by its policy

- **WHEN** a call of a `latest` procedure is replaced by a newer call and its answer fails afterwards
- **THEN** no event is dispatched for it

#### Scenario: Form of a released page

- **WHEN** a form submission fails after its page was replaced in place
- **THEN** no `templstack:error` is dispatched on the document

#### Scenario: Stream function throws

- **WHEN** the function passed to a stream's `Each` throws
- **THEN** no `templstack:error` is dispatched

### Requirement: Page-wide busy mark

The runtime SHALL set `data-templstack-busy` on the `html` element once procedure calls, streams, shard requests or form submissions have been under way without a break for 200 ms, and SHALL remove it when none is (success, failure, abort, drop, page release). A shard's poll or live refresh, a deferred or lazy shard's first load, a live connection and a navigation in place SHALL NOT count; a redirect hands over to the navigation's mark. A left page SHALL NOT leave a count behind.

#### Scenario: Fast request

- **WHEN** a procedure call is answered within 200 ms
- **THEN** the `html` element never carries `data-templstack-busy`

#### Scenario: Slow request

- **WHEN** a procedure call has been under way for 200 ms
- **THEN** the `html` element carries `data-templstack-busy` until the call ends, then not

#### Scenario: Chain of short requests

- **WHEN** a call runs from 0 to 150 ms and another from 100 to 250 ms
- **THEN** the mark appears at 200 ms and goes at 250 ms; two short calls that never overlap show nothing

#### Scenario: Redirect

- **WHEN** a slow call is answered with a redirect followed in place
- **THEN** the busy mark goes in the same task as the navigation's own mark appears on the `html` element

#### Scenario: Overlapping requests

- **WHEN** a second call starts while the first is under way and the first ends after the mark appeared
- **THEN** the mark stays until the second call ends

#### Scenario: Poll and deferred load

- **WHEN** a deferred shard loads, or a polled shard asks again, for longer than 200 ms
- **THEN** the mark does not appear

#### Scenario: Page released

- **WHEN** the page is replaced in place while a call or a form submission of it is under way
- **THEN** the mark is removed and a later request of the next page counts from zero

#### Scenario: Push

- **WHEN** a live frame makes a shard ask again for longer than 200 ms while the live connection stays open
- **THEN** the mark does not appear

### Requirement: Leave trigger
A trigger marker named `leave`, which takes no option, SHALL register its
handler with the document while the element's part of the page lives; the
navigation runs it (client-navigation). A `leave` marker with an option
SHALL bind nothing and be reported, on the server and in the runtime alike.

#### Scenario: Marker with an option
- **WHEN** a trigger marker reads `t leave/once`
- **THEN** nothing is bound and the console names the reference

### Requirement: Calls of leave handlers survive the release
A procedure call made by a leave handler SHALL NOT be aborted when its page
is released. It SHALL be sent with `keepalive` when its request body fits
64 KiB less the bytes of the runtime's other `keepalive` requests under way
(the page's lasting calls, the live connection's detach and the abort of
direct uploads), and as an ordinary call otherwise; this SHALL be decided
before it is sent, and a call SHALL never be sent a second time because of
it: a `keepalive` request that fails may have reached the server. A call
that fails while its page is still the current one (during the leave's wait,
or when the navigation was cancelled or held) SHALL be reported as any
failed call (`Failed()`, `templstack:error`). Once the page is released, the
call's answer or failure SHALL be ignored (no events, no `templstack:error`,
no console line) and the handler SHALL stop there without a report; a call
not sent yet SHALL NOT be sent.

#### Scenario: Call answered after the swap
- **WHEN** a leave handler's call answers 5 seconds after the click and the destination was shown after 2
- **THEN** the request is not aborted, the server completes it, and nothing of the old page reacts to the answer

#### Scenario: Keepalive budget used up
- **WHEN** two leave handlers of a page each call with a body of 40 KiB
- **THEN** the first is sent with `keepalive` and the second without, each once (`browser` `navigate.leaveKeepalive.test.mjs`)

#### Scenario: Budget shared with a detach
- **WHEN** a leave handler's call has a body that fits 64 KiB alone but not beside the live connection's detach request under way
- **THEN** the call is sent without `keepalive` (`browser` `keepalive.budget.test.mjs`)

#### Scenario: Body over the budget
- **WHEN** a leave handler's call has a body of 70 KiB
- **THEN** it is sent once, without `keepalive` (`browser` `navigate.leaveKeepalive.test.mjs`, `navigate.leave.more.test.mjs`)

#### Scenario: A keepalive call without an answer
- **WHEN** a leave call sent with `keepalive` fails without an answer while its page is still the current one
- **THEN** it is not sent again, its failure is reported `network`, and `Failed()` reads `network` (`browser` `navigate.leaveKeepalive.test.mjs`)

#### Scenario: A keepalive call without an answer after the release
- **WHEN** a leave call sent with `keepalive` fails without an answer after its page was released
- **THEN** it is not sent again, and no `templstack:error`, console line or `Failed()` text results (`browser` `navigate.leaveKeepalive.test.mjs`)

#### Scenario: An ordinary call without an answer
- **WHEN** a click handler's call (not a lasting one) fails without an answer
- **THEN** it is sent once, without `keepalive`, and fails `network` (`browser` `navigate.leaveKeepalive.test.mjs`)

### Requirement: Redirect answers to leave calls
A redirect answer to a procedure call made by a leave handler SHALL NOT be
followed: the call is done, the handler stops there without a report, and
the navigation under way keeps its destination and stops waiting for that
handler.

#### Scenario: Redirect during the wait
- **WHEN** a leave handler's call is answered with a redirect to `/login` while the swap waits for it
- **THEN** the visitor's destination is shown at once and `/login` is not requested

### Requirement: Busy mark of leave calls
A leave handler's call SHALL count toward the page's busy mark until the
navigation's pending mark is on the `html` element, which takes over in the
same task, and at the latest until its page is released, also when the call
goes on after the release.

#### Scenario: Slow leave call
- **WHEN** a leave handler's call takes 10 seconds
- **THEN** during the wait the `html` element carries `data-templstack-pending` from 200 ms and never `data-templstack-busy`, and the new page carries neither while the call goes on

### Requirement: Mount trigger
A trigger marker named `mount`, which takes no option, SHALL run its handler
in a microtask after the binding pass that bound it, only when its part of
the page lives and its element is in the document then. The runtime SHALL
remember per element each mount reference that ran and SHALL NOT run it
again for that element. A `mount` marker with an option SHALL bind nothing
and be reported, on the server and in the runtime alike.

#### Scenario: Kept and new rows
- **WHEN** a shard whose row `a` ran its mount handler renders again with rows `a` and `b`, and the morph keeps `a`
- **THEN** the handler runs for `b` only

#### Scenario: Two mount handlers on one element
- **WHEN** an element carries two mount markers and its shard renders again keeping it
- **THEN** each handler ran once on the first binding, and none runs after the render

#### Scenario: Gone before the run
- **WHEN** an element with a mount marker is removed, or its part released, in the task that bound it
- **THEN** the handler does not run

#### Scenario: Replaced content
- **WHEN** a shard's update in place fails and its content is replaced by the answer
- **THEN** each mount handler of the replaced content runs, its elements being new

#### Scenario: Marker with an option
- **WHEN** a trigger marker reads `t mount/once`
- **THEN** nothing is bound and the console names the reference

### Requirement: Ping frames
A `["ping"]` frame SHALL be skipped: it reaches no function, is no failure
and may come before, between and after value frames, but not after the last
frame.

#### Scenario: Ping between values
- **WHEN** a stream sends a value, `["ping"]`, a value and `["end"]`
- **THEN** the function gets the two values and the statements after `Each` run

### Requirement: Restarting a stream
For a stream whose payload entry carries `restart`, `Each` SHALL start the
stream again after it ended or failed, after a wait of 1 s doubled per
attempt up to 30 s, plus a random part of at most a tenth. An attempt whose
answer stayed open 30 s or more SHALL bring the wait back to 1 s. A wait that
ends while the document is hidden SHALL last until it is shown. `Each` of
such a stream SHALL resolve only when the redirect it is answered with is
followed.

#### Scenario: Server ends the stream
- **WHEN** a restarting stream sends `a` and `["end"]`, and its second attempt sends `b`
- **THEN** the function gets `a`, a second request goes out after 1 s, the function gets `b`, and the statements after `Each` do not run

#### Scenario: Failures in a row
- **WHEN** every attempt of a restarting stream fails with status 500
- **THEN** the attempts go out 1, 2, 4, 8, 16, 30 and 30 seconds apart

#### Scenario: Long attempt
- **WHEN** an attempt stayed open 40 seconds after earlier failures, and then fails
- **THEN** the next attempt goes out after 1 s

#### Scenario: Hidden document
- **WHEN** the wait before an attempt ends while the document is hidden
- **THEN** no request goes out until the document is shown, and then one does at once

### Requirement: A restarting stream stops for good
A restarting stream SHALL NOT start again once the handler's part of the
page was released, a newer `Each` replaced it by its policy, its answer was
a redirect, the function of `Each` threw, or the answer was a 4xx other than
408 and 429; the last stops the handler at `Each` as a failure, the others
as for a stream that does not restart.

#### Scenario: Released while waiting
- **WHEN** the page part of a restarting stream is released during the wait
- **THEN** no request goes out and the handler stops without a report

#### Scenario: Replaced
- **WHEN** `Each` of a restarting stream with the policy `latest` runs again during the wait
- **THEN** only the new `Each` sends requests

#### Scenario: Refused
- **WHEN** an attempt of a restarting stream is answered 403
- **THEN** no attempt follows, `Failed()` is `status 403`, `Pending()` is false and the handler stops

#### Scenario: Page of another build
- **WHEN** an attempt is answered 412 naming another build
- **THEN** the page reloads once and no attempt follows; a page the visitor kept stops with `Failed()` `stale page`

### Requirement: State of a restarting stream
`Pending()` SHALL be true from the first attempt until the stream stops for
good. `Failed()` SHALL show the short text of the last failed attempt from
its failure until an answer of a later attempt opens as a stream, then the
empty string. `templstack:error` SHALL be dispatched once for each run of
failed attempts: for the first failure after the stream opened, or for the
first attempt, and not for the attempts that fail after it.

#### Scenario: State before the event
- **WHEN** `templstack:error` reaches a listener for an attempt that failed
- **THEN** `Failed()` already shows that attempt's failure

#### Scenario: Failing then open
- **WHEN** a restarting stream fails twice with status 503 and then opens
- **THEN** `Failed()` is `status 503` during both waits, `Pending()` is true throughout, one `templstack:error` was dispatched, and `Failed()` is empty once the third answer opens

### Requirement: A restarting stream at the server's end
A `["shutdown"]` frame SHALL end a stream that does not restart as a failure
(`stream failed`). A restarting stream SHALL start again without
`templstack:error` and with `Failed()` unchanged, after a wait spread
uniformly over 0 to 5 seconds, its later waits counted from 1 second; a
failure of an attempt after it SHALL follow the rule of runs of failures.

#### Scenario: Server restarted
- **WHEN** an open restarting stream gets `["shutdown"]`
- **THEN** no `templstack:error` is dispatched, `Failed()` stays empty, and the next attempt goes out within 5 seconds

#### Scenario: Stream without restart
- **WHEN** a stream that does not restart gets `["shutdown"]`
- **THEN** `Failed()` is `stream failed` and the handler stops at `Each`

### Requirement: Busy mark of a restarting stream
A restarting stream SHALL count toward the page's busy mark only while an
attempt connects, from its request until its answer opens as a stream or
fails; not while the answer stays open, and not during a wait.

#### Scenario: Open restarting stream
- **WHEN** a restarting stream's answer opens and stays open for a minute
- **THEN** the `html` element does not carry `data-templstack-busy` during that minute

#### Scenario: Attempt not answered yet
- **WHEN** an attempt's request has had no answer for 15 seconds, its function waiting before its first value
- **THEN** the `html` element carries `data-templstack-busy` and `Failed()` shows the last failure until the answer arrives

#### Scenario: Waiting restarting stream
- **WHEN** a restarting stream waits 30 s before its next attempt
- **THEN** the `html` element does not carry `data-templstack-busy` during the wait

### Requirement: A start-up module that fails to load reloads once
When the import of `exprs.js`, `pages.js` or the navigation module fails
while the runtime starts, the runtime SHALL reload the document once,
through the leave guard and a loop stop of one such reload a minute,
none without `sessionStorage`. When the stop refuses, the runtime SHALL go
on as before this change, with the failure's own report. A failed import
of `dev.js`, `debug.js` or `workerRegister.js` SHALL NOT reload.

A code module the page names that fails to import at start-up, while
`exprs.js` loaded, SHALL be probed before the reload, with a `HEAD` each
(`cache: "no-store"`, `redirect: "manual"`, `credentials: "same-origin"`).
First the code name the server reserves for this question in the page's own
runtime directory (`code-` and 24 zeros), which no module has and which the
framework alone answers 404 before any lookup and any middleware, with the
server's build in `X-Templstack-Page` (every other unknown name answers without
the build, as a refused module does): no answer, another build than the page's
or no build header SHALL reload as before, and nothing more is probed. Only when that build is the page's, the module's own address, through
its chain: a 2xx (a transient failure), a 5xx (a middleware that failed) or no
answer SHALL reload as before; any other answer, a 4xx or a redirect, means the
middleware refused the module, and the runtime SHALL NOT reload: the page
stays unbound, and the start fails with one error that names the module, says
that a page that needs no code is served with `csr=false`, and points to
`docs/middlewarecode.md`. When `exprs.js` failed too, the page SHALL reload as
before and nothing is probed. A code module that fails after start-up (a
navigation's or a shard's) SHALL send no probe and behave as before.

#### Scenario: Navigation module of a gone runtime
- **WHEN** a page's `runtime.js` and its static imports loaded, and `navigate.js` of the same runtime directory then answers 404
- **THEN** the document reloads once

#### Scenario: Expressions missing
- **WHEN** the import of `exprs.js` fails at start
- **THEN** the document reloads once, and the console does not report `templstack: start failed` before the page goes

#### Scenario: Reload refused by the loop stop
- **WHEN** the tab already reloaded once within the last 60 seconds for a start-up module that failed, and the navigation module fails again
- **THEN** no reload happens, the console reports `templstack: navigation is not available` once, the page's bindings work and links load documents

#### Scenario: Hidden page
- **WHEN** the navigation module fails while the page is hidden
- **THEN** the page reloads once it is shown, not before

#### Scenario: Document load under way
- **WHEN** the navigation module fails after a redirect answer started loading its destination as a document
- **THEN** the page does not reload

#### Scenario: Visitor keeps the page
- **WHEN** a leave guard asks before the reload and the visitor keeps the page
- **THEN** the page stays, and the failure is reported as before this change

#### Scenario: On-demand module fails
- **WHEN** the import of `workerRegister.js` or, in development mode, `dev.js` fails
- **THEN** no reload happens and the console reports the failure, as before this change

#### Scenario: Static import fails
- **WHEN** `runtime.js` or a module it imports statically answers 404
- **THEN** no runtime code runs, nothing reloads, and the page stays plain HTML

#### Scenario: A build probe that tells nothing
- **WHEN** a code module of the page fails to import at start-up and the build probe gets no answer, or a 404 naming another build, or a 404 without a build header
- **THEN** the document reloads once, and the only request is the build probe, a `HEAD` of `code-000000000000000000000000.js` (`browser/test/runtime.gone.test.mjs`: `a code module that fails at start-up: the build probe gets no answer`, `...: the build probe names another build`, `...: the build probe names no build`)

#### Scenario: A module that answers a success or a failure of the server
- **WHEN** the build probe names the page's build and the `HEAD` of the module's own address answers 200, answers 503, or gets no answer
- **THEN** the document reloads once after both probes (`browser/test/runtime.gone.test.mjs`: `a code module that fails at start-up: the module answers 200: a transient failure`, `...: the module answers 503: a failing gate`, `...: the module's probe gets no answer`)

#### Scenario: A module its middleware refused
- **WHEN** the build probe names the page's build and the `HEAD` of the module's own address answers 401, 403 or 404, or is a redirect
- **THEN** the document does not reload, `data-templstack` is not set, the failure of the start names the module and holds `refused`, `csr=false` and `docs/middlewarecode.md`, and nothing is reported to the console before it (`browser/test/runtime.gone.test.mjs`: `a code module that fails at start-up: the module answers 401`, `...: the module answers 403`, `...: the module answers 404`, `...: the module's address redirects`)

#### Scenario: The server's own answers
- **WHEN** a code module fails to import at start-up and the server answers the reserved name with the page's build and the module's address, refused by its guard with `ui.ErrorPage(w, r, 404)`, with a plain 404 (`Cache-Control: no-store`, no build); or answers the reserved name with no build
- **THEN** in the first case the runtime reports the module refused after both probes; in the second the document reloads after the build probe alone (`browser/test/code.test.mjs`: `refusedCode: the probe names the page's build, the guard refuses`, `refusedCode: the probe names no build`)

#### Scenario: Expressions failed beside a refused module
- **WHEN** `exprs.js` fails to import beside a code module that its middleware would refuse
- **THEN** the document reloads once and no probe is sent (`browser/test/runtime.gone.test.mjs`: `exprs.js failing beside a refused code module reloads without a probe`)

#### Scenario: A module that fails after start-up
- **WHEN** a code module fails to load after start-up, for a navigation or a shard
- **THEN** no probe is sent and the page does not reload (`browser/test/runtime.gone.test.mjs`: `a code module that fails after start-up, for a navigation or a shard, sends no probe`)

### Requirement: Flash trigger
A trigger marker named `flash`, which takes no option, SHALL register its
handler with its element's document while the element's part of the page
lives. The handler SHALL be called with an object `{ Kind, Text }` of two
strings for each flash announced on that document. A `flash` marker with an
option SHALL bind nothing and be reported, on the server and in the runtime
alike.

#### Scenario: Value of a flash
- **WHEN** the runtime announces the flash `{ kind: "info", text: "Saved" }` and an element carries `t flash`
- **THEN** its handler gets `{ Kind: "info", Text: "Saved" }`

#### Scenario: Marker with an option
- **WHEN** a trigger marker reads `t flash/once`
- **THEN** nothing is bound and the console names the reference

### Requirement: Failure trigger
A trigger marker named `failure`, which takes no option, SHALL register its
handler with its element's document while the element's part lives. The
handler SHALL be called with `{ Kind, Name, Status, Reason }`, three strings
and `Status` a 64-bit integer, for each failure announced on that document. A
`failure` marker with an option SHALL bind nothing and be reported.

#### Scenario: Value of a failure
- **WHEN** the runtime announces a failure `{ kind: "procedure", name: "posts.remove", status: 500, reason: "status 500" }` and an element carries `t failure`
- **THEN** its handler gets `Kind` `procedure`, `Name` `posts.remove`, `Status` the integer 500 and `Reason` `status 500`

#### Scenario: Marker with an option
- **WHEN** a trigger marker reads `t failure/debounce:100`
- **THEN** nothing is bound and the console names the reference

### Requirement: Announcing to flash and failure handlers
When the runtime announces a flash or a failure, it SHALL first dispatch the
document event as before, then call the handlers registered on that document
when the dispatch returned, in registration order, each with its own copy of
values read before the dispatch, skipping a handler whose part was released
meanwhile. A handler's failure SHALL be reported and SHALL NOT stop the
others.

#### Scenario: Script listener unchanged
- **WHEN** a call made by a failure handler fails and a page script listens for `templstack:error` on the document
- **THEN** the script gets the event with the same detail, not bubbling, not cancelable, as for any failure

#### Scenario: A handler throws
- **WHEN** the first of two failure handlers throws
- **THEN** the console reports it and the second handler runs

### Requirement: A shard over the limits is announced once
A shard request refused in the browser as too large SHALL be announced, to
the document's listeners and to failure handlers alike, when the shard first
goes over the limits, and again only after a request of it fitted, as its
console report is.

#### Scenario: Shard still over the limits
- **WHEN** a failure handler appends to a signal that is the argument of a shard over the server's limits
- **THEN** the handler runs once, a further write while the shard stays over announces nothing, and after a request of it fitted, going over again runs the handler once more

### Requirement: References resolve in the render's signal table
The runtime SHALL resolve each `[id]` and each form name a marker holds in
the signal table of the render the marker came with: the page's on load and
after a navigation in place, the answer's for a shard's new content. It
SHALL create each signal, computed or form state once, check the type the
expression declares on every reference, and create nothing no bound marker
refers to but the shard state the table holds.

#### Scenario: Two markers, one signal
- **WHEN** two handlers capture `[0]` and the table holds `[0,"i","3"]`
- **THEN** one signal holding `3` exists and a change through one handler is seen by the other

#### Scenario: Two expected types
- **WHEN** two markers refer to `[0]`, the table declares it `i`, and the second marker's expression expects `t`
- **THEN** the first binding works and the second is skipped and reported

#### Scenario: Head marker before the table
- **WHEN** a reactive attribute in the head captures a signal whose entry stands at the end of the body
- **THEN** the attribute is bound on load

#### Scenario: Navigation in place
- **WHEN** a visitor navigates in place to a page whose markers capture `[0]`
- **THEN** the new page's signal `0` holds the value of the new page's table

#### Scenario: Identity missing from the table
- **WHEN** a marker holds `[7]` and the table has no entry `7`
- **THEN** that binding is skipped, the console names its reference, and the other markers bind

#### Scenario: Entry only a kept element refers to
- **WHEN** the table holds a page-scope signal that only markers inside a whole kept element capture
- **THEN** no signal is created for it

#### Scenario: Form errors from the table
- **WHEN** two field markers capture the form `shop.order` and the table holds `["shop.order",{"Name":"is required"}]` under `f`
- **THEN** both fields show `is required` and one form state exists

### Requirement: Inline entries keep working
The runtime SHALL bind markers that carry their captures inline, as a
render without a table writes them, exactly as before this change.

#### Scenario: Static output with the runtime
- **WHEN** a page served as a file was rendered through `ui.NewContext` with `@ui.Scripts()` and holds `[0,"i","0"]` in its markers
- **THEN** its counter works

### Requirement: The signal table needs the token
The runtime SHALL read as a render's table only the last comment `ts= TOKEN
TABLE` of the page, or of the shard answer, whose token is the one announced
for that render. A table that is not well formed (members other than `s` and
`f`, a malformed entry, an identity or a form name twice) SHALL be refused
whole, with one report.

#### Scenario: Forged table in user HTML
- **WHEN** user HTML in the page holds a `ts=` comment with a guessed or missing token that redefines signal `0`
- **THEN** it is ignored and signal `0` holds the value of the real table

#### Scenario: Identity twice
- **WHEN** the table of the page holds two entries for identity `0`
- **THEN** no marker that refers to the table binds and the console reports a malformed signal table once

### Requirement: A page without its table
When markers under a root refer to a table and the root has none, the
runtime SHALL bind none of those markers, SHALL report it with one console
error for the root, and SHALL create no signal for them.

#### Scenario: Page cut in transit
- **WHEN** a page whose body ends before its table, with forty markers that refer to identities, is bound
- **THEN** none of those forty binds, one console error says the signal table is missing, and the markers that capture no signal, derived value or form bind

### Requirement: The table is released after binding
The runtime SHALL drop a parsed table once the binding pass that read it
ends, SHALL remove the page's table comment from the document once read,
and SHALL never insert a shard answer's table into the document; later
requests carry live values and need neither.

#### Scenario: After load
- **WHEN** a page with a table is bound
- **THEN** the document holds no `ts=` comment and the page works

#### Scenario: Shard answers
- **WHEN** a shard renders again twice, also when its morph fails and the content is replaced from a fresh parse
- **THEN** the document holds no `ts=` comment and the new content is bound against the answer's table

#### Scenario: Nested shard argument
- **WHEN** a shard answer places a nested shard whose argument is a signal of the outer shard's scope
- **THEN** the nested shard's argument resolves in the answer's table and the nested shard sends no request

#### Scenario: Server value wins in the table
- **WHEN** a shard's draft signal held `milk` in the request and the answer's table holds `""` for it
- **THEN** the browser's draft is empty afterwards

### Requirement: Kept state in the new content
A binding of a shard's new content that reads state whose browser value was
kept over the answer's table entry, or state the browser alone holds, SHALL
write on its first run, as for inline entries.

#### Scenario: Kept value read through the table
- **WHEN** the visitor toggles a scope signal during the request and the answer's table holds the old value
- **THEN** the binding that reads it shows the browser's value and one follow-up request is sent

### Requirement: Element looked up by its id at each call
A method of an element found by its id SHALL look the element up with the
page document's `getElementById` each time it is called, and SHALL call the
same DOM method with the same constant arguments as a ref's. With no element
of that id it SHALL do nothing; development mode SHALL log it once per id
and method.

#### Scenario: Two elements with one id
- **WHEN** two elements have the id `loadButton` and a handler calls `focus` on it by id
- **THEN** the first in document order has the focus

#### Scenario: Element of another shard
- **WHEN** a handler calls `$.byID("loadButton").focus()` and the button with that id is in another shard
- **THEN** the button has the focus

#### Scenario: Shard rendered again
- **WHEN** the shard holding `id="loadButton"` is rendered again and a handler then calls `focus` on it by id
- **THEN** the element of the new content has the focus

#### Scenario: Absent id in development mode
- **WHEN** a development page calls `focus` twice for an id no element has
- **THEN** nothing happens and the console shows one error naming the id

### Requirement: Event before a shard update

After a shard answer that changes the page was received and checked, before anything of it is applied or a view transition starts, the runtime SHALL dispatch `templstack:beforeshard` on the page's `document`, not bubbling and not cancelable, with detail `{ name, instance, hold }`, `name` and `instance` as in `templstack:shard`. Every cause of a shard update SHALL dispatch it; a 204, content equal to the last answer the instance received, a page's first render and a navigation SHALL NOT.

#### Scenario: Every cause

- **WHEN** an answer that changes the shard arrives for a refresh, a signal argument change, a poll, a frame of a live shard, the refresh header of a procedure's or form's answer, or a lazy or deferred load
- **THEN** one `templstack:beforeshard` with `name` and `instance` of the shard reaches a listener on `document` before any node of the shard changes

#### Scenario: Unchanged answer

- **WHEN** a poll is answered 204 with the digest it sent, or with content equal to the last answer
- **THEN** no `templstack:beforeshard` is dispatched

### Requirement: Holding a shard update

`hold(value)` of a `templstack:beforeshard` detail, called during dispatch any number of times by any listener, SHALL delay the update until every held thenable settled, fulfilled or rejected, or 5 seconds passed, whichever comes first. A pointer held on an element that the shard contains or that comes after its start (requirement "A shard's answer waits for a held pointer") SHALL delay it further, within the same 5 seconds. A value that is not thenable SHALL be ignored. A call after dispatch SHALL do nothing and, in development mode, be reported once. Without a hold, and with no such pointer held, the answer SHALL be applied in the same task as without a listener.

#### Scenario: No hold

- **WHEN** a listener of `templstack:beforeshard` holds nothing, or no listener is registered, and no pointer is held inside the shard or after its start
- **THEN** the answer is applied in the same task in which it was read, as before this event existed

#### Scenario: One hold

- **WHEN** a listener calls `e.detail.hold(p)` and `p` is still pending
- **THEN** no node of the shard changes and `Pending()` stays true until `p` settles; then the update is applied and `templstack:shard` follows

#### Scenario: Several holds

- **WHEN** two listeners each hold a promise
- **THEN** the update waits until both settled

#### Scenario: Rejected promise

- **WHEN** a held promise rejects
- **THEN** the update is applied as for a fulfilled one, with no failure

#### Scenario: Bound

- **WHEN** a held promise never settles
- **THEN** the update is applied 5 seconds after the event

#### Scenario: Late hold

- **WHEN** a listener keeps `hold` and calls it after dispatch, in development mode
- **THEN** nothing waits and the console reports it once

#### Scenario: Pointer held on a control

- **WHEN** a page script holds a shard's updates while a pointer is down inside it and a live frame or poll brings new content
- **THEN** no node of the shard changes until the pointer is released, the click reaches its handler, and the update is applied after

### Requirement: A held shard update

While its update is held the instance SHALL stay pending. A newer request of the instance SHALL drop the held answer as a superseded one, and the newer answer SHALL dispatch its own `templstack:beforeshard`. The instance's release SHALL drop the held answer without an error or an event.

#### Scenario: Newer answer while held

- **WHEN** a refresh sends a newer request of the instance while its last answer is held
- **THEN** the held answer is never applied and dispatches no `templstack:shard`; the newer answer dispatches its own `templstack:beforeshard`

#### Scenario: Instance released while held

- **WHEN** the page is left by navigation, or the parent shard renders again, while an update is held
- **THEN** the held update is dropped without an error or an event

### Requirement: Shard state no marker refers to
Before it drops a table, the runtime SHALL create, as a reference would, the
signal entries of shard scopes that no bound marker referred to: every
shard's for a page, the instance's and its nested shards' for a shard
answer, so that the scope's requests send them.

#### Scenario: Shard entry no marker refers to
- **WHEN** a page's table holds `["1:1","t","x"]` and no marker refers to it, and the shard of instance `1` then sends a request
- **THEN** the request carries `"1:1":["t","x"]`; an entry of another instance in a shard answer's table, or a page-scope entry, creates no signal

#### Scenario: Server value of an entry no marker refers to
- **WHEN** a shard answer's table holds `["1:1","i","2"]` for a signal the browser holds at `1`, no marker refers to it, and the visitor did not change it while the request was under way
- **THEN** the signal holds `2` and the next request sends `2`

### Requirement: Timers of ui.After belong to their part of the page
A timer that `ui.After` starts SHALL run its function once after the
delay. A timer started by an event handler or by the triggers `mount`,
`flash` or `failure` SHALL belong to the page: a render of its part SHALL
NOT cancel it, and leaving the page SHALL. A timer started by an `Effect`
function or by the triggers `visible`, `size` or `interval` SHALL be
cancelled when its part of the page is released, a page left included. A
keyed row of a block's `for` bound anew whose `Effect`'s run goes on
("Runs the new content starts again stop at the call") is not released for
that `Effect`: a timer of its function, pending or started later, SHALL run.

#### Scenario: Fires once
- **WHEN** a click handler calls `ui.After(2500*time.Millisecond, func() { copied.Set(false) })`
- **THEN** `copied` is false 2.5 seconds later, and the function does not run again

#### Scenario: Released before the delay
- **WHEN** the page that holds the button is left by in-place navigation before the delay ends
- **THEN** the function does not run

#### Scenario: Shard rendered again before the delay
- **WHEN** the shard that holds the button is rendered again before the delay ends
- **THEN** the function runs after the delay

#### Scenario: Effect's timer released before the delay
- **WHEN** an `Effect` function inside a shard calls `ui.After` and the shard is rendered again before the delay ends
- **THEN** the function does not run

#### Scenario: Effect's timer of a panel closed
- **WHEN** a block shows one of two panels outside rows, each with the same component, and the other panel shows while a `ui.After` or `ui.AfterKeyed` timer of the first one's `Effect` is pending
- **THEN** that function does not run, and a timer the new panel's `Effect` starts does

#### Scenario: Effect's timer started after its row was bound anew
- **WHEN** the function of an `Effect` in a row awaits a procedure, the row is bound anew, and the function calls `ui.After` or `ui.AfterKeyed` after the result
- **THEN** the timer's function runs after the delay

#### Scenario: Effect's timer pending while its row is bound anew
- **WHEN** two rows each have a pending `ui.After` or `ui.AfterKeyed` timer of their `Effect`, one row is bound anew twice and the other is removed
- **THEN** the function of the first runs once and the function of the removed row does not run

### Requirement: A second timer from the same call site replaces the first
A call of `ui.After` SHALL cancel the timer still pending from the same
call site of the same binding before it starts its own; a call in a loop
is one call site. The handler's binding on an element a render of its
shard kept SHALL count as the same binding, and so SHALL the `Effect` of a
keyed row bound anew whose run goes on
("Runs the new content starts again stop at the call").
Timers of other call sites, and of other bindings of the same code, SHALL
not be affected.

#### Scenario: Clicked twice
- **WHEN** a button whose handler shows a check and calls `ui.After(2500*time.Millisecond, ...)` to hide it is clicked at 0 and at 2 seconds
- **THEN** the check hides at 4.5 seconds, not at 2.5

#### Scenario: Two buttons of one loop
- **WHEN** two buttons rendered from the same handler code are clicked one after the other
- **THEN** each one's function runs after its own delay

#### Scenario: Clicked again after a render
- **WHEN** Save shows "Saved" and calls `ui.After(1*time.Second, ...)` to hide it, its shard renders again and keeps the button, and Save is clicked again half a second later
- **THEN** "Saved" hides a second after the second click, not after the first

#### Scenario: Restarted by the row bound anew
- **WHEN** the function of an `Effect` in a row calls `ui.After` with 2 s, and 1 s later the row is bound anew and a change calls the function again
- **THEN** the first timer does not run and the second runs 2 s after the second call

### Requirement: Copying text in the browser
`ui.CopyText(text)` SHALL write `text` to the clipboard with
`navigator.clipboard.writeText` and give true once the write succeeded;
false without `navigator.clipboard` (a page that is not a secure context)
or when the write is refused. The handler SHALL go on after it either way.

#### Scenario: Refused write
- **WHEN** the browser rejects the write
- **THEN** the call gives false and the handler's else branch runs

#### Scenario: No clipboard
- **WHEN** the page has no `navigator.clipboard`
- **THEN** the call gives false and nothing is thrown

### Requirement: Vibrating in the browser
`ui.Vibrate` SHALL call `navigator.vibrate` with the durations in
milliseconds, and do nothing, and throw nothing, where `navigator.vibrate`
is missing or throws.

#### Scenario: No vibration support
- **WHEN** a handler calls `ui.Vibrate(20*time.Millisecond)` in a browser without `navigator.vibrate`
- **THEN** nothing happens and the handler goes on

### Requirement: Posting to the page's service worker
`ui.PostToWorker(message)` SHALL post the string to the active worker of
the registration that `navigator.serviceWorker.ready` gives, also before
the worker controls the page, and do nothing, and throw nothing, without
`navigator.serviceWorker` or where reading it throws.

#### Scenario: Posted on mount
- **WHEN** an `on.Mount` handler calls `ui.PostToWorker("hello")` on the first load of a page with the application's own worker
- **THEN** the worker receives `hello` once it is active

#### Scenario: No service worker
- **WHEN** the page has no `navigator.serviceWorker`
- **THEN** nothing happens and nothing is thrown

### Requirement: Typing is left alone
A handler with `notEditable` SHALL not run, and its `prevent` SHALL not
act, when the event's target, the first node of its composed path (inside
an open shadow root) or else its `target`, is an HTML `<input>` of a type
other than checkbox, radio, button, submit, reset, range, color, file and
image, a `<textarea>`, a `<select>`, or an element whose
`isContentEditable` is true. The members SHALL be read from the
prototypes, so an element named after one cannot change the answer.

#### Scenario: Space typed in a field
- **WHEN** the window has a `keydown` handler with `prevent,keys:space,notEditable` and the visitor types a space in a text input
- **THEN** the handler does not run and the input gets the space

#### Scenario: Space on the page
- **WHEN** the visitor presses space with the focus on the body
- **THEN** the handler runs and the page does not scroll

#### Scenario: Checkbox
- **WHEN** the visitor presses space on a focused checkbox
- **THEN** the handler runs

#### Scenario: Input of another namespace
- **WHEN** the event's target is an `input` element inside `<math>`
- **THEN** the handler runs and nothing is thrown

### Requirement: The ready event
When the runtime sets `data-templstack="ready"` on the `html` element, it
SHALL dispatch `templstack:ready` on the document, once per document load,
not bubbling and not cancelable. A navigation in place SHALL keep the
attribute and dispatch no second event.

#### Scenario: A script waits for the page
- **WHEN** a module script of the page registers a listener of `templstack:ready` before the runtime has bound the page
- **THEN** the listener runs once, after the handlers are bound

#### Scenario: Navigation in place
- **WHEN** the visitor follows a link in place
- **THEN** no `templstack:ready` is dispatched and the attribute stays `ready`

### Requirement: Runs the new content starts again stop at the call
The run of an `Effect` function and of the triggers `visible`, `size` and
`interval`, which the new content runs again, SHALL stop at a call under
way when its part of the page is replaced, without a report; a stream read
SHALL end with its part.

For an `Effect` of a block that a render of the block binds anew, the
following holds. When a render of a block binds anew a row of its `for` that
the browser renders one by one, and the row has a key that does not repeat in
its list and keeps its element, a function of an `Effect` of the row from which
an `Effect` of the new binding goes on (`client-reactivity`, "Effects run after
a change") and that awaits a procedure call, a stream, `ui.CopyText` or a
resource read SHALL run to its end with the captures it started with, whether
the server or the browser rendered the row; the runtime SHALL NOT call the function again or send a
request again because of it, and a call owed to the new binding SHALL start
only after the old call, or the stream it reads, has ended. A `ui.After` or
`ui.AfterKeyed` timer of that function SHALL run, whether it was pending at
the re-bind or started after it, and a later call from the same call site, or
with the same key in that row, SHALL replace it. When the row is removed,
when its block, shard or page part is released, when no `Effect` of the row's
new binding goes on from the function's (its branch closes, or another call
takes its place), or when a render binds an `Effect` of a block anew anywhere else (outside rows, or in a row that is not
rendered one by one, has no key or has a key that repeats), the function
SHALL stop at its await without an error report, its stream's request SHALL
be aborted and its pending timers SHALL be cancelled. A closed panel's stream
is so aborted, but a procedure call it awaits is not: the first call of the
panel shown in its place waits for that answer.

The browser renders the rows of a `for` one by one when the loop ranges over
a slice in the block's own body and each row is one element, or one call
without children of a component of the package whose body is one element,
after `{{ }}` declarations, with no space written by templ after the row. It
does not for a row of two elements, with text beside the element or an `if`
around it; for an inline row (`<a>`, `<span>`, `<button>`) when text or
something inline follows the loop, or a component call when text follows it;
for a loop in a component the block calls, in the children given to a call or
inside another `for`; or for a `for` over an int, with a condition or with
three clauses. A render of the block stops the function in each of their
rows, keyed or not, unless the loop stands inside a keyed row that is
rendered one by one. A keyed row counts as anywhere else where its element is
replaced, or where the parser moves its markup (a `<tr>` without its
`<tbody>`).

Known limits: inside one keyed row a function may still go on for another
`Effect`, or stop. The effects of a `for` without keys inside the keyed row are
found by their place: when the first of two inner rows is removed, its
function goes on and the second's stops; so it is for an inner row that is a
call (`@Item(t)`, its key inside the component) and holds only effects. A
component value placed once (`@v`)
that becomes another one of the same component has the first one's function go
on for the second. Where else an `Effect` is not found by its call
(`client-reactivity`, "Effects run after a change"), the kept comment tells, by
its place.

#### Scenario: Effect replaced during a call
- **WHEN** an `Effect` function inside a shard awaits a call and the shard's content is replaced before the result arrives
- **THEN** the statements after the call do not run, and the new content's effect runs its own call when its value changes

#### Scenario: Interval replaced during a call
- **WHEN** an `on.Interval` handler inside a shard awaits a call and the shard's content is replaced before the result arrives
- **THEN** the statements after the call do not run

#### Scenario: A row bound anew during the call
- **WHEN** the function of an `Effect` in a keyed row awaits a procedure and a render of the block gives the row other data before the result arrives
- **THEN** the statements after the call run with the data the function started with, the function is not called again, no further request is sent and no error is reported

#### Scenario: A row removed during the call
- **WHEN** the function of an `Effect` in a row awaits a procedure and the row is removed before the result arrives, bound anew before that or not
- **THEN** the statements after the call do not run, no further request is sent and no error is reported

#### Scenario: A page left during the call
- **WHEN** the function of an `Effect` in a row awaits a procedure and the page is left before the result arrives, the row bound anew before that or not
- **THEN** the statements after the call do not run, no further request is sent and no error is reported

#### Scenario: A change after the row was bound anew
- **WHEN** a row is bound anew while the function of its `Effect` awaits a procedure, and then a signal its expression reads changes
- **THEN** no request is sent while the first is under way; after it the function runs to its end and is then called once with the new value and the new row, and what that call sets stays

#### Scenario: Bound anew again and again during one run
- **WHEN** a function that awaits two calls one after the other has its row bound anew twice during the first and once during the second
- **THEN** it ends once, having sent its two requests, and no error is reported

#### Scenario: A clipboard write awaited
- **WHEN** the function of an `Effect` in a row awaits `ui.CopyText` and the row is bound anew before the write ends
- **THEN** the statements after it run, and no error is reported

#### Scenario: A row removed during a clipboard write
- **WHEN** the function of an `Effect` in a row awaits `ui.CopyText` and the row is removed before the write ends
- **THEN** the statements after it do not run, and no error is reported

#### Scenario: A row that keeps changing its value, bound anew during each call
- **WHEN** the function of an `Effect` in a row awaits a call and then changes the signal its expression reads, and the row is bound anew during each call
- **THEN** the effect is slowed to one call per second and the console says so

#### Scenario: A stream reached after a call
- **WHEN** the function of an `Effect` in a row awaits a procedure, the row is bound anew before the result arrives, and the function then reads a stream with `Each`
- **THEN** the stream is read with one request, its values arrive, the statements after `Each` run when it ends and no error is reported

#### Scenario: A stream under way at the re-bind
- **WHEN** the function of an `Effect` in a row reads a stream with `Each` and the row is bound anew
- **THEN** the request is not aborted, no second one is sent, the values go on arriving and the statements after `Each` run when it ends

#### Scenario: A stream of a row removed or a page left
- **WHEN** the function of an `Effect` in a row reads a stream with `Each`, the row is bound anew, and then the row is removed or the page left
- **THEN** the request is aborted, the statements after `Each` do not run and no error is reported

#### Scenario: A shard around the list rendered again
- **WHEN** the function of an `Effect` in a row awaits a procedure and the shard around the list is rendered again before the result arrives
- **THEN** the statements after the call do not run, the function sends no further request and no error is reported

#### Scenario: A block rendered whole
- **WHEN** the function of an `Effect` in a keyed row awaits a procedure and a render of the whole block gives the row other data
- **THEN** it runs to its end with the data it started with and nothing is called again

#### Scenario: A row without a key
- **WHEN** the function of an `Effect` in a row without a key awaits a procedure and a render of the block binds that place anew, the row having shifted, stayed or been rendered with the whole block
- **THEN** the statements after the call do not run, no further request is sent and no error is reported

#### Scenario: A row whose key repeats
- **WHEN** the function of an `Effect` in a row awaits a procedure and a render of the block leaves its list with a repeated key and binds the row anew
- **THEN** the statements after the call do not run, no further request is sent and no error is reported

#### Scenario: A change while a stream is open
- **WHEN** a keyed row is bound anew while the function of its `Effect` reads a stream, and then a signal its expression reads changes
- **THEN** no second request is sent while the stream is open; after its end the function is called once with the new value and the new row, and sends one request

#### Scenario: A panel closed during a call
- **WHEN** a block shows one of two panels outside rows, each with the same component, and the other panel shows while the function of the first one's `Effect` awaits a procedure
- **THEN** the statements after the call do not run and no error is reported

#### Scenario: A panel closed during a stream
- **WHEN** the other panel shows while the function of the first one's `Effect` reads a stream
- **THEN** the request is aborted, a change then has the new panel's `Effect` read the stream without waiting for the old one, and no error is reported

#### Scenario: Two branches with one component in a keyed row
- **WHEN** a keyed row shows one of two branches that call the same component in the same element, and the branch flips while the first one's `Effect` awaits a call, has a pending `ui.After` or reads a stream
- **THEN** the statements after the call do not run, the timer does not fire, the stream is aborted, and the other branch's `Effect` starts anew, held back by none of it (`browser` `runtime.rowEffectPath.test.mjs`: `A4 a branch gives way to one with the same component: none goes on`)

#### Scenario: Known limit: two branches with one component in a keyed row
- **WHEN** a keyed row of a block generated before effects had paths shows one of two branches that call the same component in the same element, and the branch flips while the first one's `Effect` has a pending `ui.After` or reads a stream
- **THEN** that timer fires, the stream is not aborted, and the other branch's call is made only after the stream ends (`browser` `runtime.rowEffectAwait.test.mjs`: `in one keyed row, of calls the scopes do not tell apart, one goes on for the one that replaces it`)

#### Scenario: A text before the Effect during a run
- **WHEN** a render of the block puts a text before an `Effect` of a keyed row whose function awaits a call, has a pending `ui.After` or reads a stream
- **THEN** the call ends with nothing called again, the timer fires and the stream stays open (`browser` `runtime.rowEffectPath.test.mjs`: `A1 a text comes before an Effect: x on for itself`)

#### Scenario: A branch gives way to one with the same markup outside rows
- **WHEN** outside rows a branch gives way to another with the same component, markup and captures while the first one's `Effect` has a pending `ui.After` or reads a stream
- **THEN** the timer does not fire, the stream is aborted and the new `Effect` is not held back by it (`browser` `runtime.rowEffectPath.test.mjs`: `outside rows a branch gives way to one with the same markup and captures: it stops, and a change is handed over once`)

### Requirement: A run's reference reaches its own element
A ref decoded by a render SHALL act on the element that render bound for its
identity while that element is in the page, and SHALL do nothing, throwing
nothing, once it is not, also when the identity names another element now,
or once the ref's page was left. A ref whose identity that render did not
bind SHALL act on the element the identity names when the method runs.

#### Scenario: Element kept by the render
- **WHEN** a handler awaiting a call calls `Focus` on a ref after its shard rendered again and the morph kept the element
- **THEN** that element gets the focus

#### Scenario: Identity moved to another element
- **WHEN** a handler awaiting a call calls `Focus` on a ref after its shard rendered again, its element was removed and the identity now names another element
- **THEN** neither element gets the focus and nothing is thrown

#### Scenario: Keyed row moved
- **WHEN** a handler of a keyed row awaiting a call calls `Focus` on its ref after the row moved, and the identity now names another row's element
- **THEN** the row's own element gets the focus

#### Scenario: Page left
- **WHEN** a ref of a page left by in-place navigation is used, and its element was carried into the next page with `data-templstack-keep`
- **THEN** nothing happens and nothing is thrown

### Requirement: The runtime runs under Trusted Types
Where the browser has Trusted Types, the runtime SHALL create one policy
named `templstack` and SHALL pass through it every value it gives a sink
that parses HTML or loads a script: the HTML of a shard's answer, the HTML
of a page fetched for a navigation in place, the HTML it renders from
translated templates for a block, and the service worker's address.

#### Scenario: Strict Trusted Types policy
- **WHEN** pages are served under `require-trusted-types-for 'script'; trusted-types templstack`
- **THEN** a shard is rendered again, a block is rendered again in the browser, a form's validation error is shown in place, a navigation in place swaps the page without a document load, and the service worker registers, with no policy violation

#### Scenario: Browser without Trusted Types
- **WHEN** the browser has no `trustedTypes`
- **THEN** the sinks receive plain strings, as before

### Requirement: The runtime's policy vouches for its own values only
The `templstack` policy SHALL return HTML unchanged, SHALL refuse every
script URL but the service worker's address on the runtime's origin, and
SHALL have no script rule.

#### Scenario: Another script URL
- **WHEN** the policy is asked for a script URL other than the worker's address, such as another origin, a query added, or a `data:` or `blob:` URL
- **THEN** it throws

#### Scenario: No script rule
- **WHEN** the policy is created
- **THEN** its rules hold no `createScript`

### Requirement: A refused policy is reported once
When the browser refuses the `templstack` policy, the runtime SHALL report
it in one console error naming the directive `trusted-types templstack`, and
SHALL keep working where no sink is involved.

#### Scenario: Policy not allowed
- **WHEN** the page is served under `require-trusted-types-for 'script'; trusted-types other`
- **THEN** the console shows one error of the runtime naming `trusted-types templstack`, and the page binds and its handlers run

### Requirement: A restarting stream rides the live connection
An attempt of a restarting stream SHALL wait for the page's live connection
to open, not counted in the busy mark, send its stream request with
`X-Templstack-Attach: CONN.ID`, ID a counter of the connection, and hand the
function each value of the connection's frames for its ID, in order, frames
that arrive before the attach answer included. A stream without `restart`
SHALL never attach.

#### Scenario: One lasting request per page
- **WHEN** a page shows a live shard and runs a restarting stream
- **THEN** it holds one lasting request

### Requirement: Ends of an attached attempt
`["end", ID]` SHALL end an attached attempt as `["end"]` does, `["fail", ID]`
as `["fail"]`, the connection's `["shutdown"]` as a direct stream's
shutdown, and a lost connection as a cut stream (`stream failed`). The
release of the handler SHALL send one detach per task for all its released
streams, with `keepalive` when the request fits the runtime's keepalive
budget (the same budget as a leave call's), and without it otherwise.

#### Scenario: Release
- **WHEN** the handlers of two attached streams are released in one task
- **THEN** one detach request names both IDs, sent with `keepalive` (`browser` `stream.attach.test.mjs`)

### Requirement: Planned ends restart quietly
An attached attempt that the connection's planned end cut (its reconnect,
the page hidden, a changed session, live names that could not change in
place) SHALL start again when the page is visible, with no `Failed()` and
no `templstack:error`: at once after an attempt that stayed open 30 s, else
after the growing wait. An open restarting stream SHALL therefore stop
while its page is hidden. An attempt SHALL be flagged, so that its answer sends no
news of a session change (capability `live-shards`, "Requests whose answers
are no news"), only when the answer to the attempt before it said that the
session changed, a reconnect of the live connection ended that attempt, and
the page stayed shown until the new request leaves, also while the connection
opens: the stream's own loop. A reconnect alone, the server's at the
connection's maximum age too, a loss, a shutdown or a hidden page SHALL leave
it unflagged, as is the first attempt.

#### Scenario: Hidden while open
- **WHEN** an attached restarting stream's page is hidden and shown again
- **THEN** the stream ends while hidden, attaches again when shown, and `Failed()` stays empty without `templstack:error`

#### Scenario: A start that ends its own connection
- **WHEN** each attach of a stream makes the connection's planned end at once
- **THEN** the attempts come after 1, 2, 4 seconds and so on, never in a loop

#### Scenario: Names changed in place
- **WHEN** the page's live names change while a restarting stream is attached
- **THEN** the stream keeps its run and its attach

#### Scenario: Which attaches are flagged
- **WHEN** a restarting stream's attach is answered and its connection ends six ways: a `["reconnect"]` after an answer without `X-Templstack-Live`; after one with it, a `["reconnect"]`, then the same with the page hidden during the wait, or while the new connection opens; the page hidden at the end; a lost connection
- **THEN** only the second case's next attach is flagged (`browser/test/stream.attach.test.mjs`: `an attach is mute (its answer is no news of a session change) only after one that told of a change`)

#### Scenario: The flag is of one attach
- **WHEN** the flagged attach is answered without `X-Templstack-Live` and a `["reconnect"]` ends it
- **THEN** the attach after it is not flagged (`stream.attach.test.mjs`: `an attach is mute (its answer is no news of a session change) only after one that told of a change`)

#### Scenario: An attach that cuts itself off
- **WHEN** each attach's answer says the session changed, in two tabs
- **THEN** each tab's first attach sends news and none that follows does, the streams attaching again while the live parts rest (`browser/test/sessionNews.causes.test.mjs`: `a restarting stream that its own attach cuts off sends no news for attaching again`)

### Requirement: Falling back to a direct stream
An attempt SHALL read the stream directly, as before, when the live
connection is capped (429, 503) or refused, or the attach is answered
`full`; on `stale` it SHALL make the connection again and attach once more,
and on a second `stale` read directly. When another tab's news
ended the connection meanwhile, a `stale` or `full` answer SHALL end the
attempt as that connection's planned end instead: the news makes the
connection again, and the attempt that follows rides it.

#### Scenario: Full server
- **WHEN** the live connection is answered 503 and a restarting stream starts
- **THEN** the stream's request carries no attach header and its values arrive in its own answer

#### Scenario: Stale or full after news
- **WHEN** news ended the connection of an attach that is then answered `stale` or `full`
- **THEN** the stream makes no connection of its own and attaches again on the one the news made (`browser/test/stream.attach.test.mjs`: `an attach that news left without its connection is not followed, whatever its own answer`)

### Requirement: Kept style through the style object
When a shard answer changes the `style` attribute of a kept element with a
`Style` marker of the answer's token, the runtime SHALL set its declarations
through the style object when the text is in the server's form, and leave it
otherwise. Any other kept element SHALL get the attribute written.

#### Scenario: Strict policy, new width
- **WHEN** a kept element with a `Style` marker changes from `width:10px;` to `width:20px;` in a shard answer under `style-src 'self'`
- **THEN** the element is 20 pixels wide and no policy violation is reported

#### Scenario: Style gone from the answer
- **WHEN** a kept element with a `Style` marker took `color:red;` from one shard answer and the next answer gives it no `style`
- **THEN** it has no colour, also after its bindings run again

#### Scenario: Element without a marker
- **WHEN** a kept plain element's `style` changes in a shard answer under `style-src 'self'`
- **THEN** its computed style is unchanged and the policy reports a violation

#### Scenario: New element without a marker
- **WHEN** a shard answer under `style-src 'self'` brings a new plain element with a `style` attribute
- **THEN** the style does not apply and the policy reports a violation, as in the first document

### Requirement: Code files by their content names
The runtime SHALL import `exprs.js` and `pages.js` under the name its own
script elements announce in `data-templstack-exprs` and
`data-templstack-pages`, through the code module import, only when one
value is announced and it matches `^exprs-[0-9a-f]{24}\.js$` or
`^pages-[0-9a-f]{24}\.js$`; otherwise by the plain literal import.

#### Scenario: Announced names
- **WHEN** the page announces `exprs-X.js` and `pages-Y.js`
- **THEN** the runtime imports those two names beside itself, and no plain file

#### Scenario: Value of another form
- **WHEN** an announced value has the wrong length, upper-case digits, a path separator, `..`, a query, a fragment, a scheme, or the other file's stem
- **THEN** the runtime imports the plain file, and the code module import never sees the value

#### Scenario: Name no longer served
- **WHEN** the server answers 404 for the announced names at start
- **THEN** the document reloads once, as for a start-up module that fails to load

### Requirement: A runtime that fails to load reloads once
A page written with `ui.Scripts()` SHALL reload once when its runtime's module
script fails to load, under the loop stop of a start-up module that fails,
when the page is shown. A page answering a request that is not GET or HEAD, or
whose runtime started, SHALL NOT reload this way. `recover.js` SHALL read the
document's members it uses (`currentScript`, `documentElement`,
`visibilityState`, `addEventListener`, `removeEventListener`) from the
document's prototypes, so that no named element of the markup, such as `<img
name="currentScript">`, turns the reload off or misleads it.

#### Scenario: A module fails while the page loads
- **WHEN** a module of the runtime's static graph fails to fetch on the first document load only
- **THEN** the page reloads once and its runtime is ready after it

#### Scenario: A module that always fails
- **WHEN** a module of the runtime's static graph fails to fetch on every load
- **THEN** the page reloads once, then stays plain HTML: two document requests

#### Scenario: Hidden page
- **WHEN** the runtime fails to load while the page is hidden
- **THEN** the page reloads once it is shown, not before

#### Scenario: Without sessionStorage
- **WHEN** the runtime fails to load and `sessionStorage` throws
- **THEN** the page does not reload

#### Scenario: Answer to a form's submission
- **WHEN** a page is rendered for a POST
- **THEN** it carries no `recover.js` element, and its head digest equals the GET answer's

#### Scenario: Markup that shadows the document's members
- **WHEN** an element of the page is named like one of those members and the runtime fails to load while the page is hidden
- **THEN** nothing reloads until the page is shown, which reloads it once and removes the listener (`browser/test/recover.test.mjs`: `an element named X hides nothing from the recovery`, one test for each member)

### Requirement: The builder writes field bindings
A render of the browser's builder SHALL write `BindField(s, name, option)`,
`BindAt(rows, key, name, option)` and their content and `open` forms as the
server writes them, the markup byte for byte but for the payload: the
attributes of the field (`value` of the field's text, or `checked` for a
bool, or `open`), and `data-ts-model="TOKEN @N [option]"`, `@N` an entry of
the render's live list holding the signal, the path and the key, where the
server's marker holds JSON. `BindAt` SHALL write the field of the first row
whose key is the given one, and the zero value of the field's kind when no
row has it. The builder SHALL throw where the server panics: `Lazy` or
`Debounce` on a bool field (`a checkbox or details element writes its signal
at once; Lazy and Debounce apply to text and number fields`), and a binding
of the `open` form to a field that is not a bool (`ref.OpenRef: a binding on
<details> takes a bool: its open state`). The bind pass SHALL read `@N` from
the live list, and the field SHALL work as on the server's page.

#### Scenario: The same markup
- **WHEN** the cases `BindField`, `BindFieldForms`, `BindFieldAwkward`, `BindAt`, `BindAtAwkward`, `BindAtRows` and `BindFieldRows` of `markertwins.json` render in the browser
- **THEN** each equals the server's markup, payloads aside, with the same identities, awkward text included

#### Scenario: Typing
- **WHEN** a visitor types into a bound text field, a number field and a checkbox
- **THEN** the field of the struct the signal holds takes the value, and a change of the signal shows in the fields; a number field keeps text that means the value while it has the focus

#### Scenario: Lazy
- **WHEN** a field is bound with `Lazy`
- **THEN** it writes the signal on change only, as on the server's page

#### Scenario: A row's field
- **WHEN** a field is bound with `BindAt` to a key and a visitor types
- **THEN** the field of the row of that key takes the value, and a key no row has writes nothing

#### Scenario: A binding the server refuses
- **WHEN** `b.bindField("field", p, "Admin", "lazy")` or `b.bindField("open", p, "Name", "")` is called
- **THEN** each throws with the server's text, and `b.bindAt("field", list, 1n, "Price", "")` of a key no row has writes the field's zero value

#### Scenario: A block rendered again
- **WHEN** a block rendered again holds a bound field with the focus, a caret and typed text
- **THEN** the element is the same, the value is not written again, the caret stays, the binding of the new render writes, and the rows the block adds are bound too

#### Scenario: Rows that move
- **WHEN** a row the block added is typed into and the rows move
- **THEN** the row keeps its state and its element by its key

### Requirement: The builder writes the leave guard
The builder SHALL write `ConfirmLeave(condition, message)` as the server
does, `data-ts-c.N="TOKEN g leave @N"`, `@N` a live entry holding the
condition's expression, its captures and the message; `guard.js` SHALL take
the message from the entry when its payload starts with `@`, and from the
payload's last member, a string, otherwise. The guard SHALL ask before a
navigation with its message while its condition is true, stay on the page
when refused, ask nothing when false, and ask no longer once the block
removed its element.

#### Scenario: The same markup
- **WHEN** the cases `ConfirmLeave` and `ConfirmLeaveTwo` of `markertwins.json` render in the browser
- **THEN** each equals the server's markup, payloads aside, with the same identities

#### Scenario: Asking
- **WHEN** a page's guard, as the server wrote it and as a block rendered it in the browser, has a true condition and a link is followed
- **THEN** `confirm` is asked with the message; refused, the page stays and nothing navigates; with a false condition it asks nothing

#### Scenario: The block removed it
- **WHEN** the block that holds the guard removes its element
- **THEN** a navigation asks nothing

### Requirement: The builder writes the leave, flash and failure triggers
`b.on("t", ...)` SHALL write the marker of `on.Leave`, `on.Flash` and
`on.Failure` as the server writes them, and the triggers SHALL run in markup
the browser renders as on the server's: `on.Leave` when the page is left in
place, `on.Flash` and `on.Failure` for what the runtime announces, none once
the block removed their element.

#### Scenario: The same markup
- **WHEN** the cases `Triggers`, `Mixed` and `Block` of `markertwins.json` render in the browser
- **THEN** each equals the server's markup, payloads aside, with the same identities

#### Scenario: Leave
- **WHEN** the page is left in place, with the trigger as the server wrote it and as a block rendered it again in the browser
- **THEN** `on.Leave` runs, and it does not run once the block removed its element

#### Scenario: Flash and failure
- **WHEN** the runtime announces a flash and a request failure
- **THEN** `on.Flash` and `on.Failure` run with them, on both sides, and not once the block removed them

### Requirement: The twin table of the markers
`browser/testdata/markertwins.json` SHALL hold, for each case, the template,
the server's markup with the token written `T`, held to the server's render
by `rx/ref` `TestMarkersTwins`; every case SHALL have a browser view and every
view a case. A browser render SHALL write the same markup, the bytes outside
the markers' payloads equal, and the same signal identities, those of the
two-way bindings included; a block's first run that adopts the identities
its end comment lists SHALL write the server's content with the same
identities; rows the browser adds SHALL write the server's form, their state
without an identity, and a page view's slots SHALL name it.

#### Scenario: The table is complete
- **WHEN** the table's cases and the views of the test are listed
- **THEN** they are the same set

#### Scenario: Only the payloads differ
- **WHEN** every case renders in the browser and the markers and comments are stripped from it and from the server's markup
- **THEN** the remaining bytes are equal

#### Scenario: The comparison can tell
- **WHEN** a binding of another field, or a guard of another kind (`t leave` for `g leave`), is compared with the server's markup
- **THEN** the comparison finds a difference

#### Scenario: A block adopts the identities
- **WHEN** the blocks of `BindAtRows`, `BindFieldRows` and `Block` run in the browser from the identities the server's end comment lists
- **THEN** each writes the server's content with the server's identities

#### Scenario: Rows the browser adds
- **WHEN** the browser adds a row with a bound field and a checkbox, in a block and in a page view
- **THEN** the markup is the server's form with `@N` payloads; the page view's slots name the state `0:2`, a block's new row has none

### Requirement: The marker module loads on demand
`blockMarkers.js` SHALL load only with a module of generated code that calls
`b.bindField`, `b.bindAt` or `b.guard`, after `formRender.js` when both are
needed, and once; a table of expressions without these calls SHALL not import
it. Before it loads the builder SHALL have none of its methods, and once it
did, the builder SHALL have `bindField`, `bindAt` and `guard`. The generator
writes these calls for `BindField`, `BindAt` and `ConfirmLeave` in a block or a
view, and so the import.

#### Scenario: Where it is imported
- **WHEN** a module's source calls `b.bindField`, `b.bindAt` or `b.guard`
- **THEN** it imports `./blockMarkers.js`, after `./formRender.js` when it calls `b.formAttrs` too

#### Scenario: Where it is not
- **WHEN** a module's source calls `b.bind`, `b.on` or a method named `guard` of another object, or a table has no such call
- **THEN** it imports nothing of `blockMarkers.js`; and a table with a guard imports it once

#### Scenario: The builder's methods
- **WHEN** `blockMarkers.js` has not been imported, and when it has
- **THEN** the builder has none of its three methods, and has all three

#### Scenario: Generated code
- **WHEN** the view of a page that binds fields and guards the page is generated, and the view of a page that does not
- **THEN** the first module imports `./blockMarkers.js` once and calls `b.bindField(`, the second imports nothing of it

### Requirement: Optional values on the wire
The capture type `?` followed by `b`, `i`, `f` or `t` SHALL be the optional
bool, int, float or string, a `*bool`, `*int`, `*float64` or `*string`
of a page, of a struct field, of a slice element or of a signal's content: it
SHALL be a capture's type at any depth (`?i`, `[?i]`, `{A:?b,B:[?t]}`, `s?f`),
and a value type inside a value or a signal's content, but never a signal's own
type (`s?b` as a value type is refused), so that `?`, `??t`, `?t?`, `?[t]`,
`?{}`, `?s`, `?p`, `?x`, `?bb`, `[?]` and `{A:?}` SHALL be refused. Its value
SHALL be `null` or the scalar's own form (an `int` as a BigInt from its decimal
string, a `float64` from its string, a `bool`, a `string`), and anything else
(`undefined`, a number where the scalar is a string, a text where it is a bool,
a list, an object, an out-of-range or malformed `int`) SHALL be refused with
the plain scalar's error (`string expected` for an optional string). The
server SHALL write `null` for nil and the scalar's form for any other, and
`null` SHALL be refused where the type is not optional. The browser's equality
(`sameValue`) SHALL tell nil from `false`, `0` and `""`, and a struct or slice
with nil fields from one decoded anew only by what differs, so that a signal of
an optional value notifies when it goes from nil to `false`, `0` or `""` and
back, and a struct with a nil field does not count as changed when it did not
change.

#### Scenario: The type
- **WHEN** the wire parses `?b`, `[?i]`, `s?f` and `?t` as capture types, `?t` as a value type, and `?`, `??t`, `?t?`, `?[t]`, `?{}`, `?s`, `?p` and `[?]` as capture types
- **THEN** `?b`, `[?i]`, `s?f` and `?t` each parse to an optional of the scalar's kind (bare, as a slice's element, as a signal's content), and each other is an error (`browser` `wire.optional.test.mjs`: `?t is the optional string, a capture and a value`, `an optional of anything but a scalar is refused`; `wire.optionals.test.mjs`: `an optional is its scalar's type behind ?, a capture or a value`)

#### Scenario: The value
- **WHEN** an optional string decodes `null`, `""`, `"café"`, and `undefined`, `0`, `false`, `[]`, `{}`, `["x"]`
- **THEN** the first three are kept and each other fails with `string expected` (`browser` `wire.optional.test.mjs`: `an optional string decodes from null or a string, nothing else`)

#### Scenario: Every scalar and depth
- **WHEN** the browser parses and decodes the descriptors and values of `browser/testdata/optionals.json`
- **THEN** each parses and decodes exactly when the table says valid, and a valid value encodes back to itself (`browser` `wire.optionals.test.mjs`: `the descriptors of the shared table parse exactly when valid`, `the values of the shared table decode exactly when valid, and encode back`)

#### Scenario: A procedure's argument
- **WHEN** the browser encodes the argument `null` and `{ A: null, B: [null, 2n] }`
- **THEN** they are `null` and `{ A: null, B: [null, "2"] }` (`browser` `wire.optionals.test.mjs`: `a procedure argument holds null for nil`)

#### Scenario: The server's entry
- **WHEN** a payload holds a nil `*string` and a `*string` of `café`
- **THEN** it is `[null,"café"]` (`internal/render` `TestPayloadOptionalString`)

#### Scenario: A handler's capture
- **WHEN** a handler `shown.Set(*lang)` captures `lang` with the type `?t` and its payload holds a string, `null`, or something that is neither
- **THEN** the string is the handler's `*lang`; `null` is a nil, the handler panics as Go does and sets nothing; anything else skips the binding (`browser` `wire.optionalHandler.test.mjs`: the three tests)

#### Scenario: Equality
- **WHEN** `sameValue` compares `{A: null}` with `{A: null}`, `[null, true]` with `[null, true]`, `{A: null}` with `{A: false}`, `null` with `false` and `false` with `null`, and `[null]` with `[0n]`
- **THEN** the first two are the same and the others differ (`browser` `wire.optionals.test.mjs`: `a struct with nil fields equals one decoded anew, and nil is no false`)

### Requirement: Event for content that appeared or changed
The runtime SHALL dispatch `templstack:content` on the page's `document` when content appeared or changed on the page, with detail `{ cause, elements }`, `elements` a list of its own, in document order, holding only elements still in the page and none inside another listed element, so that a script's `setUp(root)` over each visits every element once. It SHALL fire right after the specific event of the same moment and SHALL NOT bubble nor be cancelable. `cause` SHALL be `ready` (`elements`: the body, after `templstack:ready`), `navigate` (after `templstack:navigate`: the page region's top-level elements for a swap of the page region, the body for a swap of the body, and no event when nothing was swapped), `shard` (after `templstack:shard`, with that event's elements, and with `name` and `instance` the event of the shard names, the only cause whose detail has more than `cause` and `elements`) or `block`. The rule of the list SHALL hold for every cause: an element given twice, one that a listener of the event before moved into another listed element, and one inside another listed element SHALL NOT be listed again. No event SHALL be dispatched when no element is left to list: every element removed before the event (by a listener of the event before, or by the update's later runs), a shard's answer that rendered no element (text only, or nothing), and a navigation that swapped nothing. The existing events SHALL be dispatched as before, also then.

#### Scenario: Ready
- **WHEN** the runtime has bound the page and dispatched `templstack:ready`
- **THEN** `templstack:content` of cause `ready` follows with the body alone, not bubbling and not cancelable

#### Scenario: Shard
- **WHEN** the answer of a shard replaced its markup and `templstack:shard` was dispatched
- **THEN** `templstack:content` of cause `shard` follows with the same elements, in a list of its own

#### Scenario: The shard and its instance
- **WHEN** the answer of the shard `search` replaced its markup
- **THEN** the detail of `templstack:content` of cause `shard` has `name` and `instance` equal to those of `templstack:shard`, `name` being `search`, and holds exactly `cause`, `elements`, `instance` and `name` (`browser/test/contentEvent.causes.test.mjs`, "shard: templstack:content of cause shard names the shard and its instance, as templstack:shard does")

#### Scenario: Navigation swapping the page region
- **WHEN** a navigation in place replaced the page region
- **THEN** `templstack:content` of cause `navigate` follows `templstack:navigate`, listing the region's top-level elements

#### Scenario: Navigation swapping the body
- **WHEN** a navigation in place replaced the body
- **THEN** `templstack:content` of cause `navigate` follows `templstack:navigate`, listing the body

#### Scenario: A view the browser rendered
- **WHEN** a navigation in place is rendered in the browser by the page's view
- **THEN** `templstack:navigate` and one `templstack:content` of cause `navigate` fire, and none of cause `block`

#### Scenario: A listener nested an element of a shard
- **WHEN** a listener of `templstack:shard` moves one of the three elements the shard's event lists into another of them
- **THEN** `templstack:shard` lists all three as they were and `templstack:content` of cause `shard` lists the two that are not inside another, in document order (`browser/test/contentEvent.listed.test.mjs`, "shard: an element a templstack:shard listener moved into another listed element is not listed")

#### Scenario: A listener nested an element of a navigation
- **WHEN** a listener of `templstack:navigate` moves an element of the page region into another top-level element of the region
- **THEN** `templstack:content` of cause `navigate` lists the region's top-level elements without the moved one (`contentEvent.listed.test.mjs`, "navigate: top-level elements of the region a templstack:navigate listener nested: the inner one is not listed")

#### Scenario: Ready lists the body alone
- **WHEN** the runtime boots a page whose body holds elements
- **THEN** `templstack:content` of cause `ready` lists the body alone (`contentEvent.listed.test.mjs`, "ready: the body is listed, though elements inside it are")

#### Scenario: An element given twice
- **WHEN** the runtime announces content of cause `shard` for a list that holds an element twice and one inside another listed element, and of cause `ready` for the body with elements inside it
- **THEN** the first lists the outer element and the later one once each, in document order, and the second lists the body alone (`contentEvent.listed.test.mjs`, "a call lists an element given twice once, and one inside another given with it not at all")

#### Scenario: Every listed element removed
- **WHEN** a listener of `templstack:shard` removes every element the event lists
- **THEN** `templstack:shard` was dispatched as ever and no `templstack:content` follows (`browser/test/contentEvent.none.test.mjs`, "shard: every element a templstack:shard listener removed: no content event, the shard event as ever")

#### Scenario: One of two listed elements removed
- **WHEN** a listener of `templstack:shard` removes one of the two elements the event lists
- **THEN** `templstack:content` of cause `shard` lists the other (`contentEvent.none.test.mjs`, "shard: one of two elements removed by that listener: the content event lists the other")

#### Scenario: A shard's answer without an element
- **WHEN** a shard's answer is text alone, or empty
- **THEN** `templstack:shard` lists no element, no `templstack:content` follows, and the text is shown (`contentEvent.none.test.mjs`, "shard: an answer of text alone, no element: ..." and "shard: an empty answer: no content event")

#### Scenario: An element beside text
- **WHEN** a shard's answer is text and one element
- **THEN** one `templstack:content` of cause `shard` lists the element (`contentEvent.none.test.mjs`, "shard: an answer of an element beside text: one content event, of the element")

#### Scenario: Every cause with all elements out of the page
- **WHEN** the runtime announces content of cause `ready`, `navigate`, `shard` or `block` for elements none of which is in the page, or for an empty list
- **THEN** nothing is dispatched; with one element in the page and one out, the event lists the one in (`contentEvent.none.test.mjs`, "a call whose elements are all out of the page dispatches nothing, for each cause")

#### Scenario: Block elements removed before the update ends
- **WHEN** a block update's rows are all removed before it ends, and a later update adds a row
- **THEN** the first dispatches nothing and the later one dispatches `templstack:content` of cause `block` with the row (`contentEvent.none.test.mjs`, "block: every element listed was removed before the update ends: no content event")

### Requirement: Event for blocks rendered again
After blocks rendered again in the browser, the runtime SHALL dispatch `templstack:content` of cause `block`, once per update of the page's state and after every binding of the update ran. It SHALL list the rows of a block's loop that were added or changed or, when the markup outside rows or the whole region was rendered, the region's top-level elements alone, which hold every row; each element once, in document order, only while it is still in the page, and none inside another listed element, across the blocks of the update too. An untouched row, a removed row and an element a later run of the update removed SHALL NOT be listed. A render that changed nothing in the page SHALL dispatch nothing. A block's first run SHALL NOT report. A listener SHALL NOT start a render: what it changes on the page is not watched.

#### Scenario: Rows added and changed
- **WHEN** an update changes one row, adds another and removes a third
- **THEN** one event lists the changed and the added row; the untouched row is the same element and is not listed

#### Scenario: Two blocks in one update
- **WHEN** one update renders a row block and another block
- **THEN** one event lists both, in document order

#### Scenario: One event per update
- **WHEN** two writes happen in one task, and later three updates in three tasks
- **THEN** the first makes one event and the three make three

#### Scenario: Nothing changed
- **WHEN** a render of equal rows leaves the page as it was
- **THEN** no event is dispatched and nothing was parsed

#### Scenario: Markup outside rows
- **WHEN** the markup of a block outside its rows renders again
- **THEN** the event lists the region's top-level elements, the morphed ones, kept, and not the rows inside them (`browser/test/contentEvent.nested.test.mjs`)

#### Scenario: A block rendered whole
- **WHEN** a block whose branches differ is rendered whole, in either branch
- **THEN** the event lists the region's top-level elements

#### Scenario: Removed by a later run
- **WHEN** a run of the update adds a row and a later run of the same update removes it
- **THEN** one event is dispatched, without that row

#### Scenario: First run
- **WHEN** the page is bound
- **THEN** no event of cause `block` is dispatched

#### Scenario: A resource's answers
- **WHEN** four answers of a resource arrive, three changing rows and the last equal to the one before
- **THEN** three events of cause `block` are dispatched, one for each changing answer

#### Scenario: A listener that marks elements
- **WHEN** a listener sets attributes on the listed elements
- **THEN** the marks of an untouched row stay, the next update renders, and a morphed row has the render's attributes, except those `Keep` names

#### Scenario: A listener that throws
- **WHEN** a listener of `templstack:content` throws
- **THEN** the error is reported and the next updates still render and announce

#### Scenario: Rows alone changed
- **WHEN** the rows of a block changed and its markup outside the rows did not
- **THEN** the event lists the changed rows (`contentEvent.nested.test.mjs`)

#### Scenario: Another block's element inside a listed one
- **WHEN** one update lists an element of one block and another block's element that contains it, in either order
- **THEN** the event lists the containing element and the elements outside it, in document order, and not the inner one (`contentEvent.nested.test.mjs`)

### Requirement: The imports of the event
`browser/appEvents.js` SHALL import `reactive.js`, and `browser/block.js` and `browser/navigatePage.js` SHALL import `appEvents.js`, as `browser/testdata/imports.json` lists, which both readings of the modules' imports match.

#### Scenario: Imports table
- **WHEN** the imports of the embedded modules are read
- **THEN** they equal the table that lists these imports

### Requirement: A zero handle reads at rest
A procedure, stream, shard, resource or form left at its Go zero value, an
options field a caller leaves out or a variable never assigned, SHALL read
its state alike on the server and in the browser: `Pending()` false,
`Failed()` and a form's `Error(field)` empty, a form's `Progress()`,
`Sent()` and `Total()` zero. The server SHALL write such a handle `null` in a
payload, with no form entry in the signal table; the runtime SHALL decode
it as the zero handle, with no console error.

#### Scenario: An optional shard left unset
- **WHEN** a shared component writes `disabled?={ o.Rows.Pending() || o.Form.Pending() }` and its caller leaves `Rows` unset
- **THEN** the server writes `null` for `Rows`, the binding binds with no console error, reads false and follows the form's state (`browser` `wire.zeroHandles.test.mjs`, `internal/coherence/blocks` `TestZeroHandleBlocksCoherence`)

#### Scenario: Each state read of each kind
- **WHEN** an expression reads `Pending()` or `Failed()` of a zero shard, procedure or resource, or `Pending()`, `Failed()`, `Error(field)`, `Progress()`, `Sent()` or `Total()` of a zero form
- **THEN** the browser shows what the server renders (`browser` `wire.zeroHandles.test.mjs`, `ui` `TestZeroHandleStateReads`)

### Requirement: Acting on a zero handle fails alike
A zero handle's `Call`, `Each`, `Refresh` and a resource's `Get` SHALL throw
in the browser with a message that names the method and the zero handle, as
they panic on the server. A zero form's `Reset` and `Cancel` SHALL do
nothing, as on the server. Placing a zero shard in a template, with
`Component`, `Component1`, `Defer` or `Lazy`, SHALL fail the render with an
error that names the zero shard, never a nil dereference.

#### Scenario: Acting on a zero handle
- **WHEN** a handler calls `Call` of a zero procedure, `Refresh` of a zero shard or `Get` of a zero resource
- **THEN** it throws `templstack: Call of a zero ui.Proc: an options field or a variable left unset; …` (and the like), and no request is sent (`browser` `wire.zeroHandles.test.mjs`, `runtime.policy.test.mjs`)

#### Scenario: Placing a zero shard
- **WHEN** a template places a zero `ui.Shard0` with `Component()`, a zero `ui.Shard1` with `Component(1)`, or a zero shard with `Defer` or `Lazy`
- **THEN** each render fails with an error containing "a zero ui.Shard was placed" (`ui` `TestZeroShardPlaced`)

### Requirement: A navigation in place writes the focused field
A navigation in place SHALL make the waiting write (`lazy`, `debounce:N`) of
the focused field when it begins, before the page's part leaves, so the
effects of the leaving page see what was typed, also when no `blur`
happens (a `ui.Go` from a timer). It SHALL make a write that waits for a press
(capability `client-reactivity`, "Debounced and lazy fields") likewise. A back or forward SHALL make it first too,
for the effects of the state left, then drop the URL-state write those effects
cause, and show the entry reached as it was (capability `url-state`,
requirement "Pending writes and navigation"). Only the focused field, or one a press has
just left, can hold a waiting write: leaving a field is a `change`, which makes
it.

#### Scenario: Navigation inside a debounce
- **WHEN** a debounced field has the focus and typed text, and a link to another page of the same layout is followed before the wait ends
- **THEN** the region's effect that saves the field is called once with the typed text before the swap, and not again (`browser` `model.handoverNavigate.test.mjs`)

#### Scenario: Back inside a debounce
- **WHEN** a debounced field has the focus and typed text, and the visitor goes back within URL state before the wait ends
- **THEN** the effect that saves the field is called once with the typed text, then with the entry's value, and nothing is saved late (`browser/test/navigate.waitingWrite.test.mjs`: `history, debounce:300: back with typed text waiting shows the entry reached as it was; the typed text reaches the effects first`, and `api, debounce:300: ...`)

#### Scenario: Navigation while a write waits for a press
- **WHEN** a field bound with `Lazy` or `Debounce` lost the focus to a press, its write waits, and the page is navigated in place
- **THEN** the effects of the page left see the typed text once, before the swap, and not again (`browser` `navigate.waitingWritePress.test.mjs`: `history, lazy: a navigation in place makes the write that waits for a press, once`, `history, debounce:300: ...`, `api, lazy: ...`, `api, debounce:300: ...`)

### Requirement: Copying an element's text in the browser
`ui.CopyTextOf(ref)` SHALL write to the clipboard, as `ui.CopyText` writes a
string, what the ref's element shows when the call runs: the `value` of an
input or a textarea as it is, else the element's text without the white
space around it (nothing inside it is collapsed). It SHALL give true once the
write succeeded; false for an element not in the page (also a ref whose page
was released), when the write is refused and without `navigator.clipboard`.
The handler SHALL go on after it either way. On the server it SHALL panic,
as `ui.CopyText` does.

#### Scenario: Text of an element
- **WHEN** a handler copies a `<code>` whose text is `\n    https://example.test/i/42  \n  `, and a paragraph with inner markup and padding
- **THEN** the clipboard holds `https://example.test/i/42` and the paragraph's text trimmed only at its ends (`browser` `device.copyTextOf.test.mjs`)

#### Scenario: Input and textarea
- **WHEN** a handler copies an input whose value is `  s3cret ` and a textarea
- **THEN** the clipboard holds the values as they are, white space included (`browser` `device.copyTextOf.test.mjs`)

#### Scenario: A captured ref
- **WHEN** a handler copies a ref the render bound to an element
- **THEN** the clipboard holds that element's trimmed text (`browser` `device.copyTextOf.test.mjs`)

#### Scenario: Element not in the page
- **WHEN** the ref's element is not in the page, or its page was released
- **THEN** the call gives false and nothing is written (`browser` `device.copyTextOf.test.mjs`)

#### Scenario: Refused write and no clipboard
- **WHEN** the browser rejects the write, or the page has no `navigator.clipboard`
- **THEN** the call gives false and nothing is thrown (`browser` `device.copyTextOf.test.mjs`)

#### Scenario: On the server
- **WHEN** `ui.CopyTextOf` runs on the server
- **THEN** it panics, naming `ui.CopyTextOf` and that it runs in the browser only (`ui` `TestCopyTextOfPanicsOnTheServer`)

### Requirement: A procedure call has a time limit
The request of a procedure call SHALL have a time limit in the browser: 30
seconds by default, counted from the moment the request is sent until its
answer's body is read whole, so a slow body counts too. A call waiting in a
`ui.Queue` behind another SHALL have no timer until its turn sends it, and
each call SHALL have a timer of its own. The procedure's payload entry MAY give
another limit as its last member, a whole number of milliseconds from 1 to
2^31-1, or `0` for no limit, which SHALL set no timer at all. An answer that
arrives within the limit SHALL win and clear its timer.

#### Scenario: Answer just before the limit
- **WHEN** a call of `app.save` is answered 100 ms before its limit
- **THEN** the handler goes on, no timer is left, and passing the limit later changes nothing, tells nothing and fires no event (`browser` `procedure.limit.test.mjs`: `an answer just before the limit wins and leaves no timer`)

#### Scenario: Waiting in a queue
- **WHEN** two calls of a `ui.Queue` procedure are made and neither is answered
- **THEN** only the first has a timer; the second is sent when the first times out, with a full limit of its own, and times out 30 seconds after its send (`browser` `procedure.limit.test.mjs`: `queue: the call behind one that timed out is sent then, with a full limit of its own`)

#### Scenario: A limit of the entry's own
- **WHEN** the entry of `app.save` ends with `100`, and the entry of another page's procedure with `0`
- **THEN** the first call times out at 100 ms, not before, and the second never times out and sets no timer, whatever time passes, ten minutes and 2^31-1 ms later included (`browser` `procedure.limit.test.mjs`: `an entry's own limit: 100 ms fails at 100 ms, none never fails and sets no timer`)

#### Scenario: A body that never ends
- **WHEN** the answer's headers arrive and its body never ends
- **THEN** the call times out at the limit and its request's signal is aborted (`browser` `procedure.limit.test.mjs`: `an answer whose body never ends times out`)

#### Scenario: The helper alone
- **WHEN** `withTimeLimit` bounds a request that answers, one whose owner signal aborts, one that hangs and one with no limit
- **THEN** the timer is cleared at the answer and at the owner's abort, only the limit's own abort becomes the timeout's error, and no limit sets no timer (`browser` `procedure.limit.test.mjs`: `withTimeLimit bounds one request and leaves no timer`)

### Requirement: A call past its time limit fails with timeout
When the time limit of a call passes before its answer was read whole, the
runtime SHALL abort the request, which cancels the server function's
`cx.Context()`, and SHALL fail the call with the reason `timeout`, as a
`network` failure does in every other respect: `Failed()` SHALL read
`timeout`, `templstack:error` SHALL be dispatched with kind `procedure`, the
procedure's name, status 0 and reason `timeout`, the handler SHALL stop at the
`.Call()` as for any failed call (reported in the console once), an optimistic
value over the call SHALL end, a `ui.Drop` procedure SHALL accept calls again,
a `ui.Queue` procedure SHALL send its next call, and `Pending()` SHALL be
`false` once no other call is under way. The call SHALL NOT be sent again: its
outcome is unknown, as for `network`, and the server may have run it.

#### Scenario: A call without an answer
- **WHEN** a call of `app.save` has no answer for 30 seconds
- **THEN** nothing happens at 29.999 seconds; at 30 seconds the request is aborted, `Failed()` reads `timeout`, `Pending()` is false, one `templstack:error` with `{ kind: "procedure", name: "app.save", status: 0, reason: "timeout" }` is dispatched, the statements after the call did not run, the console holds one `templstack: handler c.0 failed` line and no timer is left (`browser` `procedure.limit.test.mjs`: `a call without an answer fails with timeout once its limit passes, and its handler stops at the call`)

#### Scenario: Drop after a timeout
- **WHEN** a call of a `ui.Drop` procedure is made, a second click is dropped, the first call times out and the button is clicked again
- **THEN** one request was sent before the timeout, the event was dispatched once, and the new click's request is sent (`browser` `procedure.limit.test.mjs`: `drop: a call made after one timed out is sent`)

#### Scenario: Queue after a timeout
- **WHEN** the first of two calls of a `ui.Queue` procedure times out
- **THEN** the second is sent at once and `Pending()` stays true until it ends too (`browser` `procedure.limit.test.mjs`: `queue: the call behind one that timed out is sent then, with a full limit of its own`)

#### Scenario: An optimistic value
- **WHEN** a handler guesses `"guess"` with `Optimistic` and calls a procedure that never answers
- **THEN** the shown value is `guess` until the limit and the value from before the guess after it, and one event is dispatched (`browser` `procedure.limit.test.mjs`: `an optimistic value over a call that timed out goes back to the value before the guess`)

### Requirement: An abort by the runtime stays silent past the limit
A call stopped by its page's release or by `ui.Latest` replacing it SHALL end
silently as before, also when its limit's moment passes afterwards or at the
same moment: an abort of the call's own signal SHALL NEVER
become a `timeout`, and no timer SHALL outlive its request.

#### Scenario: Released before or with the limit
- **WHEN** the page of a call is released before its limit, or in the same moment as the limit passes
- **THEN** the request is aborted, the timer is cleared at the abort, and no event, console line or `Failed()` text results (`browser` `procedure.limit.test.mjs`: `a call whose page is released before its limit, or in the same moment, tells nothing`)

#### Scenario: A replaced call's limit
- **WHEN** a call of a `ui.Latest` procedure is replaced by a second call half a limit later, and the first call's limit passes
- **THEN** the first request was aborted and its timer cleared at the replacement, nothing is reported when its moment passes, the second call's answer is used, and no timer is left (`browser` `procedure.limit.test.mjs`: `latest: a replaced call's limit never reports`)

### Requirement: A leave handler's call has the time limit
A procedure call made by a leave handler SHALL have the time limit as any
call. Once its page is released, the request SHALL be aborted when the limit
passes and the call SHALL end silently as the requirement "Calls of leave
handlers survive the release" says: no event, no console line and no
`Failed()` text.

#### Scenario: Aborted after the swap
- **WHEN** a leave handler's call has no answer, its page was left after the leave wait, and the limit passes
- **THEN** the request is not aborted until the limit, is aborted then, and nothing is reported and `Failed()` stays empty (`browser` `procedure.limit.test.mjs`: `a leave handler's call outlives its page until its limit, then its request is aborted silently`)

### Requirement: Every request the runtime sends ends
A request the runtime sends on the page's behalf (a procedure call, a shard
request, a resource read, a form's submission in place and the hooks of its
direct uploads, a page refresh, and the load of a code module that a shard's
answer or the page's start-up waits for) SHALL end: with its answer; silently
when its page is released, a newer request of the same target supersedes it,
or the application cancels it; or after its time limit with the reason
`timeout`, through the path a `network` failure takes (`Failed()`,
`templstack:error`, the pending state ended), but for a hook of direct uploads,
which past its limit fails its file as a part that failed for good does, with
the field's error, `Failed()` empty and no event (capability `direct-uploads`,
"Hook requests have a time limit"). A `timeout` SHALL report status
0 whatever arrived before it, a body that never ended included: the answer
did not arrive whole. It SHALL NEVER be sent again by the runtime: its outcome
is unknown, as `network`'s is for a call or a submission, and the server may
have run it. No timer SHALL outlive its request, and a request that ends
within its limit SHALL leave no timer and no listener. Streams, the live
connection, the service worker's requests, the abort hook of direct uploads
and the development check after a navigation SHALL have no limit. A navigation
in place has its own (capability `client-navigation`). A page refresh past its
limit SHALL NOT send an event: it loads the page as a document, as a failed
fetch of it does ("A page refresh has a time limit").

#### Scenario: A body that never ends
- **WHEN** the headers of a shard's, a resource's or a form's answer arrive and its body never ends
- **THEN** the request is aborted at its limit and fails `timeout`, and the event's status is 0 although the headers came (`browser` `shard.limit.test.mjs`: `an answer whose body never ends times out`; `resource.limit.test.mjs`: `an answer whose body never ends times out`; `form.limit.test.mjs`: `an answer whose body never ends times out`)

#### Scenario: A network failure while the body is read
- **WHEN** the body of a form's 422 answer fails with a network error before the limit
- **THEN** the failure is `malformed response` with the headers' status 422, not a `timeout` (`browser` `form.limit.test.mjs`: `a network failure while the body is read reports the headers' status`)

#### Scenario: Never sent again
- **WHEN** a shard request, a resource read and a form submission have no answer until their limits pass, and 10 limits more pass
- **THEN** each request was sent once and each event was dispatched once (`browser` `shard.limit.test.mjs`: `a deferred shard without an answer fails with timeout at 30 s, once, and is not sent again`; `resource.limit.test.mjs`: `a request without an answer fails with timeout at 30 s, once, and is not sent again`; `form.limit.test.mjs`: `a submission without an answer fails with timeout at 30 s; a second submit is sent`)

#### Scenario: No listener left
- **WHEN** 50 shard requests, 50 resource reads, 50 submissions, 50 submissions with direct uploads and 50 page refreshes are answered
- **THEN** the abort listeners on their signals are the number they were before (`browser` `shard.limit.test.mjs`: `no abort listener is left after 50 requests`; `resource.limit.test.mjs`: `no abort listener is left after 50 requests`; `form.limit.test.mjs`: `no abort listener is left on the page after 50 submissions`; `formDirect.limit.test.mjs`: `no abort listener is left after 50 submissions with direct uploads`; `navigateRefresh.limit.test.mjs`: `no abort listener is left after 50 refreshes`)

### Requirement: A shard request has a time limit
A shard's request (a signal change, `Refresh`, a deferred or lazy first load,
a poll) SHALL have a time limit in the browser: 30 seconds by default, or the
marker's `limit=MS`, `limit=0` meaning none and setting no timer. It SHALL be
counted in total from the request's first send until its body is read whole
and the code modules its answer names are loaded, so the resends of a network
failure ("Shard requests asked again after a network failure") count inside
it and are not given a limit of their own, and the author's hold
(`templstack:beforeshard`) and the swap take no part of it. A request refused
as too large SHALL arm no timer. An answer within the limit SHALL win and
clear the timer. Past the limit the runtime SHALL abort the request and fail
the shard with the reason `timeout` as for `network`: `Failed()` SHALL read
`timeout`, `templstack:error` SHALL be dispatched with kind `shard`, the
shard's name, status 0 and reason `timeout`, `Pending()` SHALL end, a deferred
shard's fallback SHALL stay, and the request SHALL NOT be sent again; the next
change, refresh or poll asks again. A polled shard SHALL keep polling, the
next poll after the backoff of a failure ("Polling pauses and backs off"). A
newer request of the same shard, and the release of the shard's page, SHALL
end the request silently, with its timer cleared.

#### Scenario: A deferred shard without an answer
- **WHEN** a deferred shard's request has no answer for 30 seconds
- **THEN** nothing happens at 29.999 seconds, with one timer live; at 30 seconds the request is aborted, `Failed()` reads `timeout`, one `templstack:error` with `{ kind: "shard", name: "stats", status: 0, reason: "timeout" }` is dispatched, no timer is left, and no request is sent again however long it waits (`browser` `shard.limit.test.mjs`: `a deferred shard without an answer fails with timeout at 30 s, once, and is not sent again`)

#### Scenario: An answer just before the limit
- **WHEN** the answer arrives 100 ms before the limit
- **THEN** the content is applied, no timer is left and nothing is told when the limit would have passed (`browser` `shard.limit.test.mjs`: `an answer just before the limit wins and leaves no timer`)

#### Scenario: Released before the limit
- **WHEN** the page of a waiting shard is released, and the limit's moment passes later
- **THEN** the request is aborted and its timer cleared at the release, and no event or console line results (`browser` `shard.limit.test.mjs`: `a release during the wait is silent, also after the limit's moment`)

#### Scenario: A newer request
- **WHEN** a request is replaced by a newer one of the same shard 10 seconds into its wait
- **THEN** the older is aborted and its timer cleared at once, nothing is told at its limit, and the newer has a full limit of its own and fails `timeout` 30 seconds after its send (`browser` `shard.limit.test.mjs`: `a request replaced by a newer one is silent; the newer has its own limit`)

#### Scenario: A limit of the marker's own
- **WHEN** a marker carries `limit=300` and another `limit=0`
- **THEN** the first fails at 300 ms, not before, and the second sets no timer, never fails and is never aborted, whatever time passes, and `limit=0` is never a 0 ms timer (`browser` `shard.limit.test.mjs`: `a declared limit of 300 ms fails then; limit=0 sets no timer`)

#### Scenario: A polled shard
- **WHEN** a shard with `every=5000` and `limit=1000` has a poll without an answer
- **THEN** the poll fails `timeout` after 1000 ms, the next poll goes out twice the interval later and fails the same, and the poll after that goes out four intervals later (`browser` `shard.limit.test.mjs`: `a polled shard whose poll hangs times out and polls again after the backoff`)

#### Scenario: Resends inside one limit
- **WHEN** a request with `limit=1000` fails without an answer at once, is sent again after 100 ms, fails again, and is sent a third time after 200 ms more
- **THEN** it fails `timeout` 1000 ms after its first send, with three requests sent in all (`browser` `shard.limit.test.mjs`: `resends of a request without an answer count inside its one limit`)

#### Scenario: Too large to send
- **WHEN** a signal of the shard's scope grows past the server's limits
- **THEN** no request is sent, `Failed()` reads `too large` and no timer was armed and no listener added (`browser` `shard.limit.test.mjs`: `a request over the server's limits, not sent, leaves no timer and no listener`)

### Requirement: A shard's ride has its carrier's time limit
A shard request sent inside a procedure call or a submission (a ride: the call
or the submission declares the shard, "Stale shards named by a procedure")
SHALL have no timer of its own: its carrier's limit applies, and none under
`ui.NoLimit`. The code modules that its answer names SHALL still be bounded
("A code module wait has a time limit").

#### Scenario: A ride under a call without a limit
- **WHEN** a call of a procedure declared with `ui.TimeLimit(ui.NoLimit)` that refreshes a shard is made, and its answer's shard names a code module that never loads
- **THEN** one request is sent and no timer is set, however long it waits; once the answer arrives the module's wait has its limit, and at 30 seconds one `templstack:error` of kind `shard` and reason `timeout` is dispatched and no timer is left (`browser` `shard.rideLimit.test.mjs`: `a ride under a call without a limit sets no timer; the code module its answer names is still bounded`)

### Requirement: A code module wait has a time limit
A wait of the runtime for the import of a code module that a shard's answer
names, or that the page names at start-up, SHALL end after 30 seconds
(`codeLimit`) for that waiter only, failing it with the short `timeout`: the
import SHALL go on, stay cached and serve later waiters, and a later wait SHALL
wait again up to its own limit. A shard answer's lapse SHALL fail the shard
`timeout`, with the answer's status 0 and its fallback or old content staying;
the start-up's lapse SHALL fail as a module that failed to load does. A
rejected import SHALL stay failed for the document, and a settled one SHALL
leave no timer. The code load of a navigation in place, and of the page code
it parses, SHALL set no timer of its own: the navigation's own limit bounds it,
and a navigation that waits for a module a lapsed waiter gave up on SHALL stay
pending and work when the import settles.

#### Scenario: A limited wait
- **WHEN** a shard answer's wait for a module has no import for 30 seconds, and a later answer names it again
- **THEN** the first fails with `timeout` at 30 seconds exactly and not before, the second waits again with a timer of its own, the module is imported once, and when it settles the second wait is served and no timer is left (`browser` `code.limit.test.mjs`: `a limited wait fails at its limit for itself only; a later one waits again, and the import serves it once it settles`)

#### Scenario: A navigation waiting on the same module
- **WHEN** a navigation's load and a shard answer's wait name the same module that never settles, and 30 seconds pass
- **THEN** only the answer's wait fails (`timeout`), the navigation's load set no timer, stays pending, and works once the import settles (`browser` `code.limit.test.mjs`: `a limited lapse leaves a navigation's load of the same module pending and usable`)

#### Scenario: Navigation loads set no timer
- **WHEN** `loadPageCode` and a load marked as a navigation's wait for a module that never loads
- **THEN** no timer is set (`browser` `code.limit.test.mjs`: `a navigation's loads set no timer: loadPageCode and loadCode with false`)

#### Scenario: A view's module loads late
- **WHEN** a view navigation's code module loads after 30 seconds
- **THEN** the view is not failed by a code limit and its route is rendered by the browser (`browser` `navigate.viewLoad.test.mjs`: `a view's code module that loads past 30 s does not fail the view: navigation's own bound only, no code limit`)

#### Scenario: Settled and rejected imports
- **WHEN** an import resolves, and another rejects and is asked for again
- **THEN** neither leaves a timer, and the rejected one stays rejected for the document (`browser` `code.limit.test.mjs`: `an import that settles leaves no timer; a rejected one stays rejected`)

#### Scenario: A shard whose answer names a hung module
- **WHEN** a shard's answer, with `limit=0` and the status 200, names a module that never loads
- **THEN** at 30 seconds one `templstack:error` with reason `timeout` and status 0 is dispatched, and the fallback stays (`browser` `code.limit.test.mjs`: `a shard whose answer names a hung module fails with timeout at 30 s, also without a limit of its own`)

#### Scenario: The limit
- **WHEN** `codeLimit` is read
- **THEN** it is 30000 (`browser` `code.limit.test.mjs`: `the limit of an import is 30 s`)

### Requirement: A resource request has a time limit
The request of a resource's read or refresh (one set or a batch) SHALL have a
time limit in the browser: 30 seconds by default, or the entry's `limit=MS`,
`limit=0` meaning none and setting no timer. It SHALL be counted per request
from its send until its answer is read whole, the resends of a network
failure ("Resource reads asked again after a network failure") counted inside
it. An answer within the limit SHALL win and clear the timer. Past the limit
the runtime SHALL abort the request and fail every set of the request that
is still the latest of its entry with the reason `timeout` as for `network`:
each set's `Failed()` SHALL read `timeout` and keep the values shown, one
`templstack:error` of kind `resource`, status 0 and reason `timeout` SHALL be
dispatched, a handler awaiting the read SHALL reject with the short `timeout`,
and the request SHALL NOT be sent again. A request that a newer one
superseded SHALL report nothing at its limit (it is aborted then), and the
release of the page SHALL end the request silently and clear its timer.

#### Scenario: A request without an answer
- **WHEN** a resource's read has no answer for 30 seconds
- **THEN** nothing happens at 29.999 seconds with one timer live; at 30 seconds the request is aborted, the value shown stays, `Failed()` reads `timeout`, one event `{ kind: "resource", name: "posts", status: 0, reason: "timeout" }` is dispatched, no timer is left and the request is never sent again (`browser` `resource.limit.test.mjs`: `a request without an answer fails with timeout at 30 s, once, and is not sent again`)

#### Scenario: An answer just before the limit
- **WHEN** the answer arrives 100 ms before the limit
- **THEN** the value shows, no timer is left and nothing fails when the limit passes (`browser` `resource.limit.test.mjs`: `an answer just before the limit wins and leaves no timer`)

#### Scenario: Released before the limit
- **WHEN** the page is released during the wait
- **THEN** the request is aborted, the timer cleared, and nothing is reported when the limit passes (`browser` `resource.limit.test.mjs`: `a release during the wait is silent, also after the limit's moment`, `no timer outlives its page, also when the fetch ignores the abort`)

#### Scenario: Superseded
- **WHEN** a request is superseded by a newer one that is answered, and the older one's limit passes
- **THEN** the older is aborted at its limit and nothing is reported or shown (`browser` `resource.limit.test.mjs`: `a request superseded when its limit passes reports nothing`)

#### Scenario: A limit of the entry's own
- **WHEN** an entry carries `limit=300` and another `limit=0`
- **THEN** the first fails at 300 ms, not before, and the second sets no timer and is never aborted, whatever time passes (`browser` `resource.limit.test.mjs`: `a declared limit of 300 ms fails then; limit=0 sets no timer`)

#### Scenario: A handler awaiting the read
- **WHEN** a handler awaits a resource's read that has no answer
- **THEN** at the limit the handler stops with the console line `templstack: handler c.4 failed`, the error's short `timeout`, and the statements after the read did not run (`browser` `resource.limit.test.mjs`: `a handler awaiting the read rejects with timeout, as with a network failure`)

#### Scenario: Resends inside one limit
- **WHEN** a request with `limit=1000` fails without an answer and is sent again after 100 ms
- **THEN** it fails `timeout` 1000 ms after its first send, with two requests sent (`browser` `resource.limit.test.mjs`: `resends of a request without an answer count inside its one limit`)

### Requirement: A form submission in place has a time limit
A form's submission in place SHALL have a time limit in the browser. A
submission without files SHALL have 30 seconds, or the form's declared limit
(the eighth member of its marker, `0` meaning none and setting no timer, and
`null` before an action the default), in
total from its send until its answer is read whole. A submission with files,
whose body reports its progress, SHALL have 60 seconds without upload progress
while the body is sent, each progress event starting them again, and then the
answer's limit, 30 seconds or the declared one, from the moment the body is
fully sent; a body that never reports its end SHALL be bounded by the 60
seconds, also under a shorter declared limit, and a declared `0` SHALL lift
the answer's wait only. An answer within the limit SHALL win and clear the
timer. Past a limit the runtime SHALL abort the request and fail the
submission with the reason `timeout` as for `network`: `Failed()` SHALL read
`timeout`, the errors shown SHALL stay, `templstack:error` SHALL be dispatched
with kind `form`, the form's name, status 0 and reason `timeout`, `Pending()`
SHALL end and the visitor SHALL be able to submit again. The submission SHALL
NOT be sent again by the runtime: its outcome is unknown and the server may
have run it. `f.Cancel()` and the release of the page SHALL end it silently,
with the timer cleared, and a request through `XMLHttpRequest` SHALL be
aborted.

#### Scenario: A submission without an answer
- **WHEN** a form's submission has no answer for 30 seconds
- **THEN** nothing happens at 29.999 seconds with one timer live; at 30 seconds the request is aborted, `Pending()` is false, `Failed()` reads `timeout`, one `templstack:error` with `{ kind: "form", name: "add", status: 0, reason: "timeout" }` is dispatched, no timer is left, nothing is sent again, and a second submit is sent (`browser` `form.limit.test.mjs`: `a submission without an answer fails with timeout at 30 s; a second submit is sent`)

#### Scenario: An answer just before the limit
- **WHEN** a 422 answer arrives 100 ms before the limit
- **THEN** the errors show, no timer is left and nothing fails when the limit passes (`browser` `form.limit.test.mjs`: `an answer just before the limit wins and leaves no timer`)

#### Scenario: Released or cancelled
- **WHEN** the page of a submission is released, and another's submission is cancelled with `f.Cancel()`
- **THEN** both timers are cleared, nothing is reported when the limit passes, and the cancelled form reads `Pending()` false and `Failed()` empty (`browser` `form.limit.test.mjs`: `a release or a cancel during the wait is silent, also after the limit's moment`)

#### Scenario: A marker's limit
- **WHEN** a form's marker ends with `300`, and another's with `0`
- **THEN** the first fails at 300 ms, not before, and the second sets no timer and stays pending whatever time passes (`browser` `form.limit.test.mjs`: `a marker's limit of 300 ms fails then; 0 sets no timer`)

#### Scenario: The limit before an action
- **WHEN** forms whose markers end with `null,"/"`, `0,"/"` and `300,"/"` are submitted in place
- **THEN** the first waits 30 seconds, the second sets no limit timer and the third waits 300 ms, and none sets a timer of 0 ms (`browser` `formAction.test.mjs`: `the time limit before an action: null the default, 0 none, MS`)

#### Scenario: Upload progress
- **WHEN** a submission with files reports progress every 50 seconds for 200 seconds, and then none for 60 seconds
- **THEN** it is still pending after the 200 seconds, nothing fails at 59.999 seconds without progress, and at 60 seconds it fails `timeout` and its request is aborted (`browser` `form.limit.test.mjs`: `files: upload progress keeps a submission going past 60 s; 60 s without progress ends it`)

#### Scenario: The body sent, no answer
- **WHEN** a submission with files has its body reported sent after 50 seconds and gets no answer
- **THEN** nothing fails until 30 seconds later, then it fails `timeout`; with the marker's `0` it never fails (`browser` `form.limit.test.mjs`: `files: once the body is sent the answer has 30 s, the marker's limit`)

#### Scenario: A body that never reports
- **WHEN** a submission with files and the marker's limit `300` reports neither progress nor its end
- **THEN** it is pending at 59.999 seconds and fails `timeout` at 60 seconds (`browser` `form.limit.test.mjs`: `files: a body that never reports progress or its end is bounded by 60 s, also under a shorter answer limit`)

#### Scenario: Through XMLHttpRequest
- **WHEN** a submission with files sent by `XMLHttpRequest` has no progress for 60 seconds, and 600 more seconds pass
- **THEN** it fails `timeout`, the request is aborted once and only one POST was sent (`browser` `form.limit.test.mjs`: `files: a submission through XMLHttpRequest that times out is aborted and never sent again`)

#### Scenario: No limit with files
- **WHEN** a submission with files of a form whose marker ends with `0` has no upload progress for 60 seconds, another has its body reported sent and gets no answer for ten minutes, and a third never reports progress
- **THEN** the first fails `timeout` at 60 seconds after its last progress, the second sets no timer after its body is sent, stays pending and reads its answer whenever it comes, and the third fails `timeout` 60 seconds from its start (`browser` `limit.rest.test.mjs`: `files under ui.NoLimit: 60 s without upload progress still fails the submission`, `files under ui.NoLimit: once the body is sent no answer timer runs`, `files under ui.NoLimit: a body that never reports progress is bounded by the 60 s from its start`)

### Requirement: The runtime posts a form to its action
The runtime SHALL post a form whose marker has an action (a form declared
with `ui.Action`, requirement "The marker and the descriptor carry the
action" of `forms`) in place to that action with `_form` and, for an
instance, `_key` appended as the server writes them, resolved against the
document, from every page: its upload hooks go there too, and not to the
document's URL. A 422's errors SHALL show in the form on screen, and a stay
SHALL navigate nowhere. A marker whose action is not an action of the page's
origin SHALL be refused as a malformed marker: the form is not bound and
nothing is posted. Where the page's table describes the form, the marker's
action, or its lack of one, SHALL equal the descriptor's, else the binding is
skipped as a malformed marker is, with a console error; without a descriptor
(a page without a view) the marker decides.

#### Scenario: From any page
- **WHEN** a form with the marker `["add",0,"",[],[],[],[],null,"/?save"]` is submitted at `http://localhost/items?x=1#top` and at `http://localhost/missing/path`, answered with 422 holding `{"errors":{"Email":"is taken"}}`, submitted again and answered with a stay
- **THEN** both submissions are posted to `http://localhost/?save&_form=add`, the 422 sets the error `is taken` on `Email` and clears `Name`'s, and the stay navigates nowhere and fails nothing (`browser` `form.stay.test.mjs`: `a form with an action posts there from any page, shows its errors and stays`)

#### Scenario: An instance and a forged action
- **WHEN** a form with the marker `["add",0,"k 1",[],[],[],[],null,"/"]` is submitted, and one with the marker `["add",0,"",[],[],[],[],null,"//evil.test/"]`
- **THEN** the first posts to `http://localhost/?_form=add&_key=k+1` and the second is not bound, so nothing is posted (`browser` `form.stay.test.mjs`: `an instance's action carries its key; a forged action binds nothing`)

#### Scenario: The hooks go to the action
- **WHEN** a form with the marker `["post",0,"",["Cover","Files"],[],[],[],null,"/"]` uploads its files
- **THEN** its `begin` and `complete` hooks and its submission are posted to `http://localhost/?_form=post&_upload=begin`, `...&_upload=complete` and `http://localhost/?_form=post` (`browser` `form.direct.test.mjs`: `the hooks and the submission of a form with an action go to the action`)

#### Scenario: A marker that is not its descriptor's
- **WHEN** a page whose table describes `fa.equal` with the action `/`, `fa.other` with `/`, `fa.added` with none and `fa.dropped` with `/` holds forms with the marker actions `/`, `/evil`, `/evil` and none, and a form with the marker action `/x` that the table does not describe, each submitted in place at `http://localhost/items`
- **THEN** the first posts to `http://localhost/?_form=fa.equal`, the next three are skipped with a console error and post nothing, and the last posts to `http://localhost/x?_form=fa.none` (`browser` `formAction.test.mjs`: `a marker's action must be its descriptor's`)

### Requirement: A test's cap shortens the limit timers
When the page announces a cap ("The script element carries a test's time cap"
of `page-rendering`), the runtime SHALL make every limit timer of the requests
whose lapse the page sees as a `timeout` wait `min(limit, cap)`: procedure
calls, shard requests, resource reads, submissions in place (the upload stall,
re-armed by every progress, and the answer's wait once the body is sent),
direct-upload hooks and their parts' stall, and a shard answer's wait for its
code modules. A request that lapses SHALL fail as the uncapped one does: the
reason `timeout`, status 0, `templstack:error` with the kind, the name, status
0 and reason `timeout`, the request aborted; a direct-upload hook that lapses
fails its file as it does uncapped, with the field's error, `Failed()` empty
and no event ("Hook requests have a time limit" of `direct-uploads`). A
declared limit below the cap SHALL stay, `ui.NoLimit` SHALL stay unlimited and
set no timer, a hook waiting `min(its form's HookLimit, cap)`, and without the
option the default of 30 seconds and every declared limit SHALL hold. The
cap acts where a timer is armed and never on the wire: the limits the server
writes are not changed.

#### Scenario: A request without a declared limit fails at the cap
- **WHEN** a cap of 250 ms is on and a procedure call, a shard request, a resource read and a form submission without a declared limit are under way, each on a page of its own
- **THEN** each has one timer of 250 ms and none of 30 s, nothing happens at 249 ms, and at 250 ms its `templstack:error` event is `{ kind, name, status: 0, reason: "timeout" }` (`browser` `limit.cap.test.mjs`: `procedure: under a cap a request without a declared limit fails with timeout at 250 ms, not before`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: A longer declared limit is capped
- **WHEN** a cap of 250 ms is on and each of the four kinds declares a limit of 5000 ms
- **THEN** each fails with `timeout` at 250 ms, with one timer of 250 ms (`browser` `limit.cap.test.mjs`: `procedure: a declared limit of 5000 is capped to the cap`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: A shorter declared limit stays
- **WHEN** a cap of 250 ms is on and each of the four kinds declares a limit of 100 ms
- **THEN** each fails with `timeout` at 100 ms, not before, with one timer of 100 ms (`browser` `limit.cap.test.mjs`: `procedure: a declared limit of 100 under a cap still fails at 100 ms`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: No limit stays unlimited
- **WHEN** a cap of 250 ms is on and each of the four kinds declares `ui.NoLimit` and ten minutes pass
- **THEN** no limit timer was armed and no event was dispatched (`browser` `limit.cap.test.mjs`: `procedure: a declared no limit stays unlimited under a cap`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: Without the option the default holds
- **WHEN** no cap is announced and a request of each kind without a declared limit is under way
- **THEN** it has one timer of 30 s and fails with `timeout` at 30 s (`browser` `limit.cap.test.mjs`: `procedure: without the option the default 30 s holds`, and the same titles for `shard`, `resource` and `form`)

#### Scenario: The largest cap
- **WHEN** the cap is 2^31-1 ms and a request has no declared limit
- **THEN** its timer is the default 30 s: a cap above every limit caps nothing (`browser` `limit.cap.test.mjs`: `the largest cap, 2^31-1, caps nothing a limit reaches`)

#### Scenario: A submission with files stalls at the cap
- **WHEN** a cap of 250 ms is on and a form that uploads files is submitted, with progress reported 150 ms in, and again with no progress at all
- **THEN** the stall timer is 250 ms, not 60 s, each progress arms 250 ms again, the submission fails with `timeout` 250 ms after the last progress (event kind `form`, the form's name) and its request is aborted (`browser` `limit.cap.test.mjs`: `files: a submission with no upload progress fails at the cap, and each progress restarts a capped timer`)

#### Scenario: The answer's wait after the body is sent is capped
- **WHEN** the same submission reports its body sent
- **THEN** the wait for the answer is one timer of 250 ms, not 30 s, and the submission fails with `timeout` at 250 ms (`browser` `limit.cap.test.mjs`: `files: the answer's wait once the body is sent is capped too`)

#### Scenario: A direct-upload hook that never answers
- **WHEN** a cap of 250 ms is on and the begin hook of a direct upload never answers
- **THEN** the hook has one timer of 250 ms and none of 30 s, the submission is pending at 249 ms, and at 250 ms the file fails: `Pending()` is false, the field `Cover` shows `could not be uploaded`, `Failed()` is empty and no `templstack:error` is dispatched (`browser` `limit.cap.test.mjs`: `a direct-upload hook that never answers fails its file at the cap`)

#### Scenario: A hook's declared limit under a cap
- **WHEN** a cap of 250 ms is on and the begin hook of a form whose marker ends with the hook limit `120000`, and in another run `100`, never answers
- **THEN** the hook has one timer of 250 ms for the first and of 100 ms for the second, the file fails at that moment and not before, with the field's error `could not be uploaded` and no event (`browser` `formDirect.limit.test.mjs`: `under a test's cap of 250 ms a hook limit of 120000 ms fails its file at 250 ms`, `under a test's cap of 250 ms a hook limit of 100 ms fails its file at 100 ms`)

#### Scenario: A shard answer's wait for a code module
- **WHEN** a cap of 250 ms is on and a shard's answer names a code module whose import takes 1000 ms
- **THEN** the wait has one timer of 250 ms and none of the default code limit, the event's reason is `timeout` with status 0 at 250 ms, and the shard keeps its old content (`browser` `limit.cap.test.mjs`: `a shard answer's wait for a module that takes 1000 ms fails with timeout at the cap, its message naming it`)

#### Scenario: A shard answer's wait without the cap
- **WHEN** no cap is announced and the same answer's module never loads
- **THEN** the wait has one timer of the code limit (30 s) and the event's reason is `timeout` with status 0 at it (`browser` `limit.cap.test.mjs`: `a shard answer's wait without the cap is the 30 s`)

#### Scenario: A call without a limit in a real browser
- **WHEN** a page is rendered while `uitest.CapTimeLimits(t, 300*time.Millisecond)` is on, and a click calls a procedure declared without a limit whose handler waits for its context
- **THEN** after about 300 ms, well before 3 s, `Failed()` reads `timeout`, the one event is `{ kind: "procedure", name: "e2eCap.hang", status: 0, reason: "timeout" }` and the server saw its context cancelled (`browser/e2e` `TestCappedTimeLimitInTheBrowser`)

#### Scenario: A direct upload's part that makes no progress
- **WHEN** a cap of 250 ms is on and a part of a direct upload makes no upload progress, and in another run reports progress every 200 ms for 2 s
- **THEN** the part has one stall timer of 250 ms and none of 60 s, its request is aborted at 250 ms and not before, and it is tried again after the waits of 1000, 2000 and 4000 ms as an uncapped one is; after the fourth try's stall at 8000 ms the field fails with the upload's problem text, every try is aborted and the uploads begun are aborted at the server; with progress every 200 ms it is not aborted and each progress arms 250 ms again (`browser` `limit.cap.rest.test.mjs`: `a part without progress is aborted at the cap, not at 60 s, and tried again as uncapped`, `a part with progress every 200 ms is not aborted; the cap counts from its last progress`, `without a cap a part keeps its 60 s`)

#### Scenario: Nothing is sent again after a capped timeout
- **WHEN** a cap of 250 ms is on and a procedure call, a shard request, a resource read and a submission in place without a declared limit time out, each on a page of its own, and 60 seconds pass
- **THEN** each page sent its one request, the one `templstack:error` event is the `timeout` of its kind, and no request of it is sent again at the timeout nor in the next 60 s (`browser` `limit.cap.rest.test.mjs`: `procedure: after its capped timeout no request is sent again for the next 60 s`, and the same titles for `shard`, `resource` and `form`)

### Requirement: The runtime reads the cap once, and a malformed one caps nothing
At start-up the runtime SHALL read `data-templstack-timecap` once per
document, from its own script elements only, and the cap SHALL hold for the
life of the document. A value that is not whole milliseconds from 1 to 2^31-1
SHALL cap nothing and the runtime SHALL write one console error naming it, so
SHALL announcements that disagree, which the runtime reads as none (no console
error). No announcement SHALL cap nothing.

#### Scenario: A malformed cap
- **WHEN** the cap handed to `capLimits` is `0`, `-1`, `1.5`, `"200"` or 2^31, and a shard request without a declared limit is under way
- **THEN** one console error is written, the request has one timer of 30 s and fails with `timeout` at 30 s (`browser` `limit.cap.test.mjs`: `a malformed cap, 0, caps nothing and logs once`, and the same title for `-1`, `1.5`, `"200"` and `2147483648`)

#### Scenario: Start-up reads the page's option
- **WHEN** a page whose runtime script element carries `data-templstack-timecap="250"` starts and a code module of its start-up takes 1000 ms
- **THEN** no capped timer is armed, the start-up waits its own limit of 30 s, the page does not reload, and it binds when the module loads (`browser` `limit.cap.test.mjs`: `start-up reads the page's data-templstack-timecap once, and its module that takes 1000 ms still binds normally`)

#### Scenario: A missing or malformed attribute at start-up
- **WHEN** a page starts with no `data-templstack-timecap`, with `"abc"`, with `"0"` and with `"1.5"`
- **THEN** none caps anything and the console error count is 0 for the first and 1 for each of the others (`browser` `limit.cap.test.mjs`: `start-up with the attributes {} caps nothing and a malformed option logs once`, and the same title for `{"data-templstack-timecap":"abc"}`, `"0"` and `"1.5"`)

#### Scenario: Announcements that disagree
- **WHEN** a page's script elements with the runtime's own `src` carry `data-templstack-timecap` values that differ: `250` and `9` (in either order), none and `1`, or `250` in the head and `1` in an element injected into the body
- **THEN** the runtime reads none, nothing is capped (a shard request without a declared limit fails with `timeout` at 30 s, not at 250 ms) and no console error is written at start-up (`browser` `limit.cap.rest.test.mjs`: `announcements that disagree cap nothing and log nothing: ...`, one test for each case); the same elements with equal values read that value (`announcements that agree cap`)

#### Scenario: Elements that are not the runtime's own are not read
- **WHEN** an element that carries `data-templstack-timecap` is a `div` or a `link` with the runtime's `src`, a script without a `src`, a script of another file, or a script of the runtime's path on another origin or under another prefix (`bind.js` `ownScripts`: `script[src]` whose `src`, resolved against the document's address or its base and without its query, is the runtime's URL)
- **THEN** it does not disagree with the runtime's own element (`250` still caps) and it sets no cap beside one without the attribute; a script element of the runtime's `src` is read whatever its `type` and with a query on its `src` (`browser` `limit.cap.rest.test.mjs`: `not read, so it does not disagree with the runtime's 250: ...` and `not read, so it sets no cap either: ...`, one test for each element; `the runtime's src with a query counts as own: an element of it that disagrees caps nothing`, `the script's type is not looked at: a script of another type with the runtime's src counts as own`)

#### Scenario: The attribute's value
- **WHEN** the runtime's script element carries `data-templstack-timecap` with `""`, `"abc"`, `"1.5"`, `"0"`, `"-5"`, `" 250"`, `"250ms"` or `"2147483648"`, and with `"250"` or `"2147483647"`
- **THEN** the first group caps nothing and writes one console error, `templstack: the time-limit cap ... is not whole milliseconds from 1 to 2147483647; nothing is capped`, at start-up; the second caps, with no console error (`browser` `limit.cap.rest.test.mjs`: `data-templstack-timecap="..." caps nothing and logs one console error`, one test for each, and `data-templstack-timecap="250" caps, with no console error`, `"2147483647"`)

### Requirement: A navigation, the page refresh and start-up are never capped
The cap SHALL NOT shorten the wait of a navigation in place (its own limit,
`prepareLimit`), the page refresh's wait, nor start-up's wait for its code
modules, because their lapse is a document load or a reload and no `timeout`
the page sees. Each SHALL keep its own limit under a cap.

#### Scenario: A navigation slower than the cap
- **WHEN** a cap of 250 ms is on and a navigation's destination names a code module that takes 1000 ms
- **THEN** after 1000 ms the document is not loaded, the module loads and the destination is shown in place, and `prepareLimit` later loads nothing (`browser` `limit.cap.navigate.test.mjs`: `a navigation slower than the cap completes in place; only its own limit loads the document`)

#### Scenario: A navigation past its own limit
- **WHEN** the same cap is on and the module never loads
- **THEN** nothing is loaded at `prepareLimit - 1` ms and the document is loaded once at `prepareLimit` (`browser` `limit.cap.navigate.test.mjs`: `a navigation whose module never loads loads the document at its own limit, not the cap`)

#### Scenario: The page refresh
- **WHEN** a cap of 250 ms is on and a page refresh's answer takes 1000 ms, and another's never comes
- **THEN** the first has no capped timer, only the navigation's own, completes in place and loads no document, and the second loads the document asking (`{ ask: true }`) at `prepareLimit` (`browser` `limit.cap.test.mjs`: `a page refresh whose answer takes 1000 ms completes in place under the cap, and past navigation's own limit loads the document`)

### Requirement: A shard's answer waits for a held pointer

A press SHALL start at the `pointerdown` of a primary pointer (a mouse, a finger or a pen) with the main button, without Ctrl. An answer that changes a shard SHALL wait, 5 seconds at most, for a press held on an element that the shard contains or that comes after the shard's start in document order; a shard that comes entirely after the pressed element SHALL NOT wait, also where layout (flex `order`, a reversed column, centering, positioning) lets it move that element. The content of nested shards is content of the shard around them. The instance SHALL stay pending while the answer waits, whatever asked for it. `templstack:beforeshard` SHALL be dispatched as the answer arrives; the answer SHALL be applied after the release and after the handlers its click runs, and then `templstack:shard` SHALL be dispatched. Answers that wait for the same press and for nothing else SHALL be applied in the order they arrived. A press on an element before the shard's start that the shard does not contain, an element around the shard and content of a shard around it included, SHALL hold nothing, as SHALL one with another button, with Ctrl or of a pointer that is not primary.

The runtime SHALL follow a press through capture-phase listeners on the document's window, or on the document itself where it has no window. Where the document has a window, a listener of the page on the document that stops an event, whenever it was registered, SHALL NOT delay the end of the press or the update held for it. An event that a capture listener on the window stops, registered before the runtime follows its first press, the runtime SHALL NOT hear: where it is a `click` or a `pointerup`, the press SHALL end by another of its ends, its time limits included; where it is the `pointerdown`, no press SHALL begin, and nothing waits for it. An event a script dispatches on the window itself SHALL NOT be taken for the visitor's by those listeners: it starts no press and ends none; the window's loss of focus is heard apart from them, by its `blur`.

A press SHALL end as its pointer goes up (a finger's or a pen's after its click, or 350 ms later without one) or is cancelled, as a context menu opens, as the window loses the focus, as the pressed element itself has an `input` or a `change`, as a key other than a modifier alone (Shift, Control, Alt, AltGraph, Meta) goes down anywhere in the document, a key's repeats not counted, as its pointer moves with no button down, as the next primary press begins, and 10 seconds after it began. Any next primary `pointerdown` ends it, also one with another button or with Ctrl. A click a script dispatches, `isTrusted` false, SHALL NOT end the wait for a finger's or a pen's click, nor SHALL a key or a move. While the pointer is down, the `input` or `change` of another element, a `click` and the `pointerup` of another pointer SHALL NOT end it.

An answer SHALL wait at most 5 seconds from its arrival, what listeners hold included, a press begun while it waits being waited for within the same 5 seconds; then it SHALL be applied under the pointer. The waiting answer is a held one (requirement "A held shard update"): a newer request of the instance SHALL drop it.

An update that runs in a view transition SHALL wait for a press held as its answer arrives before the transition starts. It SHALL NOT wait for a press that begins after the answer arrived, or after its wait ended for one that waited, and before the browser runs the update.

An answer equal to the last one the instance received and a 204 SHALL NOT wait, and no answer SHALL wait for a press whose pressed element has left the page when the answer looks for one. A navigation, a region swap and a refresh of the page SHALL NOT wait for a press on this account; the render after a write of a render key waits by its own requirement (capability `url-state`, "A render waits for what is under way in the part it replaces").

Not covered: a block that renders again during the press for another reason than the delayed write (`Lazy`, `Debounce`) of the field the press left, because a handler ran before the click, or because the press outlasted the 1 second that write waits (capability `client-reactivity`, "Debounced and lazy fields"); a shard that comes entirely after the pressed element and still moves it through layout; a shard in a shadow tree, for a press outside that tree; a press inside an `iframe`, which the page is not told of. A key typed while the button is really held ends the press, Caps Lock and a key of an input method included, so the answer may be applied under the pointer and that press's click be lost. A custom slider, a resize handle or a repeating button that feeds a shard containing it or before it shows nothing new until the release or 10 seconds after the press began.

#### Scenario: A taller answer under the pressed button
- **WHEN** a button below a shard is pressed, the shard's argument is then given a number through a field bound without a delay, and the answer, taller above the button, arrives while the button is down
- **THEN** nothing of the shard changes while it is down, and on the release the button's handler runs once, the click before `templstack:shard`, and the answer is applied (`browser/e2e` `TestShardAnswerWaitsForAPressInTheBrowser`, case `moved`; `browser` `runtime.shardhold.press.test.mjs`, "the answer waits, pending, for the release of a press inside the shard, and comes after its click")

#### Scenario: An answer that removes the pressed button
- **WHEN** the waiting answer no longer holds the pressed button
- **THEN** the click still runs the button's handler once, and then the answer takes the button away (`browser/e2e` `TestShardAnswerWaitsForAPressInTheBrowser`, case `gone`)

#### Scenario: Released outside the button
- **WHEN** the pointer is moved off the button and released
- **THEN** no click happens and the answer is applied (`browser/e2e` `TestShardAnswerWaitsForAPressInTheBrowser`, case `released outside`)

#### Scenario: A press never released
- **WHEN** the release never comes
- **THEN** the answer is applied at the limit, 5 seconds after it arrived, not before and not long after (`browser/e2e` `TestShardAnswerOfAPressNeverReleasedInTheBrowser`, with a shorter limit; `browser` `runtime.shardhold.press.test.mjs`, "a press never let go holds an answer for 5 seconds")

#### Scenario: A range dragged in the shard it feeds
- **WHEN** a range input inside a shard, bound to the shard's argument, is pressed and dragged
- **THEN** the shard keeps updating with the button down, its `input` having ended the press (`browser/e2e` `TestRangeDraggedInItsShardInTheBrowser`)

#### Scenario: A touch tap over a live frame
- **WHEN** an answer of a live shard lands under a finger on its button, and more frames come before the finger is lifted
- **THEN** the finger lifted once the page has read both frames, the click runs its handler, then the answer is applied, and the frames that came meanwhile make exactly one request more (`browser/e2e` `TestTouchTapOverALiveFrameInTheBrowser`)

#### Scenario: A finger or a pen
- **WHEN** a finger or a pen goes up on the shard and its click comes in a later task, or none comes
- **THEN** the press ends after the click, or 350 ms after the pointer went up (`browser` `press.test.mjs`, "a touch's click may come in a later task: it is waited for, for 350 ms", "a pen's click may come in a later task: it is waited for, for 350 ms", "a click's own input and change do not end the wait earlier")

#### Scenario: A script's click while a finger's click is waited for
- **WHEN** a finger went up on the shard and a script dispatches a click before the finger's own
- **THEN** the press goes on, and ends after the finger's click (`browser` `press.test.mjs`, "a script's click while a finger's is waited for does not end the wait")

#### Scenario: A prevented click on a bound checkbox
- **WHEN** a bound checkbox of the shard is pressed while an answer arrives, and the click's default is prevented
- **THEN** the signal and the checkbox are as before the click once the answer is applied (`browser/e2e` `TestPressRefusedOverAnAnswerInTheBrowser`)

#### Scenario: Nested shards
- **WHEN** a pointer is held on a button of an inner shard, or on a button of the outer shard before the inner one, or before both
- **THEN** in the first case an answer of the outer shard waits; a press before a shard, or on the outer shard's own content before the inner one for the inner one's answer, holds nothing (`browser` `runtime.shardhold.press.test.mjs`, "a press in an inner shard holds the answer of the shard around it", "a press before the shard holds nothing", "a press in the shard around it, before it, holds nothing")

#### Scenario: A press that holds nothing
- **WHEN** the pointer goes down with another button, with Ctrl, or is not the primary one
- **THEN** no answer waits, and a second finger leaves the first one's press (`browser` `press.test.mjs`, "a press with another button holds nothing", "a press with Ctrl, which opens a menu on macOS holds nothing", "a press with a second finger holds nothing", "a second finger leaves the first one's press"; `browser/e2e` `TestShardHoldInTheBrowser`)

#### Scenario: What ends a press
- **WHEN** the pointer goes up, also elsewhere, or is cancelled, a context menu opens, the window loses the focus, a key that is no modifier goes down, or the pressed field has an `input` or a `change`
- **THEN** the press ends after the timers the handlers of that event set (`browser` `press.test.mjs`, the cases "... ends a press, after the timers its handlers set")

#### Scenario: What leaves a press
- **WHEN** another field has a `change`, a script clicks, or another pointer goes up while the pointer is down
- **THEN** the press goes on (`browser` `press.test.mjs`, "the change of a field that lost the focus leaves the press", "a script's click leaves the press", "the pointerup of another pointer leaves the press")

#### Scenario: A new press
- **WHEN** a press whose end was never told is followed by another one
- **THEN** the wait for the first ends and the second one holds (`browser` `press.test.mjs`, "a new press ends the wait for one whose end was never told, and holds in its turn")

#### Scenario: A listener's hold and a press
- **WHEN** a listener of `templstack:beforeshard` holds the answer and a pointer goes down in the shard before the held promise settles, or a press is followed by another while the answer waits
- **THEN** the answer waits for both, and is applied 5 seconds after it arrived at the latest (`browser` `runtime.shardhold.press.test.mjs`, "a listener's hold and a press share the 5 seconds, and each is waited for", "a press begun while the answer waits is waited for too, within the same 5 seconds")

#### Scenario: A press held for long
- **WHEN** an answer arrives 8 seconds after a press began
- **THEN** it is applied 10 seconds after the press began (`browser` `runtime.shardhold.press.test.mjs`, "a press holds no answer 10 seconds after it began")

#### Scenario: The click changes the shard's argument
- **WHEN** the click of the release writes an argument of the shard while its answer waits
- **THEN** that answer is never applied, and the new request's answer dispatches its own `templstack:beforeshard` and is applied (`browser` `runtime.shardhold.press.test.mjs`, "a click that writes the argument drops the held answer for its own")

#### Scenario: What waits for nothing
- **WHEN** during a press an answer equals the last one the instance received, the instance leaves the page, or the pressed element has left the page before the answer
- **THEN** the equal answer dispatches no `templstack:beforeshard`, the released instance's answer is dropped without an error, and the last is applied at once (`browser` `runtime.shardhold.press.test.mjs`, "an answer equal to the last, and one of an instance that left the page, wait for nothing", "a pressed element that left the page holds nothing")

#### Scenario: A shard above the pressed control
- **WHEN** a button of another shard is pressed, and the answer of a shard above it, taller than before, arrives while the button is down
- **THEN** nothing changes while it is down, the button's handler runs once on the release, and then the answer is applied (`browser/e2e` `TestShardAnswerWaitsForAPressInTheBrowser`, case `in a shard above`)

#### Scenario: A shard below the pressed control
- **WHEN** a button is pressed and the answer of a shard that comes after it in the document arrives
- **THEN** the answer is applied with the button down, and the release still runs the button's handler (`browser/e2e` `TestShardAnswerBelowAPressInTheBrowser`)

#### Scenario: Contains, precedes, follows
- **WHEN** the press is inside a shard, on an element after it, or on an element around it
- **THEN** the first holds that shard and not one that starts after the pressed element, the second holds both, and the third does not hold it (`browser` `press.test.mjs`, "a part without an end holds what it contains and what comes after its start, not what comes before")

#### Scenario: Several answers for one press
- **WHEN** the answers of the pressed element's shard and then of a shard above it arrive during a press, and one of a shard below
- **THEN** the one below waits for nothing, and the other two are applied after the release in the order they arrived (`browser` `press.test.mjs`, "the answers of a shard above the press and of its own come after it, as they came; a shard below waits for nothing")

#### Scenario: A release the page is not told of, then a key
- **WHEN** a `select` or a scrollbar is pressed, its release is left out, a key goes down, and then an answer arrives
- **THEN** the answer is applied as it comes, not at the limit (`browser/e2e` `TestShardAnswerAfterAPressWithoutAReleaseInTheBrowser`, cases `a select's list closed with Escape, then a key`, `a scrollbar, then a key`; `browser` `press.test.mjs`, "the key Tab ends a press, after the timers its handlers set")

#### Scenario: A move without a button
- **WHEN** a `select` is pressed, its release is left out, and its pointer moves with no button down
- **THEN** the press ends at once and a later answer is applied as it comes (`browser/e2e` `TestShardAnswerAfterAPressWithoutAReleaseInTheBrowser`, case `a select's list closed with Escape, then a move`; `browser` `press.test.mjs`, "a move of the pressed pointer without a button ends the press at once: its release was not told")

#### Scenario: A scrollbar let go
- **WHEN** the scrollbar of a scrolled list is pressed and released, and then an answer arrives
- **THEN** the answer is applied as it comes (`browser/e2e` `TestShardAnswerAfterAPressWithoutAReleaseInTheBrowser`, case `a scrollbar let go`)

#### Scenario: A modifier alone, another pointer's move, a move with a button held
- **WHEN** Shift, Control, Alt, AltGraph or Meta goes down, another pointer moves without a button, or the pressed one moves with a button down
- **THEN** the press goes on (`browser` `press.test.mjs`, the cases "... alone leaves the press", "a move of another pointer leaves the press", "a move with the button down leaves the press")

#### Scenario: A Shift-click over an answer
- **WHEN** Shift goes down, also repeated, while a button is held and an answer waits
- **THEN** nothing changes until the release, and the click runs before the answer is applied (`browser/e2e` `TestShiftClickOverAnAnswerInTheBrowser`)

#### Scenario: A key or a move while a finger's click is waited for
- **WHEN** a finger has gone up and a key goes down or a move without a button comes before its click
- **THEN** the wait for the click goes on (`browser` `press.test.mjs`, "a key or a move while a finger's click is waited for does not end the wait")

#### Scenario: A shard before the pressed control, on the Node page
- **WHEN** a button after a shard is pressed and the shard's answer arrives
- **THEN** the answer waits for the release (`browser` `runtime.shardhold.press.test.mjs`, "a press after the shard, which its answer would move, holds the answer")

#### Scenario: A held key's repeats
- **WHEN** a key held down repeats during a press
- **THEN** the press goes on (`browser` `press.test.mjs`, "the repeat of a key held down leaves the press")

#### Scenario: A select's list closed by a key in a headed Chrome
- **WHEN** a click opens a `select`'s list and Escape or Enter closes it with nothing chosen, the page told no `pointerup`
- **THEN** the move Chrome reports ends the press, and the next answer is applied as it comes (`browser/e2e` `TestSelectClosedByAKeyInAHeadedBrowser`, run with `TEMPLSTACK_HEADED=1`)

#### Scenario: A page's listener on the document that stops an event
- **WHEN** a capture listener of the page on the document, added before the runtime's, stops the `click`, the `pointerup` or every event of the press, and a finger presses the shard, its answer arrives and the finger goes up
- **THEN** the answer is held until the click and applied right after it, not 350 ms after the pointer went up (`browser` `press.test.mjs`, "a finger's click has the held answer applied, whatever the page's own listener stops: ...", the cases `nothing`, `click`, `pointerup` and all types)

#### Scenario: A touch tap whose click the page stops
- **WHEN** a button of a shard is tapped, the shard's answer lands under the finger, and the page's own capture listener on the document, there before the runtime's, stops the click
- **THEN** the held answer is applied right after the click, also where the wait for a finger's click is made long (5 seconds) for the case (`browser/e2e` `TestTouchTapWhoseClickThePageStopsInTheBrowser`)

#### Scenario: A script's event on the window itself
- **WHEN** a script dispatches a `pointerdown` on the window, or a `keydown` on it while the visitor's press is held
- **THEN** the first starts no press and the second leaves the press (`browser` `press.test.mjs`, "what a script dispatches on the window itself is no press and ends none")

#### Scenario: A document without a window
- **WHEN** a pointer goes down and up on an element of a document that has no window
- **THEN** the press is held, and ends after the release (`browser` `press.test.mjs`, "the presses of a document without a window are followed on the document")

### Requirement: The runtime's bookkeeping is heard on the window

The runtime SHALL hear the events of its own bookkeeping on the document's window in the capture phase, or on the document itself where it has no window, so that a listener of the page on the document that stops such an event hides nothing from it. That bookkeeping is: following a press (requirement "A shard's answer waits for a held pointer"), making a waiting write (`Lazy`, `Debounce`) before a click on a link or a form's submission leaves the page, noting a press inside an element with a click `Outside` handler and the click that follows it, following a choice being made in a control and text being edited, and noting the visitor's acts. An event a script dispatches on the window itself SHALL NOT be heard by these listeners.

A click from inside an `a` or `area` with `href` SHALL make the writes that wait for a press. The submission of any form of the page outside a shadow tree SHALL make those and the focused field's waiting write before the submission leaves, also of a field the form does not hold, also when a script calls `requestSubmit()`, and also when the page then prevents the submission. A form inside a shadow tree, whose `submit` the window does not hear, SHALL make only the writes of its own bound fields at its submission. Either SHALL be made as the event is heard on the window, before a listener of the page on the document hears the click or the submit.

The page's handlers (`on.*`, `on.Document` and `on.Window` included) and the following of links and forms SHALL respect what the page stops, except that under the Navigation API a link whose click is stopped from propagating can still be followed in place (`client-navigation`, "Who cancels a GET form or a replacing link"). So SHALL `Bind`, which listens for `input` and `change` on the field itself: text whose `input` the page stops on the document SHALL NOT be written into the signal by that `input`.

A write made at a submission renders at once. Where it makes a block take the submitted form out of the page, the browser drops the submission, of a visitor and of a script alike.

Not covered: a capture listener that the page puts on the window before the runtime's, which the runtime adds as it first needs them, and that stops the event.

#### Scenario: A stopped click on a link
- **WHEN** a write waits for a press, a capture listener of the page on the document, there before the runtime's, stops every `click`, and a button and then a link are clicked
- **THEN** the button's click leaves the write waiting and the link's makes it, and the leave guard over the typed text is asked as the browser follows the link (`browser` `stoppedEvents.test.mjs`, "a stopped click on a link makes the write that waits for the press, before the link is followed"; `browser/e2e` `TestStoppedClickOnALinkMakesTheWaitingWriteInTheBrowser`)

#### Scenario: A stopped submit
- **WHEN** the page's listener on the document stops the `submit` of a form with a hidden field that follows the signal, while the text of a `Lazy` or `Debounce` field waits, the field focused or left by a press
- **THEN** the signal and the hidden field hold the typed text, and the server receives it, also when a script called `requestSubmit()` (`browser` `stoppedEvents.test.mjs`, "lazy: a stopped submit has the hidden field carry what is typed in the focused field, and what waits for a press", "debounce:300: ..."; `browser/e2e` `TestStoppedSubmitSendsTheTypedTextInTheBrowser`)

#### Scenario: A submission of a form the focused field is not in
- **WHEN** a focused `Debounce` field holds unwritten text and another form, with a hidden field that follows the signal, is submitted, the page preventing the submission
- **THEN** the signal and the hidden field hold the typed text (`browser` `stoppedEvents.test.mjs`, "a submit makes the waiting write of the focused field outside its form, also a script's and one the page prevents")

#### Scenario: A write at a submission that takes the form out of the page
- **WHEN** a block shows a form only while the signal is empty, a `Debounce` field, in the form or outside it, holds unwritten text, and the visitor presses the form's button or a script calls `requestSubmit()`
- **THEN** the form hears its `submit` when it is already out of the page, and nothing is sent (`browser/e2e` `TestSubmitWhoseWriteRemovesItsFormInTheBrowser`, the four cases)

#### Scenario: The write comes before the document's listeners
- **WHEN** a link is pressed while a `Lazy` field holds unwritten text, and a listener of the page on the document notes the click
- **THEN** the signal is written before the listener hears the click (`browser/e2e` `TestDelayedWriteBeforeThePageIsLeftInTheBrowser`, cases `a link in place, api`, `a link in place, history`)

#### Scenario: A stopped pointerdown inside an element with an outside handler
- **WHEN** the page stops the `pointerdown`, and a drag begins inside an element with a click `Outside` handler and ends outside it
- **THEN** the drag's click does not run the handler, and the next press that starts outside does (`browser` `stoppedEvents.test.mjs`, "a drag begun inside with a stopped pointerdown and released outside is no click outside"; `browser/e2e` `TestStoppedPointerdownInsideIsNoClickOutsideInTheBrowser`)

#### Scenario: A drag whose pointerdown and click are both stopped
- **WHEN** the page stops the `pointerdown` inside an element with a click `Outside` handler and the click that follows it, and a click elsewhere then comes with no `pointerdown`, a script's or a key's
- **THEN** that click runs the handler (`browser` `stoppedEvents.test.mjs`, "a drag begun inside whose pointerdown and click are both stopped leaves the next click outside, a script's or a key's, one")

#### Scenario: A stopped change of a select
- **WHEN** the page stops the `change` of a select bound to a render key
- **THEN** the choice is finished and the page is rendered for it (`browser` `stoppedEvents.test.mjs`, "a stopped change of a select finishes the choice, and its move starts"; `browser/e2e` `TestStoppedChangeOfASelectMovesInTheBrowser`)

#### Scenario: A stopped input in editable content
- **WHEN** the page stops the `input` of editable content, and typed text then asks for a render of the part that holds it
- **THEN** the content counts as edited and the render does not drop it: the address changes and the page stays (`browser` `stoppedEvents.test.mjs`, "a stopped input in editable content counts as edited: a render does not drop it")

#### Scenario: A stopped end of a composition
- **WHEN** a render waits for an input method's composition and the page stops its `compositionend`
- **THEN** the render is made at once (`browser` `stoppedEvents.test.mjs`, "a stopped end of a composition has the render that waited for it made at once")

#### Scenario: A stopped act of the visitor's
- **WHEN** the renders for a written render key stopped, and the page stops the visitor's `keydown`
- **THEN** the act starts the count again, and a script's event does not (`browser` `stoppedEvents.test.mjs`, "the brake counts a stopped act of the visitor's")

#### Scenario: The order of the window's listeners
- **WHEN** the runtime follows presses and choices of controls
- **THEN** of the listeners on the window the press is noted first, and a control's choice before the move it makes (`browser` `stoppedEvents.test.mjs`, "the window's listeners run in order: the press, what holds a render, the brake, the choice, its move")

#### Scenario: A document without a window
- **WHEN** an event is dispatched on an element of a document without a window, and one on the window itself of a document that has one
- **THEN** the first is heard on the document, and the second is not heard (`browser` `stoppedEvents.test.mjs`, "watch listens on the window, not to what is dispatched on it, until its remover runs; on a document without one")

### Requirement: The page marks a session that a guard says is gone
The page SHALL learn that its session is gone from the response header
`X-Templstack-Session` alone, with the exact value `gone` or `gone refresh`,
on an answer below 500 to a request of the runtime, the live connection's
included, or on a page of its build that a navigation or a refresh fetches in
place. A page fetched ahead of a visit, a navigation's check, a status, a
refused connection, another tab's news and any other value SHALL say nothing.
On such an answer the `html` element SHALL get
`data-templstack-session="gone"`, for the page's styles. The attribute SHALL
be removed only when:

- the page adopts a new tag ("A page adopts a new tag only along its own");
- a page is shown: one the runtime shows in place, the one fetched with the
  header included, or this one again from the back-forward cache;
- the live connection opens with a live shard kept, and its answer carried no
  `X-Templstack-Session`;
- an answer other than the live connection's own says that the session
  started or ended (`X-Templstack-Live: reconnect`), one to a request made for
  another tab's news included.

The same attribute holds `changed` ("A page of another visitor is marked, and
never navigates by itself"): a live shard kept and an answer that says the
session changed SHALL leave that value.

When one answer says both that the session changed and that it is gone, gone
SHALL win. A page whose answers never carry the header SHALL never have the
attribute.

#### Scenario: The live connection and a shard
- **WHEN** the live connection's answer, or a shard's, carries `gone`
- **THEN** the `html` element has the attribute and the page is not fetched again (`browser/test/sessionGone.test.mjs`: `gone on the live connection's answer marks the page, and refreshes nothing`, `gone on a shard's answer marks the page`)

#### Scenario: Nothing but the header
- **WHEN** a shard is answered a bare 401, another one an unknown value, another tab's news arrives and the live connection is refused
- **THEN** the page has no attribute and is not fetched again (`browser/test/sessionGone.test.mjs`: `a bare 401, a refused connection, news and an unknown word say nothing`)

#### Scenario: A page fetched ahead or checked
- **WHEN** the answer to a prefetch or to a navigation's check says `gone refresh`
- **THEN** the page on screen is not marked, while the same answer to the fetch of a visit marks it (`browser/test/sessionGone.test.mjs`: `a page fetched ahead, or by the view's check, says nothing of the page on screen`)

#### Scenario: An answer of 500 or more
- **WHEN** a shard is answered 500 or 503 with `gone refresh`
- **THEN** the page is neither marked nor fetched again (`browser/test/sessionGone.test.mjs`: `an answer of 500 or more knows nothing of the session`)

#### Scenario: A live shard kept again
- **WHEN** a connection keeps a live shard while its answer says `gone`, and a later connection keeps it with an answer that says nothing
- **THEN** the first leaves the attribute and the second removes it (`browser/test/sessionGone.test.mjs`: `a live shard kept again clears the mark; a kept one beside a refused one does not`)

#### Scenario: The session changed
- **WHEN** a marked page gets an answer with `X-Templstack-Live: reconnect`, to a request of its own or one made for another tab's news
- **THEN** the attribute is removed (`browser/test/sessionGone.test.mjs`: `an answer that says the session changed clears the mark, by news too`)

#### Scenario: Both in one answer
- **WHEN** an answer carries `X-Templstack-Live: reconnect` and `X-Templstack-Session: gone`
- **THEN** the page has the attribute (`browser/test/sessionGone.test.mjs`: `an answer that ended the session and says it is gone marks the page`)

#### Scenario: A page shown
- **WHEN** a marked page is shown anew, or again from the back-forward cache
- **THEN** the attribute is removed (`browser/test/sessionGone.test.mjs`: `a page shown clears the mark, one from the back-forward cache too`)

#### Scenario: A navigation in place
- **WHEN** the started runtime gets an answer with `gone`, and a navigation then shows a page
- **THEN** the answer marks the page and the shown page has no attribute (`browser/test/sessionGone.test.mjs`: `boot hears the guards, and a page a navigation shows clears the mark`)

### Requirement: A page told that its session is gone may fetch itself again
On `gone refresh` the page SHALL fetch itself again in place, as
`ui.RefreshPage()` does, for the answer to a request of its parts (a shard, a
resource, a procedure and the like), the live connection's and a names
update's included. The mark alone SHALL be set for a page fetched in place,
for an answer whose redirect the runtime follows and for a request that
another tab's news led to. The refresh is for a session the server lost or
let expire: a tab nobody touched SHALL NOT be fetched again because another
tab signed out, so:

1. "gone" SHALL be learnt only as "The page marks a session that a guard says
   is gone" says.
2. Another tab's news of a session change SHALL count from the moment it is
   heard, with or without live parts and however long acting on it is held
   back; a return from the back-forward cache counts as news. It drops a
   refresh that waits.
3. After news, answers of the live connection SHALL only mark until a page is
   shown, and all other answers until a page is shown or the visitor acts: a
   trusted `keydown`, `pointerdown`, `click` or `input`, not `change`.
4. From the moment the server ends the live connection with `reconnect`, the
   answers other than the live connection's SHALL be held as in 3, before the
   next connect is answered and when it fails. The live connection's own
   answers SHALL only mark until it opens again, however many attempts that
   takes, or until a page is shown; an act of the visitor does not end this.
   One that says "gone" SHALL count as news. An open that keeps a name of the
   page (a shard, a resource or an event), or that a page without names makes
   for its streams, and whose answer does not say "gone", SHALL end this hold
   of the live connection's answers, and not that of news heard before the
   frame or since. A refused open, which keeps none of the names listed, SHALL
   NOT end it, nor SHALL hiding the page and showing it again. Note: a page
   shown while the first connect after the frame is under way does not free the
   answer to that connect, which only marks.
5. A live shard kept, an answer that says the session changed and a
   back-forward cache return SHALL remove the attribute but not the memory of
   the news; a page shown SHALL clear both.
6. A refresh SHALL run at most once a minute per tab, counted in
   `sessionStorage`, only while the page is visible, a hidden page waiting
   until it is shown, and never while a leave guard is true (the visitor SHALL
   NOT be asked), a document load is under way or there is no
   `sessionStorage`.
7. A later answer that says `changed`, the session being another visitor's,
   SHALL drop a refresh that waits.

The page still refreshes on a connect after a real loss, with no news, no
renewed connection that said "gone" since it was shown and no renewal that
waits for its open (a server restart), and
on the answer to a shard, a poll or a stream with no news and no renewed
connection since the visitor's last act or since it was shown.

The page only marks: on any ask, poll, stream or live retry after news in an
untouched tab; on live answers after news, also once the visitor acted; on an
expiry found as the server renews the connection, one by a server that lost
its sessions between the `reconnect` frame and the next open included; on a
page fetch; and on a followed redirect. An answer that arrives before the news
is heard, with no renewal that holds it, MAY still refresh: with a session
cookie of its own, the application's guard is what tells signed out from
expired.

#### Scenario: A server restart
- **WHEN** the reconnect after a loss is answered `gone refresh`
- **THEN** the page is marked and fetched again once (`browser/test/sessionGone.test.mjs`: `a server restart: gone refresh on the reconnect fetches the page again, once`)

#### Scenario: A part's answer, and a followed redirect
- **WHEN** a shard is answered 401 with `gone refresh`, and on another page a shard is answered with a redirect to `/login` and the same header
- **THEN** the first page is fetched again; the second is marked, follows `/login` and is not fetched again (`browser/test/sessionGone.test.mjs`: `gone refresh on a part's answer: a refresh, but none beside a redirect that is followed`)

#### Scenario: A names update
- **WHEN** a names update is answered 204 or 409 with `gone refresh`, the update of the page's own change or one that follows from news
- **THEN** the page's own is fetched again, and the other only marked (`browser/test/sessionGone.test.mjs`: `a names update's answer, 204 or 409: led it refreshes, by another tab's news it only marks`)

#### Scenario: A page fetched in place
- **WHEN** the answer to a navigation's page says `gone refresh`
- **THEN** the page is marked and not fetched again (`browser/test/sessionGone.test.mjs`: `a page's own fetch, a navigation's or one ahead, marks but does not refresh`)

#### Scenario: Another tab's news
- **WHEN** another tab's news makes the page ask and connect again, and both are answered `gone refresh`
- **THEN** the page is marked and not fetched again (`browser/test/sessionGone.test.mjs`: `another tab's news: neither its connection nor its asks refresh the page`)

#### Scenario: News while the page was hidden or its connection lost
- **WHEN** news arrives while the page is hidden or its live connection is lost, and the attempt after it is answered `gone refresh`
- **THEN** the page is not fetched again (`browser/test/sessionGone.news.test.mjs`: `news heard while the page was hidden, or its connection lost: the attempt after it refreshes nothing`)

#### Scenario: A public shard kept after news
- **WHEN** after news an open keeps a live shard, and the connection is made again after the page was hidden, after a loss or after the server's `reconnect`
- **THEN** the kept shard removes the attribute, and the later `gone refresh` only marks (`browser/test/sessionGone.news.test.mjs`: `an open that kept a public shard after the news: a later attempt refreshes nothing`)

#### Scenario: Until the visitor acts
- **WHEN** after news and a failed attempt the parts are answered `gone refresh`, after a script's event, and then after a `pointerdown` of the visitor
- **THEN** only the last one fetches the page again (`browser/test/sessionGone.news.test.mjs`: `news, then a failed attempt: what the parts ask refreshes nothing until the visitor acts`)

#### Scenario: What counts as an act
- **WHEN** after news the visitor's `keydown`, `pointerdown`, `click` or `input`, or a `change`, precedes a shard's `gone refresh`
- **THEN** the page is fetched again after each but the `change` (`browser/test/sessionGone.news.test.mjs`: `a key, a pointer, a click and an input are acts; a change, which a removed field fires, is none`)

#### Scenario: An act does not free the live connection
- **WHEN** after news the visitor acts and the live connection is answered `gone refresh`, and again after a page was shown
- **THEN** only the second fetches the page again (`browser/test/sessionGone.news.test.mjs`: `after news, an act does not free the live connection's answers: only a page shown does`)

#### Scenario: A page without live parts
- **WHEN** a page without a live connection hears news and its poll is answered `gone refresh`
- **THEN** the page is not fetched again, as it is without the news (`browser/test/sessionGone.news.test.mjs`: `a page without a live connection hears news: its poll refreshes nothing`)

#### Scenario: News whose act is held back
- **WHEN** news arrives while acting on it is held back, and an ask or a retry after a loss is answered `gone refresh`
- **THEN** the page is not fetched again (`browser/test/sessionGone.news.test.mjs`: `news whose act is held back counts at once: an ask, or a retry after a loss, refreshes nothing`)

#### Scenario: News drops a waiting refresh
- **WHEN** a hidden page is told `gone refresh`, news arrives, and the page is shown
- **THEN** it is not fetched again (`browser/test/sessionGone.news.test.mjs`: `news drops a refresh that waits for the page to be shown`)

#### Scenario: Back from the back-forward cache
- **WHEN** a marked page is shown again from the back-forward cache and its attempt is answered `gone refresh`
- **THEN** the attribute was removed and the page is not fetched again (`browser/test/sessionGone.news.test.mjs`: `back from the back-forward cache, where news may have been missed: the attempt refreshes nothing`)

#### Scenario: What forgets the news
- **WHEN** after news an answer to an ask by news says that the session changed, or instead a page is shown, and a connect after a loss is answered `gone refresh`
- **THEN** only the page shown lets it fetch the page again (`browser/test/sessionGone.news.test.mjs`: `a session change in an answer to an ask by news does not forget the news; a page shown does`)

#### Scenario: The server's reconnect frame and another tab's sign-out
- **WHEN** the server ends the connection with `reconnect`, news arrives before the next answer, after it or never, and the answers say `gone refresh`, also after a later loss
- **THEN** the page is marked and never fetched again (`browser/test/sessionGone.news.test.mjs`: `another tab signs out: the server's reconnect frame, before or after the news, refreshes nothing`)

#### Scenario: An expiry found at a renewal
- **WHEN** the connect after the server's `reconnect` and then a shard say `gone refresh`, and later the visitor acts or a page is shown and a shard says it again
- **THEN** only the last answer fetches the page again (`browser/test/sessionGone.news.test.mjs`: `an expiry found as the server renews the connection waits for the visitor's act, or a page shown`)

#### Scenario: A stream after a renewal
- **WHEN** after the server's `reconnect` a stream that attaches again is answered `gone refresh`, the connect's answer saying it too or nothing
- **THEN** the page is not fetched again (`browser/test/sessionGone.news.test.mjs`: `the server's reconnect frame: the stream that attaches again refreshes nothing`)

#### Scenario: Asked before the renewed connection is answered
- **WHEN** after the server's `reconnect` a part is answered `gone refresh` while the connect is unanswered, or after it failed, and again after the visitor acts
- **THEN** the first answer only marks and the second fetches the page again (`browser/test/sessionGone.news.test.mjs`: `the server's reconnect frame holds what the parts ask at once: before its connect is answered, or when it fails`)

#### Scenario: A renewed connection that does not open at once
- **WHEN** after the server's `reconnect` the connect gets no answer, once or twice, or a 503, and the retry is answered `gone refresh`, as is one after a later loss
- **THEN** the page is marked and never fetched again (`browser/test/sessionGone.news.test.mjs`: `the server's reconnect frame, then a connect it does not open: the retry refreshes nothing, nor one after it`)

#### Scenario: What ends the hold of a renewal
- **WHEN** after the server's `reconnect` the connect gets no answer, the retry opens and says nothing of the session, or instead a page is shown, and the next connect says `gone refresh`
- **THEN** the page is fetched again (`browser/test/sessionGone.news.test.mjs`: `the retry that opens and says nothing is gone, or a page shown, ends the hold of the server's reconnect frame`)

#### Scenario: An open that keeps no shard
- **WHEN** a page that listens to a server event alone gets the server's `reconnect`, the connect gets no answer, the retry opens with the event kept and says nothing of the session, and the connect after a loss says `gone refresh`
- **THEN** the page is fetched again (`browser/test/sessionGone.news.test.mjs`: `a page with a server event alone: the retry that opens ends the hold too, though it keeps no shard`)

#### Scenario: What does not end the hold of a renewal
- **WHEN** after the server's `reconnect` the connect gets no answer, then the retry's open keeps no name and the session changes in this tab, or instead the page is hidden and shown, and the next connect says `gone refresh`
- **THEN** the page is marked and not fetched again (`browser/test/sessionGone.news.test.mjs`: `the server's reconnect frame, then a refused open, or the page hidden and shown: neither ends the hold`)

#### Scenario: A page shown while the renewed connection is under way
- **WHEN** a page is shown between the server's `reconnect` and the answer to the next connect, which says `gone refresh`
- **THEN** the page is marked and not fetched again (`browser/test/sessionGone.news.test.mjs`: `a page shown while the connect after the server's reconnect frame is under way: that answer only marks`)

#### Scenario: News outlasts the hold of a renewal
- **WHEN** news arrives before the server's `reconnect`, before the next connect is answered or after it failed, the connection opens with nothing said of the session, and the connect after a loss says `gone refresh`
- **THEN** the page is not fetched again (`browser/test/sessionGone.news.test.mjs`: `news before or during the hold of the server's reconnect frame outlasts the open that ends it`)

#### Scenario: A renewal that says nothing
- **WHEN** the connect after the server's `reconnect` says nothing of the session, and the connect after a later loss says `gone refresh`
- **THEN** the page is fetched again (`browser/test/sessionGone.news.test.mjs`: `a renewal that says nothing is gone leaves the live connection its refresh after a loss`)

#### Scenario: A leave guard
- **WHEN** the page is told `gone refresh` while a leave guard is true
- **THEN** it is marked, not fetched again, and the visitor is asked nothing; with the guard false it is fetched again (`browser/test/sessionGone.test.mjs`: `a leave guard that is true: no refresh, and nobody is asked`)

#### Scenario: Once a minute
- **WHEN** two answers say `gone refresh` at once and a third a minute later
- **THEN** the page is fetched again once for the first two and once more for the third (`browser/test/sessionGone.test.mjs`: `twice within a minute: one refresh; a minute later another`)

#### Scenario: No session storage
- **WHEN** a page without `sessionStorage` is told `gone refresh`
- **THEN** it is marked and not fetched again (`browser/test/sessionGone.test.mjs`: `without session storage nothing stops a loop: no refresh`)

#### Scenario: A hidden page
- **WHEN** a hidden page is told `gone refresh` twice and is then shown, hidden and shown again
- **THEN** it is fetched again once when first shown, and not at all when a page was shown before that (`browser/test/sessionGone.test.mjs`: `a hidden page refreshes when it is shown, once, unless the session came back`)

#### Scenario: Another visitor meanwhile
- **WHEN** a hidden page waits to refresh and a later answer says `changed`
- **THEN** it is not fetched again when shown (`browser/test/visitor.test.mjs`: `changed takes back the refresh a hidden page waits with`)

### Requirement: Every request of a page names its visitor
Every request the runtime stamps with the page's build, a procedure call, a
stream, a form in place, an upload hook, a shard, a resource, the live
connection and an update of its names, SHALL carry `X-Templstack-Visitor`: the
tag the page sends now, which is the tag of the page on screen or one it adopted
since. It SHALL be `""` for a page that names no one, `?` for a page a shared
cache may keep, and absent for a tag that cannot be read. A request that is not
the runtime's, and one of a page without a build, SHALL carry none. The page data
request of a view navigation SHALL name the same tag, and `""` for a page with
another visitor's content. A request made while the old page is
removed SHALL name the old page's tag.

#### Scenario: Every kind
- **WHEN** a page of a tag, of none, of `?` or of an unreadable tag sends each kind of request
- **THEN** each names the tag, `""`, `?` or nothing (`browser/test/visitor.test.mjs`: `every kind of request names the page's visitor: a visitor's tag` and its three siblings, `an upload hook's request names the page's visitor: ...`)

#### Scenario: Not the runtime's
- **WHEN** a request lacks the runtime's header, or the page announces no build
- **THEN** no tag is added (`visitor.test.mjs`: `a request that is not the runtime's, and a page without a build, name no one`)

#### Scenario: As the old body is removed
- **WHEN** removing a focused field of the page left makes a call
- **THEN** the call names the old page's tag (`visitor.test.mjs`: `a change as the old body is removed calls with the old page's tag`, `a change as the old page region is removed calls with the old page's tag`)

#### Scenario: The names of the server
- **WHEN** the runtime's constants are read
- **THEN** its header names, its word `changed` and its refusal status are the server's (`ui` `TestVisitorNamesInTheRuntime`)

#### Scenario: A view navigation
- **WHEN** a view navigation is sent by a page whose session was renewed, or by a page of no one that became ann's
- **THEN** it names the new tag (`browser/test/visitor.mixedView.test.mjs`: `a view navigation from a page whose session was renewed names the new tag and keeps its layouts`, `a view navigation from a page of no one that became ann's names her, and no frame`)

### Requirement: A page adopts a new tag only along its own
A page SHALL send a tag an answer gives from then on only:

- on the answer to a request of its parts, when the request was sent with a tag
  the page has held since it was shown and the page still takes tags; a tag
  given to a request sent as `""` only while the page still sends `""`;
- on the answer to a page fetch, shown or not, whatever its status and also one
  that names no build, as a declined prefetch, when
  `X-Templstack-Visitor-From` is a tag the page has held since it was shown and
  the page still takes tags.

Of several the last to arrive counts, as its cookie is the one the browser
holds. Adopting a tag SHALL drop the pages fetched ahead and remove the
session mark. A page shown whole SHALL send its own tag and forget what was
adopted, and a swap of the page region alone SHALL leave the tag as it is. But
where the swap of the body carried something over, a kept element, a kept
attribute or what was entered, from a page that takes no tag any more, or that
sends another tag, not `""`, than the arriving page's (one it took while a view
transition held the swap, or that of a renewed session), the tag, the adopted
tags and the lock SHALL stay as they were. The page is of the visitor whose tag
it sends, also for what a navigation keeps (capability `client-navigation`, "No
page swap for another visitor") and for its snapshots.

#### Scenario: A tag given
- **WHEN** an answer to a call gives a tag
- **THEN** every later request names it and the live connection is made again with it (`browser/test/visitor.test.mjs`: `a tag an answer gives is sent from then on, by every kind of request`, `a page that names no one takes the tag of who signed in on it`)

#### Scenario: Two in flight
- **WHEN** two requests, or two page fetches, renewed the session and are answered in either order
- **THEN** the page sends the tag of the answer that arrived last (`visitor.test.mjs`: `two in flight: the last to arrive gives the tag, as its cookie is the browser's`, `two fetches that renewed the same session: the last to arrive gives the tag; another visitor's never`)

#### Scenario: A page fetch
- **WHEN** a prefetch or a navigation is answered with a renewal from the page's own tag, from another's, or without both headers
- **THEN** only the first gives the page the tag (`visitor.test.mjs`: `a prefetch whose session was renewed from the page's own gives its tag; any other gives none` and its two siblings, `a navigation superseded after its answer: the page that stays takes the tag of the session renewed`, `a page whose tag cannot be read takes none from a renewal`)

#### Scenario: A page shown
- **WHEN** a page is shown after a tag was adopted, or an answer arrives for a request of the page before
- **THEN** the page sends its own tag, and another visitor's page takes nothing (`visitor.test.mjs`: `an adopted tag ends at a page shown, which sends its own`, `an answer to a request of a page that left gives nothing to another visitor's, and marks nothing`, `a navigation shown sends its own page's tag, whatever its answer gave`, `boot sends the page's tag, then the adopted one; a refresh shows the next page, which sends its own`)

#### Scenario: A layout that outlives its page
- **WHEN** a request of a layout is answered after the next page of the same tag is shown
- **THEN** a renewal is adopted and a session started in place of it is not (`browser/test/visitor.another.test.mjs`: `a request of a layout that outlives its page gives the next page a renewal, never another visitor`)

#### Scenario: Pages fetched ahead
- **WHEN** the page adopts a tag while it holds a page fetched ahead
- **THEN** a click asks for that page again (`visitor.test.mjs`: `a tag adopted drops the pages fetched ahead, the old one's: the click asks again`)

#### Scenario: In Chrome
- **WHEN** a page of no one signs in and stays, or a page's procedure or a prefetch renews its session
- **THEN** its next act names the tag given and runs (`browser/e2e/visitor` `TestVisitorSignInStays`, `TestVisitorRenewedByAnAct`, `TestVisitorRenewedByAPrefetch`)

#### Scenario: A tag taken while the swap waits, or before the page arrives
- **WHEN** a renewal or a sign-in from no one is answered while a view transition holds a swap that carries a kept element, or a page still rendered for the session before a renewal arrives
- **THEN** the page shown goes on with the new tag (`browser/test/visitor.kept.test.mjs`: `a renewal that comes while a transition holds the swap, which carries a kept element: the page shown stays that visitor's`, `a sign-in on a page of no one that comes while a transition holds the swap, which carries a kept element: the page shown stays that visitor's`; `browser/test/visitor.now.test.mjs`: `a page on its way when the session was renewed is the same person's: the layouts stay, and the page sends the new tag`)

### Requirement: A page whose session may be another visitor's takes no more tags
A page that names a visitor SHALL take no more tags, until a page is shown
whole that the swap carried nothing into ("A page adopts a new tag only along
its own"), once the answer to a request it sent with a tag it holds either brings
another visitor's content, or says that the request started or ended a session
(`X-Templstack-Live: reconnect`, not on the live connection's answer) without
giving a tag, or gives a second sign-in to a page that was of no one. It SHALL
then send again the tag that request was sent with, unless that was `""`, so
that a renewal whose cookie is stored last cannot have what the page holds act for the first
visitor. A page that names no one is not affected. A refused act, and the live
connection's answer, SHALL NOT have this effect. As a cost, a read sent between
the moment a renewal's cookie is stored and the moment its answer is read may be
marked and hold the same person's page so until it is refreshed.

#### Scenario: A renewal after another's sign-in or content
- **WHEN** a renewal is answered after an answer that started another session in place, or brought another visitor's content, or the reverse order
- **THEN** the page sends its first tag and takes no later one (`browser/test/visitor.another.test.mjs`: `a renewal that arrives after a sign-in as another person, which stayed, is not taken`, `a renewal that arrives after another visitor's part is not taken`, `another visitor's part that arrives after a renewal takes the tag back`; `browser/test/visitor.test.mjs`: `a session change leaves changed, and a tag its answer gives is not taken`, `a page fetched ahead marks nothing, and a renewal leaves changed: the page holds another visitor's parts`)

#### Scenario: Two sign-ins in flight
- **WHEN** two requests of a page of no one each sign someone in
- **THEN** the first answer's tag is taken and no other (`visitor.another.test.mjs`: `of two sign-ins in flight on a page of no one the first is taken, whoever's the last`)

#### Scenario: What does not hold it
- **WHEN** the page's own act was refused, or its live connection's answer is marked, or a page of no one hears of a session change that names no one
- **THEN** it still takes the renewal or the sign-in (`visitor.another.test.mjs`: `a page whose own act was refused, or whose live connection is another's, still takes a renewal under way`, `a page of no one goes on with none after a change that names no one`)

#### Scenario: In Chrome
- **WHEN** a poll that renews ann's session is answered after a function signed bob in on the page
- **THEN** the page does not take the tag told, the server refuses its next act, and its next poll locks it (`browser/e2e/visitor` `TestVisitorRenewedAfterASwap`)

#### Scenario: Something carried into the next page
- **WHEN** a page whose act started another session in place is replaced by a page that keeps an element or an attribute of it, or refreshed, and a renewal of the first session is answered then
- **THEN** it takes the renewal only where the page before would have (`browser/test/visitor.kept.test.mjs`: `a page shown with a kept element takes a renewal only where the page before did`, `a page shown with what was entered, a refresh, takes a renewal only where the page before did`, `a page shown with a kept attribute takes a renewal only where the page before did`)

### Requirement: A page with another visitor's content sends no act
A page that names a visitor holds another visitor's content, and is locked,
once a success answer to a request of its parts, sent with a tag it holds and
not the live connection's own, says `changed`, or its live connection brings
content (capability `live-shards`). Until a page is shown whole that the swap
carried nothing into, every request the runtime stamps with the page's build
and did not mark as a read SHALL NOT be sent: it fails at once as the server's
refusal does, status 412 and `visitor changed`. The reads are a shard's, a
resource's, the live connection's request, its names update and detach, a
restarting stream, attached or direct, and the upload hook `abort`; they SHALL
go on. So a procedure call, a stream without `ui.Restart`, a form and the
upload hooks `begin`, `sign` and `complete` are not sent, nor a request of a
kind added later that nobody marked. Page fetches, prefetches and checks do not
pass this gate. A page that names no one is never locked. The server cannot
refuse these acts itself: an application's name for a visitor is the same after
a renewal.

#### Scenario: Acts
- **WHEN** a shard's answer marked `changed` arrived and the page calls a procedure, reads a stream or submits a form, with or without an upload
- **THEN** nothing is sent, `Failed()` is `visitor changed`, and once a page is shown, also one of the same tag, the act is sent (`browser/test/visitor.mixed.test.mjs`: `a call of a page with another visitor's content fails as visitor changed, and nothing is sent` and its siblings for `stream`, `form` and `form with an upload`)

#### Scenario: Reads go on
- **WHEN** such a page asks for a shard or a resource, makes or renames its live connection, attaches, detaches or directly reads a restarting stream, or is hidden while it uploads
- **THEN** the request is sent, of the uploads' hooks the `abort` alone (`browser/test/visitor.reads.test.mjs`: `a locked page asks for a shard`, `a locked page asks for a resource`, `a locked page makes its live connection again`, `a locked page changes the names of its live connection`, `a locked page attaches a restarting stream, and detaches it`, `a locked page reads a restarting stream directly where the connection is full`, `a locked page aborts the uploads it began, and sends no other hook`; `browser/test/visitor.mixed.test.mjs`: `a page with another visitor's content still reads, its restarting stream too`)

#### Scenario: A page of no one
- **WHEN** the same answer reaches a page that names no one
- **THEN** it goes on acting (`visitor.mixed.test.mjs`: `a page of no one goes on acting: no content is another visitor's there`)

#### Scenario: A region swap
- **WHEN** a page with layouts holds a request that started another session in place, and the region alone is swapped
- **THEN** it still takes no tag (`visitor.mixed.test.mjs`: `a region swap leaves the page's tag and its lock: the layouts are the page's before`)

#### Scenario: A kind of request nobody marked
- **WHEN** a locked page sends a stamped request of another kind
- **THEN** it is answered 412 and `changed` without being sent, and the same request marked as a read is sent (`browser/test/visitor.reads.test.mjs`: `a locked page refuses a request of a kind nobody marked as a read`)

#### Scenario: Locked while a swap waits
- **WHEN** another visitor's content comes while a view transition holds a swap
- **THEN** the page shown stays locked where the swap carries a kept element, and acts where it carries nothing; a locked page carries none into the next (`browser/test/visitor.kept.test.mjs`: `another visitor's content that comes while a transition holds the swap, which carries a kept element: the page shown stays locked`, `another visitor's content that comes while a transition holds the swap, which carries nothing: the page shown acts`, `a locked page carries no kept element into the next, which acts again`)

#### Scenario: In Chrome
- **WHEN** ann's page left open got bob's content, after bob signed in elsewhere, a renewal nobody declared, the same person signing in again, a middleware or a function that signed bob in on it
- **THEN** it sends no act, keeps what was typed and stays until it is refreshed or left, and the next page is shown whole and acts (`browser/e2e/visitor` `TestVisitorActRefused`, `TestVisitorRenewedUndeclared`, `TestVisitorSignedInAgain`, `TestVisitorSwappedByMiddleware`, `TestVisitorSwappedInPlace`, `TestVisitorRenewedAfterASwap`, `TestVisitorLockedPageReplacedWhole`)

### Requirement: A page of another visitor is marked, and never navigates by itself
On an answer below 500 that carries `X-Templstack-Session: changed` the `html`
element SHALL get `data-templstack-session="changed"`, for the page's styles.
Of `gone` and `changed` the last answer counts. An answer to a request sent with
a tag the page no longer sends SHALL NOT mark it, but one that brought another
visitor's content and locked the page SHALL. A page fetched ahead SHALL NOT
mark it. The mark SHALL be removed by a page shown, a return from the
back-forward cache and an adopted tag, and not by a live shard kept or an answer
that says the session changed. A page that holds another
visitor's content SHALL carry the mark, from the answer or frame that locked
it and again from the back-forward cache, until it is unlocked ("A page with
another visitor's content sends no act"); a
guard's `gone` said after that SHALL stand through later frames of the live
connection. The runtime SHALL NOT reload, refresh
or navigate for `changed`, and `changed` SHALL drop a refresh a `gone refresh`
waits with.

#### Scenario: Every read marks
- **WHEN** a shard, a resource, the live connection or a names update is answered with `changed`
- **THEN** the page is marked, shows what it got, and nothing moves or fails (`browser/test/visitor.test.mjs`: `the mark comes from the answer of every read, which is shown`; `browser/e2e/visitor` `TestVisitorReadMarks`)

#### Scenario: Which word counts
- **WHEN** answers say `gone`, `changed` and `gone`, one of 500 says `changed`, or `changed` is about a tag the page left
- **THEN** the last word marks, and the others mark nothing (`visitor.test.mjs`: `gone and changed: the last word counts`, `an answer of 500 or more marks nothing`, `changed about a tag the page no longer sends marks nothing; the act fails all the same`, `changed takes back the refresh a hidden page waits with`)

#### Scenario: What removes it
- **WHEN** a marked page gets a live shard kept, is shown anew or comes back from the back-forward cache
- **THEN** the shard leaves `changed` and removes `gone`, and a page shown removes either (`visitor.test.mjs`: `a live shard kept again leaves changed, and takes gone`, `a page shown takes the mark, one from the back-forward cache too`)

#### Scenario: Content of another visitor
- **WHEN** a page with another visitor's content comes back from the back-forward cache
- **THEN** it keeps the mark and sends no act (`browser/test/visitor.mixed.test.mjs`: `the mark of a page with another visitor's content stays as it comes from the back-forward cache`)

#### Scenario: The answer that locks
- **WHEN** another visitor's content answers a request of a tag the page no longer sends
- **THEN** the page is locked and marked (`browser/test/visitor.mixed.test.mjs`: `another visitor's part that answers a request of an older tag locks the page with the mark`)

#### Scenario: A guard's word on a locked page
- **WHEN** a guard says `gone` on a locked page and another frame comes over the live connection
- **THEN** the page stays marked `gone` (`browser/test/visitor.mixed.test.mjs`: `a guard's word on a locked page stays as more frames come over the live connection`)

### Requirement: A refused act fails as visitor changed
A 412 answer whose `X-Templstack-Session` is exactly `changed` SHALL fail the
act as any failure does: `Failed()` SHALL read `visitor changed`, and
`templstack:error` and `on.Failure` SHALL carry that reason with the status 412.
It SHALL NOT count as a page of another build, whatever it names, and what was
entered stays on the screen. Where the header is a guard's `gone` or
`gone refresh` instead, the act fails as `status 412` and the guard's word is
followed.

#### Scenario: Each kind of act
- **WHEN** a call, a stream, a form or an upload hook is refused
- **THEN** it fails as `visitor changed`, the page is marked, and nothing more is requested (`browser/test/visitor.test.mjs`: `a refused call fails as visitor changed, and nothing else happens` and its siblings for `stream`, `form` and `upload hook`; `the text and the reason of a refused act are the shared table's`)

#### Scenario: Other 412s
- **WHEN** an act is answered 412 with another build, with the application's own status, or with the refusal and a build
- **THEN** the first reloads as a stale page, the second is `status 412`, the third is `visitor changed` (`visitor.test.mjs`: `the build's 412 still reloads, and an application's own is a status`, `a refusal is never the build's 412, whatever it names`)

#### Scenario: A guard's word
- **WHEN** the refusal carries `gone` or `gone refresh`
- **THEN** the failure is `status 412`, the page is marked `gone` and refreshes only when asked (`visitor.test.mjs`: `a refused act whose guard said gone fails with its status, and the guard's word is followed`)

#### Scenario: In Chrome
- **WHEN** ann's page left open acts once the browser is bob's and before it got bob's content, or after a function signed bob in on it
- **THEN** the server refuses it, nothing is written, the page says `visitor changed`, keeps what was typed and stays (`browser/e2e/visitor` `TestVisitorActRefused`, `TestVisitorSwappedInPlace`, `TestVisitorRenewedAfterASwap`)
