## MODIFIED Requirements

### Requirement: Form controls keep their live state
An update SHALL NOT write the live state of a form control (`value`,
`checked`, `selected`, the selection), but for the `selected` of options and
the `checked` of radio buttons in the cases that "A select keeps the visitor's
choice, else follows the server" and "A group of radio buttons keeps the
visitor's pick, else follows the server" name. It SHALL write their default
attributes and a `textarea`'s text, so a text field, checkbox, radio button or
select the visitor changed keeps what the visitor did and one the visitor did
not change shows the new default. For a group of radio buttons and a single
`select` that holds for the whole group, whatever other radio button or option
the answer marks; what they and a `multiple` select show is what those
requirements say. A bound control SHALL follow its signal as its new binding
does.

#### Scenario: Search field inside its results
- **WHEN** a text field bound to the shard's `query` argument sits inside that shard and the visitor types `gol` with the caret after `o` of `go|l` while the shard renders again
- **THEN** the field is the same element, keeps focus, holds the visitor's text, and the caret stays where it was

#### Scenario: Changed unbound field
- **WHEN** the visitor typed `milk` in an unbound field and the response renders it with `value=""`
- **THEN** the field still shows `milk`

#### Scenario: Untouched unbound field
- **WHEN** the visitor never changed an unbound field and the response renders it with `value="7"`
- **THEN** the field shows `7`

#### Scenario: A changed checkbox and a new default
- **WHEN** the visitor checked or unchecked an unbound checkbox and later
  responses add, keep or remove its `checked`
- **THEN** it stays as the visitor left it

#### Scenario: Server resets a bound field
- **WHEN** the response renders a bound draft field empty for a scope signal the visitor did not change during the request
- **THEN** the signal and the field are empty

#### Scenario: A changed select and a new default
- **WHEN** the visitor chose an option of an unbound single `select` and the
  response newly marks another, never chosen, `selected`, the last marked one
- **THEN** the option the visitor chose is still shown, as a changed text
  field keeps what the visitor typed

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
is shown. While no option holds the value, it SHALL stay on the option it
shows while that remains, else show what a page loaded now shows. But when a
block that renders a `select` bound with `value={ … }` alone renders again
because its signal took a value no option holds, the `select` SHALL show none,
whether its options are the rows of a `for` or the block's own markup, also
when the visitor had chosen an option or the same render adds, removes or
marks options. In a `select` with a reactive `value` alone, another option the
visitor chose SHALL stay while it remains and the signal does not change, also
when the signal's option arrives; an option that a render left showing because
no option held the value is not the visitor's choice. One gap is accepted: a
visitor who leaves that option and returns to it between two renders is taken
for no choice, and the signal's option is shown when it arrives. In a `select`
bound two-way, another option than the signal's that it showed while an option
held the value, and that no binding has written over since, as after a form's
reset, which the binding reads later, SHALL stay while it remains. The update
SHALL leave the signal its value. Such a `select` that a shard's response
holds is bound anew and follows its signal. A `value` attribute alone, which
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
- **WHEN** a block inside a select bound two-way or by a reactive `value`, whose signal no option holds, renders again with an option added above
- **THEN** a `select` bound two-way stays on the option it showed, and one with a reactive `value` alone, which shows none from the page's start, shows the first enabled option

#### Scenario: A block inside an unbound select
- **WHEN** a block inside an untouched select that no signal writes renders again with an unmarked option added above
- **THEN** the select shows the new first option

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
- **THEN** the select shows the signal's option, the accepted gap

#### Scenario: Groups, several lists and a block around the select
- **WHEN** the options of a bound select are in an `optgroup`, in rows that are groups, in two lists that exchange or gain the signal's option, or in rows of a block around the select
- **THEN** the select shows the signal's option

#### Scenario: Two options of the signal's value
- **WHEN** a render adds a second option of the signal's value beside the one shown, or two such options where none was
- **THEN** the shown one stays, else the first of them is shown

#### Scenario: An option takes another value
- **WHEN** a render moves the signal's value to another option, the signal changes to follow the option shown, or no option holds the value any more
- **THEN** the select shows the option that holds the signal's value, and without one stays on the option it showed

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
- **WHEN** a block that renders a `select` bound by `value` alone, its options
  rows or the block's own markup, renders again because the signal took a
  value no option holds, once or twice running, the select showing the
  signal's option, the visitor's choice or none, or a choice made while it
  showed none
- **THEN** the select shows none

#### Scenario: The same render adds, removes or marks options
- **WHEN** such a render, whose signal took a value no option holds, also adds
  an option above, removes one or marks one
