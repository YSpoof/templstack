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
does. After a shard's update or a block's render, a group of which a signal writes
any radio button's `checked` (`checked?={ … }`, `BindGroup`) SHALL show the
radio button the signal has checked, not the visitor's earlier pick; the pick
SHALL stay only where no signal says otherwise. This holds also where
the rows of the group are kept and no binding of it runs again.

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

### Requirement: A group of radio buttons keeps the visitor's pick, else follows the server
The radio buttons of one name and one form owner in the document, also across
shards, are one group. After a shard's update or a block's render, a group
that no signal writes SHALL show the radio button the visitor picked while it
is still there, whatever other one the answer marks `checked`, newly or not,
added or already there, and also when the picked one loses its mark. What the
answer marks in another form's group of the same name SHALL change nothing in
it. A pick counts from the visitor's click on a radio button, also on the one
that shows already, so a render that the pick's own handler causes keeps it.

A group that no signal writes and that the visitor never changed, or whose
picked radio button the answer removed, SHALL show what a page loaded now
shows, the last marked radio button, else none, and SHALL follow later
answers. One that a script emptied while one of its radio buttons was marked
SHALL stay empty while that mark is the last.

After a shard's update or a block's render, a group of which a signal writes
any radio button's `checked` (`checked?={ … }`, `BindGroup`) SHALL show the
radio button the signal has checked, not the visitor's earlier pick; the pick
SHALL stay only where no signal says otherwise. This holds
wherever in its block the group stands, in one row of a list, as rows of its
own, in the markup around the rows or in the iterations of a `for` of several
elements each, which are no rows, and whichever of them the render changes,
also where the rows of its radio buttons are kept and their bindings do not
run again, and where the signal changed in an earlier update.

A signal writes a radio button or a `select` only when it has `Bind` or
`BindGroup`, or when the expression in `checked?={ … }` or `value={ … }` itself
reads state. A control whose expression reads a local or a row's value is
written by the block's markup: its group is unbound and SHALL keep the
visitor's pick when the data marks another radio button.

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

#### Scenario: A signal moves off the pick in a block
- **WHEN** a signal writes `checked`, one way or two ways, on the radio
  buttons `a` and `b` of a block, the visitor picked `b`, and the signal is
  set to `a` in the update that renders the block with other text beside the
  group, and later to `b` in another
- **THEN** the group shows `a`, and then `b`

#### Scenario: The rows of the bound group are kept
- **WHEN** the visitor picked `b` of such a group, and the signal is set to
  `a`, and later to `b`, in updates that render the block changing another
  row only, or the row of one of its radio buttons only
- **THEN** the group shows `a`, and then `b`

#### Scenario: Rows change after the signal did
- **WHEN** the visitor picked `b` of such a group, the signal is set to `a`
  in an update that changes no row, and a later render changes the rows and
  leaves the signal
- **THEN** the group shows `a` after both, and `b` once the signal is set to
  `b` in a later update

#### Scenario: The data shows the pick, then another answer
- **WHEN** a one-way `checked` follows the signal while it is set and else the
  data, the visitor picked `b`, and renders bring data that shows `b` as the
  signal is emptied, in the same update or a later one, and then data that
  shows `a`
- **THEN** the group shows `b` while the data does, then `a`, and follows the
  data from then on

#### Scenario: One radio button of the group bound
- **WHEN** a signal writes `checked` on `a` alone, the visitor picked `b`,
  renders whose data marks `b` leave `a` unchecked, and a later one has the
  signal check `a`
- **THEN** `b` stays checked until that one, and then the group shows `a`

#### Scenario: The signal has no radio button checked
- **WHEN** the visitor picked `b` of a group bound one way or two ways, in a
  row or in the block's markup around the rows, the block renders with the
  pick, and the signal is then set to the empty string, which no radio button
  has, the data showing none either
- **THEN** no radio button is checked

#### Scenario: A loop that is no list of rows
- **WHEN** the radio buttons of a bound group stand in the iterations of a
  `for` of several elements each, the visitor picked `b`, and the signal and
  the data change as in the scenarios above
- **THEN** the group shows what it shows in a row: the signal's radio button,
  or none

#### Scenario: A loop whose expression reads no state
- **WHEN** a `for` of several elements each writes `checked` from a local, the
  visitor picked `b`, and renders mark none and then `a` again
- **THEN** `b` stays checked

#### Scenario: No signal writes the group of a block
- **WHEN** no signal writes a group of a block, the visitor picked `b`, and
  renders change the text beside it, removing the mark of `a` and returning it
- **THEN** `b` stays checked
