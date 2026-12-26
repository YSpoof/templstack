## MODIFIED Requirements

### Requirement: A select keeps the visitor's choice, else follows the server
An update SHALL keep the option the visitor chose in an unbound `select` while
the response still has it, also when options are added, moved or disabled
around it or it is itself disabled, in an `optgroup` too. An option is the
same one as "Keys match list items" says, among the children of the same
`select` or `optgroup`; options without a key, or with a repeated one, SHALL
match by position, so the choice stays at its position. An option the update
adds SHALL NOT arrive selected unless it carries `selected`.

In a single `select`, the option the visitor chose SHALL stay selected while
the response still has it, whatever other option the response marks
`selected`, newly or not, added or already there, as a text field keeps what
was typed. A choice counts from the `select`'s `input` event, so a render that
the choice's own handler causes keeps it, also where the chosen option is one
an earlier answer had shown. In a `multiple` select an option the response
adds with `selected` SHALL be added to the chosen ones, and so SHALL an option
already there that the response newly marks when the visitor chose with a
modifier key, but not after a plain click, which also settles the options it
left deselected.

A `select` that no signal writes and the visitor never changed, and a single
one whose chosen option the response removed (in a `select` a signal writes,
by the rule below), SHALL show what a page loaded now shows: the last option
marked `selected` (every one with `multiple`), else the first enabled one, or
none with `multiple` or a `size` above 1. Such a `select` SHALL then follow
later answers as one never changed does, until the visitor chooses. Where an
option the visitor had chosen before the removed one no longer follows its
attribute, the update SHALL write its `selected`: it selects the marked one,
or, without a mark, deselects the one the browser fell back to, so that the
first enabled one shows. Where the marks of an answer have the browser select
another option than the visitor's choice, the update SHALL write the choice's
`selected`. A `select` that is new in the response SHALL arrive as parsed.

A signal writes a `select` only through a two-way binding or a reactive
`value` (capability `client-reactivity`, requirements "Select binding" and
"Initial content of text areas and selects"). When a block or a shard inside
such a single `select` renders again, the `select` SHALL show the option of
the signal's value, also one that just arrived, whatever options the render
marks `selected`; of several that hold it, the one shown stays, else the first
is shown. While no option holds the value, a `select` without a choice of the
visitor's SHALL follow its options as they change, and the option of the
signal's value SHALL show as it arrives.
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
In a `select` with a reactive `value` alone, another option the
visitor chose SHALL stay while it remains and the signal does not change, also
when the signal's option arrives; an option that a render left showing because
no option held the value is not the visitor's choice. An option the visitor chooses after that, the same one again too, SHALL count
as the visitor's choice. In a `select`
bound two-way, another option than the signal's that it showed while an option
held the value, and that no binding has written over since, as after a form's
reset, which the binding reads later, SHALL stay while it remains. The update
SHALL leave the signal its value. Such a `select` that a shard's response
holds is bound anew and follows its signal; a mark the server or a
shard's answer wrote for another value of the signal SHALL NOT show, neither
as the page starts, nor in a `select` the page keeps, nor in one an answer
inserts. A `value` attribute alone, which
HTML ignores on a `select`, SHALL leave it unbound.

#### Scenario: Options added around the choice
- **WHEN** the visitor chose `dory` and the response adds options before it, after it or in several places, a disabled one, an `optgroup` before its group, or options to its group, in a drop-down or a list box
- **THEN** `dory` stays chosen

#### Scenario: The choice moves or is disabled
- **WHEN** the response moves the chosen option up or down, past a marked one, moves its `optgroup`, or disables it, also while another option stays marked
- **THEN** it stays chosen

#### Scenario: Options without a key or with a repeated one
- **WHEN** the visitor chose the second option and the response adds one at the top, the options having no key or a repeated one
- **THEN** the second option is chosen, now showing another value

#### Scenario: A newly marked option
- **WHEN** the visitor chose an option of a single select and a response adds
  an option with `selected`, or writes `selected` on another, moving the mark
  perhaps, in this answer or a later one, the option then being the last
  marked
- **THEN** the chosen option stays

#### Scenario: Several newly marked options
- **WHEN** the response newly marks two options of a single select, added or
  already there
- **THEN** the chosen option stays

#### Scenario: An option a script selected
- **WHEN** a script selected an option of a single select and a response newly
  marks another, added or already there