- **THEN** the select shows none

#### Scenario: A value no option holds, the options unchanged
- **WHEN** the signal of a `select` bound two-way whose block renders its
  rows, or of a bound `select` with a block inside it, takes a value no option
  holds and the options stay as they were
- **THEN** the select shows none

#### Scenario: A two-way select in a block whose rows change
- **WHEN** a block that renders a two-way bound `select` with rows renders
  again because the signal took a value no option holds, and the same render
  adds an option above, or replaces the last one
- **THEN** the select shows its first option

#### Scenario: The value is held again
- **WHEN** a bound `select` shows none and the option of its signal's value
  arrives, with the value or after it, or the signal takes back a value an
  option holds
- **THEN** the select shows that option

#### Scenario: An option added to a select that shows none
- **WHEN** a `select` shows none, its signal keeps the value and a render adds
  an option above to its rows, the visitor having chosen an option meanwhile
  or not
- **THEN** the select shows the chosen option, else the added one

#### Scenario: The option of a kept value stays
- **WHEN** a render adds or reorders the option rows of a bound `select` whose
  signal keeps its value, also a two-way one whose signal no option held from
  the start
- **THEN** the select stays on the option of the value, or on the one it
  showed from the start

#### Scenario: A render that binds the select no more
- **WHEN** a block renders the `select` again without its `value` binding, its
  option rows unchanged
- **THEN** the select keeps the option it showed

### Requirement: A select keeps its choice when a block renders its option rows again
When a block renders again, one by one, the rows that are a `select`'s options
(capability `reactive-structure`, "Rows rendered again alone"), with rows
added, removed, moved or replaced, in an `optgroup`, of several loops of one
`select`, the block inside the `select` or around it, the `select` SHALL show
what "A select keeps the visitor's choice, else follows the server" says of a
response with the same options, once every loop has its rows. The visitor's
choice SHALL stay while its option remains, whatever other option the rows
mark `selected`, newly or not. A single `select` that no signal writes, never
changed or with its chosen option removed, by the rows or by the markup around
them, SHALL show what a page loaded now shows: the last option marked
`selected`, else the first enabled one, or none with a `size` above 1. A
`multiple` select SHALL keep the choices still there. Rows without a key match
by position, so the choice stays at its position. The options SHALL end with
the attributes the render writes. A `select` a signal writes shows what that
requirement says of it.

#### Scenario: Rows around the choice
- **WHEN** the visitor chose an option and the rows are added before or after it, reversed, others removed, or the chosen one disabled, in a drop-down or a list box, in an `optgroup`, or with the block around the select
- **THEN** the choice stays

#### Scenario: Nothing chosen
- **WHEN** the visitor never changed a single select and the rows are added, reordered, removed or all removed and others added, `optgroup` rows or rows of two loops among them
- **THEN** it shows the first enabled option, as a page loaded now does

#### Scenario: Nothing chosen, with marks
- **WHEN** the visitor never changed a single select and the rows keep, move or remove its `selected`, or mark an option above the marked one
- **THEN** it shows the last marked option, and without a mark the first enabled one

#### Scenario: List box and multiple select never changed
- **WHEN** the visitor never changed a select with a `size` above 1 or a `multiple` one without marks, and a row is added
- **THEN** it shows no option

#### Scenario: The chosen row removed
- **WHEN** the rows drop the chosen option of a single select, alone, with its `optgroup` or with all others, and perhaps add or reorder rows, in one render or with a row added by the next
- **THEN** it shows what a page loaded now shows: the marked option, also one of a later loop, else the first enabled one, or none with a `size` above 1

#### Scenario: Removed after other options were chosen
- **WHEN** the visitor had chosen the marked option, the first one or another before the chosen one, and the rows drop the chosen one
- **THEN** the marked option is shown, and without a mark the first enabled one

#### Scenario: A choice made after the chosen row was removed
- **WHEN** the rows drop the chosen option, the visitor then chooses another
  and back to the one shown, and a later render marks another
- **THEN** the option the visitor chose last stays

#### Scenario: The chosen option outside the rows removed
- **WHEN** the visitor chose an option the block writes outside its rows, after having chosen a row, and the block renders again without it
- **THEN** it shows the marked row, else the first enabled option

#### Scenario: A row marked selected
- **WHEN** the visitor chose an option and the rows add a marked option, mark
  another one already there, one chosen before among them, keep the mark an
  option had, or mark two
- **THEN** the chosen option stays

#### Scenario: Multiple select
- **WHEN** the visitor chose options of a `multiple` select and the rows are reordered and added to, or a chosen one is removed
- **THEN** the choices still there stay chosen, and a marked option the visitor had deselected stays deselected

