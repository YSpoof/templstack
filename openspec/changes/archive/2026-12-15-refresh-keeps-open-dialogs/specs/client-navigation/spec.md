## MODIFIED Requirements

### Requirement: A refresh keeps the entry and the position
A refresh SHALL add no history entry, change neither the address nor the
scroll position, not ask the leave guard, and start no view transition. A
scroll position of the document's scrolling element that moved during the
swap SHALL be put back before `templstack:navigate` fires, at once, also
under `scroll-behavior: smooth`.

#### Scenario: No guard, no scroll
- **WHEN** a leave guard is true and the page is scrolled when `ui.RefreshPage()` runs
- **THEN** the visitor is not asked, `history.length` is unchanged and the page keeps its scroll position

#### Scenario: Focus in the page left
- **WHEN** the page is scrolled to 150, a field of the old page is focused, and the browser lays out the page while the swap removes the old body
- **THEN** `scrollY` is 150 when `templstack:navigate` fires and after

#### Scenario: Smooth scroll behavior
- **WHEN** the page's CSS sets `scroll-behavior: smooth` and the swap moved the scroll
- **THEN** the scroll is put back with `behavior: "instant"`, or with two numbers where the engine refuses that option, and `templstack:navigate` fires

### Requirement: What a refresh does not keep
A control without an `id` or without a binding, an optimistic value, state
set by handlers other than an open dialog or popover, and a deferred or lazy
shard not loaded when the refresh ends SHALL NOT be carried.

#### Scenario: Control without an id
- **WHEN** the visitor typed into a bound control without an id and the page is refreshed
- **THEN** the control shows the server's value

### Requirement: Focus after a refresh
Focus and selection SHALL return to the element with the same `id`, after
open dialogs are opened again, also when that element has the focus
already; an element without an `id` is not found again.

#### Scenario: Focused field
- **WHEN** the visitor's cursor is in a field with an id and the page is refreshed
- **THEN** the new field of that id is focused with the same selection

#### Scenario: Focused field without an id
- **WHEN** the focused control has no id and the page is refreshed
- **THEN** the focus does not move to its new counterpart

#### Scenario: Field in a reopened dialog
- **WHEN** the visitor selected text in a field with an id inside an open modal dialog with an id and the page is refreshed
- **THEN** the dialog is open and modal again, and the field has the focus, the text and the selection

## ADDED Requirements

### Requirement: Open dialogs and popovers after a refresh
At the swap a refresh SHALL note each open `<dialog>`, modal or not, and each
shown popover whose non-empty `id` no other element has. After the new page
is bound, it SHALL open the new page's only element with that `id` and the
same tag the same way (`showModal`, `show`, `showPopover`), in document
order; a refused call SHALL leave it closed.

#### Scenario: Modal dialog kept
- **WHEN** a modal dialog with a unique id is open and the page is refreshed
- **THEN** the new page's dialog with that id matches `:modal`

#### Scenario: Popover and non-modal dialog kept
- **WHEN** a popover and a dialog opened with `show()` are shown, each with a unique id, and the page is refreshed
- **THEN** the new popover matches `:popover-open` and the new dialog is open, not modal

#### Scenario: Not found again
- **WHEN** an open dialog has no id, or its id repeats, or the new page lacks the id, gives it to another tag, or drops the popover attribute
- **THEN** nothing is opened for it and the refresh goes on

### Requirement: Dialogs not rendered or kept
A dialog or popover the new page does not render (under a hidden element,
or in a closed `<details>`) SHALL stay closed. A kept modal dialog that is
open but no longer modal after the swap SHALL be made modal again.

#### Scenario: Not rendered
- **WHEN** a modal dialog was open and the new page renders the dialog of its id under a `hidden` element or in a closed `<details>`
- **THEN** the dialog stays closed and the page is not inert

#### Scenario: Kept modal dialog moved without moveBefore
- **WHEN** a modal dialog inside a `Keep()` element is open, and the browser moves the kept element by removing and inserting it
- **THEN** after the refresh the same dialog matches `:modal`

### Requirement: A dialog the new page opened
An element the new page's own code opened, in an `on.Mount` handler or an
effect, SHALL be left as that code left it.

#### Scenario: Opened by a mount handler
- **WHEN** the new page's mount handler opens the dialog that was modal on the old page
- **THEN** the dialog is opened once, as the handler opened it

### Requirement: The state at the swap decides
A dialog or popover closed when the refresh's page is swapped in SHALL end
closed. A handler's code that follows the call whose answer asks for the
refresh runs before that swap.

#### Scenario: Save and close
- **WHEN** a handler runs `save.Call(x); dialog.Close()` and `save` calls `cx.RefreshPage()`
- **THEN** the dialog is closed before the swap and closed after it

#### Scenario: Form in a dialog that stays
- **WHEN** a form inside an open modal dialog is submitted in place and its function calls `cx.Stay()` and `cx.RefreshPage()`
- **THEN** the dialog is open and modal again after the refresh

#### Scenario: Closed by the answer's event
- **WHEN** that function also calls `cx.Emit("note:saved")` and the page closes the dialog in a handler of `note:saved`
- **THEN** the handler runs before the swap and the dialog is closed after it

### Requirement: Only a refresh opens dialogs again
A navigation in place SHALL NOT open the dialogs or popovers of the page it
leaves. An unbound `<details>` SHALL NOT be carried.

#### Scenario: Navigation with an open dialog
- **WHEN** a dialog is open and a link to another page is followed in place
- **THEN** no dialog of the destination is opened by the runtime