- **THEN** the selected option stays

#### Scenario: A choice that renders
- **WHEN** each choice in a single `select` renders its option rows again, the
  answers drop the chosen option and mark others, one chosen before among
  them, and the visitor then chooses the option an answer had shown, whose
  handler renders once more
- **THEN** that option stays, whatever the render marks

#### Scenario: A mark on an option chosen before, or not new
- **WHEN** the response marks an option the visitor had chosen before choosing another, or keeps the mark an option had, also while it moves or options are added
- **THEN** the choice stays

#### Scenario: Marks change around the choice
- **WHEN** the response removes the mark of a later option, or marks the chosen option or one above the marked one, the visitor having chosen the option shown
- **THEN** the choice stays

#### Scenario: Multiple select
- **WHEN** the visitor chose options of a `multiple` select and the response
  adds options, one of them marked perhaps, or removes a chosen one
- **THEN** the choices still there stay chosen, an added marked one is chosen
  too, an added unmarked one is not, and an option the visitor had deselected
  that was marked before stays deselected

#### Scenario: A newly marked option of a multiple select
- **WHEN** the visitor chose an option of a `multiple` select with a plain
  click or with the control key, and the response newly marks another that is
  already there
- **THEN** after the control key both are chosen, and after the plain click
  only the visitor's one

#### Scenario: Never changed, no mark
- **WHEN** the visitor never changed a single select and the response adds an option at its top, also in an `optgroup` or among options without keys, reorders it, or disables the first
- **THEN** it shows the first enabled option

#### Scenario: Never changed, with marks
- **WHEN** the visitor never changed a single select and the response keeps, moves or removes its `selected`, also on a disabled placeholder
- **THEN** it shows the marked option, or without a mark the first enabled one

#### Scenario: Never changed, several marks
- **WHEN** a single select the visitor never changed has two marked options, kept as they were or the upper one newly marked, also in an `optgroup`
- **THEN** it shows the last marked one

#### Scenario: Never changed, the shown option loses its mark
- **WHEN** the response removes the mark of the option an untouched single select or list box shows while another stays marked, disabled perhaps
- **THEN** it shows the option still marked

#### Scenario: Nothing written where nothing has to change
- **WHEN** the answers leave a single select on its last marked option, never changed, or a `multiple` select with its marks as they were
- **THEN** the update writes no attribute in the select

#### Scenario: Never changed list box and multiple select
- **WHEN** the visitor never changed a select with a `size` above 1 or a `multiple` one and the response adds options or drops the mark
- **THEN** it shows nothing where nothing is marked, and a `multiple` select shows every marked option

#### Scenario: The chosen option removed
- **WHEN** the response removes the chosen option of a single select, alone, with its `optgroup` or with all others, and perhaps adds or reorders options
- **THEN** it shows what the response loaded as a page shows: the marked option, else the first enabled one, or none with a `size` above 1

#### Scenario: Removed with a default chosen before
- **WHEN** the visitor had chosen the marked option, or one that lost its mark, before the one the response removes
- **THEN** the marked option is shown, and without a mark the first enabled one

#### Scenario: Later answers after the choice was removed
- **WHEN** the response removes the chosen option and later responses move the
  mark or add an option above, the visitor choosing nothing more
- **THEN** the select shows what each of them loaded as a page shows

#### Scenario: Options added after the choice was removed
- **WHEN** one response removes the chosen option and a later one adds an option at the top, the option shown between them never chosen
- **THEN** the new first option is shown

#### Scenario: A select new in the response
- **WHEN** the response adds a `select`, with or without a marked option
- **THEN** it shows the marked option, else the first

#### Scenario: A block or shard inside a select a signal writes
- **WHEN** a select shows its signal's option, the first or a later one, marked by the server or not, bound two-way or by `Attr("value", …)`, and a block or a shard inside it renders again with an option added above
- **THEN** the select stays on that option and the signal keeps its value

#### Scenario: A signal with no matching option
- **WHEN** a block inside a select bound two-way or by a reactive `value`, whose signal no option holds, renders again with an option added above or with another one marked, the visitor having chosen nothing
- **THEN** the select shows what a page loaded now shows: the added option, or the marked one

