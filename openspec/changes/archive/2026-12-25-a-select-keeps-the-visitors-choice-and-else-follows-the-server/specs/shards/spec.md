## MODIFIED Requirements

### Requirement: Form controls keep their live state
An update SHALL NOT write the live state of a form control (`value`,
`checked`, `selected`, the selection), but for the one case of a `select`
that "A select keeps the visitor's choice, else follows the server" names. It
SHALL write their default attributes and a `textarea`'s text, so a text field,
checkbox or radio the visitor changed keeps its live state and one the visitor
did not change shows the new default; what a `select` shows is what that
requirement says. A bound control SHALL follow its signal as its new binding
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

#### Scenario: Server resets a bound field
- **WHEN** the response renders a bound draft field empty for a scope signal the visitor did not change during the request
- **THEN** the signal and the field are empty

#### Scenario: A changed select and a new default
- **WHEN** the visitor chose an option of an unbound single `select` and the response newly marks another, never chosen, `selected`, the last marked one
- **THEN** the marked option is shown, where a changed text field would keep what the visitor typed

## ADDED Requirements

### Requirement: A select keeps the visitor's choice, else follows the server
An update SHALL keep the option the visitor chose in an unbound `select` while
the response still has it, also when options are added, moved or disabled
around it or it is itself disabled, in an `optgroup` too. An option is the
same one as "Keys match list items" says, among the children of the same
`select` or `optgroup`; options without a key, or with a repeated one, SHALL
match by position, so the choice stays at its position. An option the update
adds SHALL NOT arrive selected unless it carries `selected`.

In a single `select`, the last option marked `selected`, when it newly carries
the mark, added or already there, SHALL be selected in place of the visitor's
choice, unless the visitor had chosen that option before. In a `multiple`
select every newly marked option SHALL be added to the chosen ones. A `select`
thus differs from a text field in this one point.

A `select` that no signal writes and the visitor never changed, and a single
one whose chosen option the response removed, SHALL show what a page loaded
now shows: the last option marked `selected` (every one with `multiple`), else the
first enabled one, or none with `multiple` or a `size` above 1. Where the
option so marked is one the visitor had chosen before the removed one, the
update SHALL select it, the one live state it writes. A `select` that is new
in the response SHALL arrive as parsed.

A signal writes a `select` with a two-way binding or a reactive `value`
(capability `client-reactivity`, requirements "Select binding" and "Initial
content of text areas and selects"). When a block or a shard inside such a
`select` renders again, the `select` SHALL stay on the option it shows while
that option remains. Such a `select` that a shard's response holds is bound
anew and follows its signal.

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
- **WHEN** the visitor chose an option of a single select and a response adds an option with `selected`, or writes `selected` on another, moving the mark perhaps, in this answer or a later one, the option then being the last marked
- **THEN** that option is shown

#### Scenario: Several newly marked options
- **WHEN** the response newly marks two options of a single select, added or already there
- **THEN** the last of them is shown

#### Scenario: A mark on an option chosen before, or not new
- **WHEN** the response marks an option the visitor had chosen before choosing another, or keeps the mark an option had, also while it moves or options are added
- **THEN** the choice stays

#### Scenario: Marks change around the choice
- **WHEN** the response removes the mark of a later option, or marks the chosen option or one above the marked one, the visitor having chosen the option shown
- **THEN** the choice stays

#### Scenario: Multiple select
- **WHEN** the visitor chose options of a `multiple` select and the response adds options, newly marks one, or removes a chosen one
- **THEN** the choices still there stay chosen, the newly marked one is chosen too, an added unmarked one is not, and an option the visitor had deselected that was marked before stays deselected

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
- **WHEN** a block inside a bound select whose signal no option holds renders again with an option added above
- **THEN** the select stays on the option it showed

#### Scenario: A block inside an unbound select
- **WHEN** a block inside an untouched select that no signal writes renders again with an unmarked option added above
- **THEN** the select shows the new first option

#### Scenario: A bound select in a shard's response
- **WHEN** a shard renders again a bound select with an option added above the one its signal marks
- **THEN** it shows the signal's option