#### Scenario: Rows without a key
- **WHEN** the visitor chose the second option and a row is added at the top of rows without a key
- **THEN** the second option is chosen, now showing another value

## ADDED Requirements

### Requirement: A group of radio buttons keeps the visitor's pick, else follows the server
The radio buttons of one name and one form owner in the document, also across
shards, are one group. After a shard's update or a block's render, a group
SHALL show the radio button the visitor picked while it is still there,
whatever other one the answer marks `checked`, newly or not, added or already
there, and also when the picked one loses its mark. What the answer marks in
another form's group of the same name SHALL change nothing in it. A pick
counts from the visitor's click on a radio button, also on the one that shows
already, so a render that the pick's own handler causes keeps it.

A group the visitor never changed, or whose picked radio button the answer
removed, SHALL show what a page loaded now shows, the last marked radio
button, else none, and SHALL follow later answers. A group that a script
emptied while one of its radio buttons was marked SHALL stay empty while that
mark is the last. A group with a radio button whose `checked` a signal writes,
one way or two ways, SHALL be left to the signal.

A radio button or an option that a script checked or selected counts as the
visitor's choice, since the browser does not tell the two apart.

This is checked in Chrome. In a browser that does not track a changed state
for each radio button, a marked one that an answer adds as it drops the pick
may then count as the visitor's.

#### Scenario: A mark elsewhere
- **WHEN** the visitor picked a radio button and responses newly mark another,
  move the mark from a third, add a marked radio button, mark one the visitor
  picked before, or remove every mark and return one
- **THEN** the picked radio button stays checked

#### Scenario: Rows of a block
- **WHEN** the radio buttons are the rows of a block, the visitor picked one,
  and renders mark another, add a marked row or reorder the rows
- **THEN** the picked radio button stays checked

#### Scenario: The mark returns to the picked one
- **WHEN** the visitor picked the page's marked radio button again after
  picking another, and the response moves the mark
- **THEN** the picked radio button stays checked

#### Scenario: Never changed
- **WHEN** the visitor never changed a group and responses move its mark, move
  it back, add one where none was or remove it, also in rows of a block
- **THEN** the group shows the marked radio button, or none

#### Scenario: The picked radio button removed
- **WHEN** the response removes the picked radio button, marking another,
  keeping the mark or marking none, and later responses move or remove the
  mark
- **THEN** the group shows what each response loaded as a page shows, a radio
  button picked earlier among them

#### Scenario: A radio button the answer showed is picked
- **WHEN** a response had the group show the marked radio button after the
  pick was removed, the visitor picks another and then that one again, and a
  later response removes its mark
- **THEN** it stays checked

#### Scenario: A pick that renders
- **WHEN** a click on a radio button renders its block again, the render
  marking another, the clicked one being checked already or not, shown by an
  earlier answer
- **THEN** it stays checked

#### Scenario: Two forms and none
- **WHEN** radio buttons of one name are in a form and outside any, the
  visitor picked one in each or in one, and the response marks others
- **THEN** each group keeps its pick, and an untouched one follows the answer

#### Scenario: Another form marks the same value
- **WHEN** the visitor picked the marked radio button of one form again, and
  the response removes its mark while a second form, there before or new,
  marks the same value
- **THEN** the first form's group stays as picked and the second shows its
  mark

#### Scenario: One group in two shards
- **WHEN** radio buttons of one name stand in two shards, the visitor picked
  one of them, and one shard renders again marking or removing others
- **THEN** the pick stays while it is there, in either shard, and once it is
  gone the group shows the last marked radio button of the document, which an
  untouched group shows too

#### Scenario: A one-way signal
- **WHEN** a signal writes `checked` one way on the radio buttons of a group,
  the visitor picked another one or none, and the shard renders again marking
  another
- **THEN** the group shows the signal's radio button

#### Scenario: A two-way binding
- **WHEN** the radio buttons of a block are bound two ways, the visitor picked
  one or none, and renders mark others or add a marked row
- **THEN** the group shows the signal's radio button

#### Scenario: A script emptied the group
- **WHEN** a script unchecked the marked radio button and a response keeps the
  mark, and a later one moves it
- **THEN** the group stays empty, and then shows the newly marked one

#### Scenario: A pick made with the arrow keys
- **WHEN** the answers had a radio button shown, the visitor leaves it and
  comes back with the arrow keys, and the next answer marks another, beside an
  identical group the visitor did not touch
- **THEN** the picked radio button stays checked, and the untouched group
  shows the newly marked one