#### Scenario: A block inside an unbound select
- **WHEN** a block inside an untouched select that no signal writes renders again with an unmarked option added above
- **THEN** the select shows the new first option

#### Scenario: A shard's answer marks another value of the signal
- **WHEN** a shard holds selects of `a`, `b` and `c` whose option of `b` is marked: a two-way one of page state at `b`, a two-way one of a storage signal whose stored value is `zz`, and a one-way one whose value is `zz`; the page starts, the visitor chooses `c` in the one-way one, the page state becomes `zz`, and two answers each mark `b` in every select, adding a two-way one of the page state
- **THEN** as the page starts they show `b`, `a` and `b`; after the choice and the change `a`, `a` and `c`; and after each answer the same, the added select showing `a` (`browser/e2e` `TestBoundRowsAnswerMarksAnOldValueInTheBrowser`)

#### Scenario: A bound select in a shard's response
- **WHEN** a shard renders again a bound select with an option added above the one its signal marks
- **THEN** it shows the signal's option

#### Scenario: The render's marks name another option or none
- **WHEN** a block or a shard inside a bound select renders again and marks no option, or another one than the signal's, already there or new, its options with keys or without
- **THEN** the select shows the signal's option

#### Scenario: The signal's option arrives
- **WHEN** a block or a shard inside a select bound two-way or by `value` renders again and adds the option of the signal's value, to other options or to none, marked, unmarked or beside a marked one
- **THEN** the select shows it and the signal keeps its value

#### Scenario: The signal's option leaves
- **WHEN** a block inside a bound select renders its rows again without the option of the signal's value, and adds another above
- **THEN** the select shows the first enabled option

#### Scenario: The signal's option leaves and returns
- **WHEN** a block inside a bound select renders its rows again without the option of the signal's value, and then with it again
- **THEN** the select shows that option

#### Scenario: Another option chosen under a one-way value
- **WHEN** the visitor chose another option than the signal's in a select with a `value` and no binding to write it, and a block inside renders again, adding an option above, adding the signal's option, marked or not, removing it and bringing it back, or removing the chosen one
- **THEN** the chosen option stays while it remains, else the signal's option is shown

#### Scenario: A one-way value the visitor left alone
- **WHEN** the visitor never chose in a select with a one-way `value`, and a block inside renders its rows without the signal's option and then with it
- **THEN** the select shows the signal's option

#### Scenario: An option a render left showing under a one-way value
- **WHEN** the visitor never chose, renders take the signal's option from a select with a reactive `value` alone and leave another shown, by position, after the signal changed away and back, over two renders, or with the option coming back in another list
- **THEN** the select shows the signal's option as it arrives

#### Scenario: A choice made while the signal's option is gone
- **WHEN** a render has taken the signal's option from a select with a reactive `value` alone, the visitor then chooses another option than the one left showing, or chooses after the one removed, and a later render brings the signal's option back
- **THEN** the visitor's choice stays

#### Scenario: A return to the option left showing
- **WHEN** the visitor leaves the option a render left showing and returns to it between two renders, and the next one brings the signal's option
- **THEN** the visitor's choice stays

#### Scenario: Groups, several lists and a block around the select
- **WHEN** the options of a bound select are in an `optgroup`, in rows that are groups, in two lists that exchange or gain the signal's option, or in rows of a block around the select
- **THEN** the select shows the signal's option

#### Scenario: Two options of the signal's value
- **WHEN** a render adds a second option of the signal's value beside the one shown, or two such options where none was
- **THEN** the shown one stays, else the first of them is shown

#### Scenario: An option takes another value
- **WHEN** a render moves the signal's value to another option, the signal changes to follow the option shown, or no option holds the value any more
- **THEN** the select shows the option that holds the signal's value, and without one what a page loaded now shows, the visitor having chosen nothing

#### Scenario: The written option takes another value around the select
- **WHEN** a select bound two-way or by `value` in a block around it shows the option the binding wrote, the signal having gone from `a` to `b`, or the option of `b` that arrived in its rows, and a render gives that option the value `c` in place
- **THEN** the select shows the server's option `a` and the signal holds `b` (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, cases `boundRenamed`, `oneWayRenamed`, `boundRenamedArrived`, `oneWayRenamedArrived`)

