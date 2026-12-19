## MODIFIED Requirements

### Requirement: Open dialogs and popovers after a refresh
At the swap a refresh SHALL note each open `<dialog>`, modal or not, and each
shown popover whose non-empty `id` no other element has. After the new page
is bound, it SHALL open the new page's only element with that `id` and the
same tag the same way (`showModal`, `show`, `showPopover`), in document
order; a refused call SHALL leave it closed. It SHALL NOT open one the new
render carries `hidden` (its state was reset: open, it would sit in the top
layer with nothing on screen), nor one the new page's own code opened.

#### Scenario: Modal dialog kept
- **WHEN** a modal dialog with a unique id is open and the page is refreshed
- **THEN** the new page's dialog with that id matches `:modal`

#### Scenario: Popover and non-modal dialog kept
- **WHEN** a popover and a dialog opened with `show()` are shown, each with a unique id, and the page is refreshed
- **THEN** the new popover matches `:popover-open` and the new dialog is open, not modal

#### Scenario: Not found again
- **WHEN** an open dialog has no id, or its id repeats, or the new page lacks the id, gives it to another tag, or drops the popover attribute
- **THEN** nothing is opened for it and the refresh goes on

#### Scenario: Rendered hidden
- **WHEN** a popover and a modal dialog are open and the new page renders both with `hidden`, a third popover without it, and opens a fourth itself
- **THEN** the hidden popover and dialog stay closed, the third opens again and the fourth stays open as the page opened it (`browser` `carryView.test.mjs`, "a dialog or popover whose new render is hidden is not opened again"; in Chrome `browser/e2e` `refreshhidden_e2e_test.go`)