#### Scenario: An option chosen two-way takes another value
- **WHEN** the visitor chooses `b` in a two-way select, and a block around the select or inside it renders that option with the value `c` in place
- **THEN** the select shows the server's option `a` and the signal holds `b` (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, cases `boundRenamedChosen`, `boundRenamedChosenInside`)

#### Scenario: A one-way choice the signal takes up
- **WHEN** the visitor chooses `b` in a one-way select whose value is `a`, the signal is set to `b`, and a render then gives that option the value `c` in place
- **THEN** the select shows the server's option `a` and the signal holds `b` (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, case `oneWayRenamedCaughtUp`)

#### Scenario: A one-way choice the rows give the signal's value
- **WHEN** the visitor chooses `c` in a one-way select whose value `b` no option holds, a render gives that option the value `b` in place, and a later one the value `c` again
- **THEN** the select shows the server's option `a` and the signal holds `b` (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, case `oneWayRenamedTwice`)

#### Scenario: The signal's own option chosen again
- **WHEN** the visitor chooses `a` and then `b` again in a one-way select whose value is `b`, and a render gives the option of `b` the value `c` in place
- **THEN** the select shows the server's option `a` and the signal holds `b` (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, case `oneWayRenamedChosenAgain`)

#### Scenario: The signal's option chosen once it arrived
- **WHEN** the visitor chooses `c` in a one-way select whose value `b` no option holds, a render adds the option of `b`, the visitor chooses it, and a later render gives it the value `q` in place
- **THEN** the select shows the server's option `a` and the signal holds `b` (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, case `oneWayRenamedArrivedChosen`)

#### Scenario: A one-way choice takes another value
- **WHEN** the visitor chooses `b` in a one-way select whose value `zz` no option holds, so that the choice never showed it, and a render gives that option the value `c` in place
- **THEN** the choice stays and the select shows `c` (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, case `oneWayRenamedChosen`)

#### Scenario: The signal changes in the update that renders
- **WHEN** one update changes the signal and the options of a select bound two-way or by `value`, adding the new value's option or removing the old one, by rows, by the markup around them or by a block around the select, the visitor having chosen an option or not
- **THEN** the select shows the option of the signal's new value

#### Scenario: A form reset in the update
- **WHEN** one handler changes the rows of a select bound two-way and resets its form, after the visitor chose an option
- **THEN** the select shows what the reset set, and the signal follows it

#### Scenario: A value attribute without a binding
- **WHEN** a block inside a select with a plain `value` attribute renders again, adding the option of that value, an option above, or a marked one, the visitor having chosen an option or not
- **THEN** the select follows the rule for a select that no signal writes

#### Scenario: A block binds the select to a value no option holds
- **WHEN** a block that renders a `select` bound by `value` alone, its options rows or the block's own markup, renders again because the signal took a value no option holds, once or twice running, the select showing the signal's option or the visitor's choice
- **THEN** the select shows what the server's page shows for that value

#### Scenario: The same render adds, removes or marks options
- **WHEN** such a render, whose signal took a value no option holds, also adds an option above, removes one or marks one
- **THEN** the select shows what the server's page shows for the new options

#### Scenario: A value no option holds, the options unchanged
- **WHEN** the signal of a `select` bound two-way whose block renders its rows, or of a bound `select` with a block inside it, takes a value no option holds and the options stay as they were
- **THEN** the select shows what the server's page shows for that value

#### Scenario: A two-way select in a block whose rows change
- **WHEN** a block that renders a two-way bound `select` with rows renders again because the signal took a value no option holds, and the same render adds an option above, or replaces the last one
- **THEN** the select shows its first enabled option

#### Scenario: The value is held again
- **WHEN** no option of a bound `select` holds its signal's value, and that option arrives, with the value or after it, or the signal takes back a value an option holds
- **THEN** the select shows that option

#### Scenario: An option added to a select that shows none
- **WHEN** no option holds the value of a `select`'s signal, which keeps it, and a render adds an option above to its rows, the visitor having chosen an option meanwhile or not
- **THEN** the select shows the chosen option, else the added one

#### Scenario: The option of a kept value stays
- **WHEN** a render adds or reorders the option rows of a bound `select` whose signal keeps a value one of them holds
- **THEN** the select stays on the option of the value

#### Scenario: A render that binds the select no more
- **WHEN** a block renders the `select` again without its `value` binding, its
  option rows unchanged
- **THEN** the select keeps the option it showed
