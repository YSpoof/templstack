## MODIFIED Requirements

### Requirement: What a render after a write keeps
A render after a write SHALL keep, in a page that takes what was entered (last
paragraph), what a link that changes the key keeps: URL
state, what was typed into it since included, stored values, the `State`s that
navigation keeps with the fields bound to them, and the open dialogs and
popovers; it SHALL keep the scroll. No field value SHALL be carried by `id`. A focused field bound with `Lazy` or
`Debounce` that the render replaces SHALL make its waiting write first.

The focused field SHALL be found again by its `id`; else by what it is bound to,
a key of URL state or a signal of one identity; else by its `name` in its form;
else by the handlers its template gives it; each only where it is the one field
of its kind (tag, type, a radio button's value) that answers, before and after.
It SHALL keep its selection, and a bound number field the text it showed while
its signal has the value it had; a number or email field, which tells no caret,
gets it at its end. After typed text, and after a script's move, a field without
a binding that has the focus and was edited, or that wrote the key, SHALL keep
its text.

A move SHALL restore no snapshot: the next page starts from what it renders, and
the entry's record becomes that page's. After typed text a snapshot SHALL be
kept only where the next page renders it with the value this page was rendered
with; otherwise one that was not edited takes the new value, and an edited one
SHALL hold the render back unless the next page renders it with exactly the value
entered. A refresh of the page (`cx.RefreshPage`, `ui.RefreshPage`) SHALL keep
its own rules: it carries fields by `id`, finds the focus by `id` alone and waits
for nothing that the render after a write waits for.

A page takes what was entered on the page it replaces by the rule of a refresh
(capability `client-navigation`, "What a refresh keeps"): both of the same
visitor tag, or the page replaced naming no visitor; `?` is a visitor of its
own, and a page whose tag cannot be read takes nothing. Everything above is for
such a page. A render into any other page, another visitor's, SHALL keep the
address, which holds the written key, and the scroll position alone, and SHALL
show what the server renders for the address, with stored values as the storage
holds them. It SHALL NOT keep what was typed since the write, a value of URL
state that the address does not hold, the text of a field that is not bound, an
edited snapshot, an open dialog or popover, or the focus; no waiting write of a
field is made for it, and a move written on the page left and not yet started is
dropped with that page. Where such a page would lose something entered that no
address or storage holds (requirement "Typed text is rendered behind the field it
was typed into"), a render of typed text and a script's move SHALL leave the page
on screen; a visitor's move SHALL show the page and discard it.

#### Scenario: A number typed across a render
- **WHEN** the visitor types `1.0`, `1.00`, nothing or `007` into a number field while a render is under way, and in Chrome also `1.` and `-`
- **THEN** the field shows that text after the render, with the focus, and the next key goes at its end (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a float typed as "1.0" during a render shows that text after it` and the other texts of both types and drivers; `internal/browsercases` `TestNumberTypedAcrossARender`, build tag `e2e`)

#### Scenario: The caret of a new number field
- **WHEN** a focused number field is replaced by a new one and the next key is typed
- **THEN** the character lands at the end (`examples/page_modes` `TestCaretOfAReplacedNumberField`, build tag `e2e`)

#### Scenario: The focus without an id
- **WHEN** the focused field has no id and is bound to a signal, or has a name that is the only one in its form
- **THEN** the new field has the focus (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a field without an id gets the focus back by what it is bound to`, `history: a field without an id gets the focus back by its name in its form`, and `api: ...`)

#### Scenario: A kept State's field
- **WHEN** the visitor typed into a field without an id of a `State` that is kept, while the render was under way
- **THEN** the render is made and the field holds the text (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a kept State's field without an id keeps its value and holds nothing back`, and `api: ...`)

#### Scenario: A search box found by its handlers
- **WHEN** a box without a binding, an id or a name, whose handler sets the key, is typed into while its render is under way, beside a kept draft
- **THEN** the new box holds the whole text with the focus and caret, the draft stays, and the rest is rendered next (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a search box whose on.Input handler sets the key renders the page and keeps its text`, and `api: ...`)

#### Scenario: A refresh is as it was
- **WHEN** a field without an id has the focus and a composition is under way, and `ui.RefreshPage()` runs
- **THEN** the refresh does not wait and the focus does not move to the new field (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a refresh waits for no composition and finds the focus by id alone`, and `api: ...`)

#### Scenario: A search box in Chrome
- **WHEN** a visitor types into a box without a binding, an id or a name, whose `on.Input` handler sets the key, beside another edited field
- **THEN** the page is rendered as they type, the box keeps its text, focus and caret, and the other field its text (`internal/browsercases` `TestSearchBoxWithAHandler`, build tag `e2e`)

#### Scenario: A move and a snapshot
- **WHEN** a move of the visitor's or a script's changes the record of a page whose snapshot is seeded from it
- **THEN** the next record's body shows, and Save writes it (`browser/test/urlState.renderWriteSnapshot.test.mjs`: `history: the visitor's move shows the next record's body, which Save then writes`, `history: a script's move shows the next record's body, which Save then writes`, and `api: ...`)

#### Scenario: An edited snapshot and a move
- **WHEN** the body was edited and a click sets the key, accepted or declined
- **THEN** accepted, the edit is discarded as by a link; declined, it stays with its record (`browser/test/urlState.renderWriteSnapshot.test.mjs`: `history: the visitor's move discards an edited body, as a link; asked where a guard is true`, `history: declined, the edited body stays with its record`, and `api: ...`)

#### Scenario: An edited snapshot and a script
- **WHEN** the body is edited before a timer sets the key, or while its page is asked for
- **THEN** the move is dropped, said in development, and the edit stays (`browser/test/urlState.renderWriteSnapshot.test.mjs`: `history: a script's move is dropped for an edited body, and says so`, `history: a body edited while a script's move is on its way drops the move`, and `api: ...`)

#### Scenario: The entry's record after a move
- **WHEN** a record is edited, left and come back to, then moved, left and come back to, and moved back
- **THEN** the record is that of the page shown, never of the one the entry had (`browser/test/urlState.renderWriteSnapshot.test.mjs`: `history: after a move the entry's record is the next page's, also back over it and over an older one`, and `api: ...`)

#### Scenario: Typed text and a snapshot
- **WHEN** typed text renders a page that renders the snapshot with the same value, and with another one, unedited, edited, and edited as the next page has it
- **THEN** the first keeps the edit; unedited takes the new value; edited holds the render back until it is as it was; an edit the next page renders holds nothing back (`browser/test/urlState.renderWriteSnapshot.test.mjs`: `history: typed text keeps an edited body of the same record`, `history: typed text that names another body shows that body where it was not edited`, `history: typed text that names another body is held back by an edited one`, `history: an edited body the next page renders, saved meanwhile, holds nothing back`, and `api: ...`)

#### Scenario: A view's snapshot
- **WHEN** typed text renders a page by its view, whose snapshot is seeded with another value or the same one
- **THEN** the same rules hold (`browser/test/urlState.renderWriteView.test.mjs`: `a snapshot of a view rendered with another value, takes it when not edited`, `a snapshot of a view rendered with another value, holds the render back when edited`, `a snapshot of a view rendered with the same value, stays when edited`)

#### Scenario: A snapshot field kept
- **WHEN** a field bound to a snapshot the next page renders alike holds typed text and another key is typed
- **THEN** the new field holds it (`browser/test/urlState.renderWriteLive.test.mjs`: `history: a snapshot of the page keeps its value`, and `api: ...`)

#### Scenario: Snapshots in Chrome
- **WHEN** a page with a snapshot seeded per record is moved by a button, edited or not, typed into, and ticked by a timer
- **THEN** Next shows the next body, typed text keeps the edited one, and the timer is dropped (`internal/browsercases` `TestSnapshotOfEachRecord`, build tag `e2e`)

#### Scenario: Digits waiting in a Lazy box
- **WHEN** digits are typed into a `Lazy` number box while the next record is on its way, or before a refresh
- **THEN** the next record's box shows its own number and no key gets the digits (`browser/test/urlState.renderWriteTried.test.mjs`: `history: a number typed into a Lazy box while the next record is on its way is not that record's`, `history: a refresh while digits wait in a Lazy box carries them into no key`, and `api: ...`)

#### Scenario: A Lazy box of the layout
- **WHEN** a move is under way and digits are typed into a `Lazy` number box of the layout
- **THEN** the box stays with them and its `change` is a move of its own (`browser/test/urlState.renderWriteTried.test.mjs`: `history: a Lazy number box of the layout stays, with what is typed, whose change is a move of its own`, and `api: ...`)

#### Scenario: A focused Lazy field
- **WHEN** a focused `Lazy` field bound to `q` holds typed text and the render of another key replaces it
- **THEN** it writes first: `q` has the text, the new field holds it with the focus, and `q` is written and rendered next (`browser/test/urlState.renderWriteControls.test.mjs`: `history: a focused Lazy field makes its write before another key's render takes it away`, and `api: ...`)

#### Scenario: Dialogs, popovers and the scroll
- **WHEN** a dialog is open, a popover shown and the page scrolled, and typed text or a move renders the page
- **THEN** the new dialog is modal, the popover shown and the scroll as it was (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: an open dialog, a shown popover and the scroll are kept over the render of typed text`, `history: an open dialog, a shown popover and the scroll are kept over the render of a move`, and `api: ...`)

#### Scenario: The same visitor's page
- **WHEN** typed text renders the page, more is typed, another URL key is set, a dialog and a popover are opened while it is asked for, and the answer is of the same visitor tag, of no tag on both sides, or of a visitor where the page replaced named none
- **THEN** both keys keep their newer values, the dialog and the popover are open, the box has the focus and the scroll is kept (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: typed text, from a page of alice to one of alice: what ran ahead, is open and focused stays`, `history: typed text, from a page of null to one of null: what ran ahead, is open and focused stays`, `history: typed text, from a page of null to one of alice: what ran ahead, is open and focused stays`, and `api: ...`)

#### Scenario: Another visitor's page
- **WHEN** the same is done and the answer is of another visitor's tag, or names no visitor after one that did
- **THEN** the page shows the written address, the box holds the written text, the other key its rendered value, no dialog or popover is open, the box has no focus, the scroll is kept and nothing typed since is written later (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: typed text, from a page of alice to one of bob: what ran ahead, is open and focused goes`, `history: typed text, from a page of alice to one of null: what ran ahead, is open and focused goes`, and `api: ...`)

#### Scenario: A field without a binding that wrote the key
- **WHEN** a search box without a binding, whose handler sets the key, is typed into again while its render is under way and the answer is another visitor's page
- **THEN** the new box holds what the server renders, without the focus (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: a search box without a binding shows what another visitor's page renders`, and `api: ...`)

#### Scenario: A Lazy box and another visitor's page
- **WHEN** a move is under way, text is typed into a `Lazy` box of another render key and the answer is another visitor's page
- **THEN** the box and its key show what the server renders and no address gets the text (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: what a Lazy box holds back is written into no address of another visitor's page`, and `api: ...`)

#### Scenario: A visitor's move shown as another visitor's page
- **WHEN** a visitor's move is under way, a dialog and a popover are opened and text is typed, and the answer is another visitor's page
- **THEN** the page is shown with none of it, the scroll kept, and nothing more is requested (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: a visitor's move shown as another visitor's page takes nothing along`, and `api: ...`)

#### Scenario: A move written as the page is shown
- **WHEN** a key is set as the answer of typed text is parsed, the answer being of the same visitor, or of another
- **THEN** for the same visitor the move is made, and for another it is dropped with the page it was written on (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: a move written as a page of alice is shown is made`, `history: a move written as a page of bob is shown is dropped`, and `api: ...`)

### Requirement: Typed text is rendered behind the field it was typed into
Typed text SHALL be a write made by a field text is typed into: a textarea,
editable content, or an input of type `text`, `search`, `url`, `tel`, `email`,
`password` or none, by its binding, or in the handler of the visitor's `input`
or `change` event on it, delayed or not, with what the effects of that update
write. The key, the address and the field SHALL keep the typed value, the
address written as for any key, and the page SHALL then be rendered for it. What
is typed while that render is under way SHALL stay, with the caret, and be
written and rendered next, in a page that takes what was entered (requirement
"What a render after a write keeps"; another visitor's page does not).

The render SHALL be held back while it would lose something entered in the part
of the page it replaces, the page region or the body: a `ConfirmLeave` of that
part is true (the guard is not asked); a file is chosen; a field shows what its
type does not take, a date half filled included; a field without a binding is
edited, holding something else than the element as written holds; editable text
was changed; a choice is still being made; a text field has the focus and cannot
be found again; or a bound field or a snapshot holds a changed value that would
not be kept (requirement "What a render after a write keeps"). A held render
SHALL be looked at again after each update of the page, each `input`, `change`,
`focusout` and `reset` event, each click and the end of a call or a submission,
and SHALL be made once nothing would be lost. What the render does not replace or
gives back, an element kept with `Keep`, a field of a stored value or of a
layout's `State`, SHALL hold back nothing. While a render is held back, a later
navigation SHALL compare a `State`'s seed with the address the page on screen was
rendered for, not with the written one. In development mode the console
SHALL say once per page what held it: `templstack: a write of "KEY" changed the
address of PATH alone: to render the page again would lose something of the
visitor's: WHAT`, with the element.

Once the answer is a page that does not take what was entered, what would be lost
is judged as before a page of another address: everything entered that no address
or storage holds, also a field of a `State` that would else be kept and what an
element kept with `Keep` holds, an edited snapshot included. A field of URL state
or of a stored value holds nothing back, also where its write still waits, which
is then not made. The field that wrote the key holds nothing back where it has no
binding.

#### Scenario: The handler of a visitor's input
- **WHEN** the `on.input` handler of a field without a binding sets a render key, at once and with `Debounce(300)`
- **THEN** the page is written and rendered with no leave guard asked and the draft beside it stays (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: what the handler of a visitor's input sets is a field's write`, `history: what the handler of a visitor's input, delayed sets is a field's write`, and `api: ...`)

#### Scenario: A script's input event
- **WHEN** a script dispatches the `input` event whose handler sets the key, beside a draft
- **THEN** it is no typed text: the move is dropped, the address unchanged and no guard asked (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: what the handler of a script's input event sets is no field's write`, and `api: ...`)

#### Scenario: A click right after typing
- **WHEN** a `Lazy` field bound to `q` holds typed text and a button whose handler sets `page` is clicked, and the guard is declined
- **THEN** the field's write is made first and `q` keeps it, and `page` stays (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a click right after typing in a Lazy field writes as a click`, and `api: ...`)

#### Scenario: Typed text and a click's move at once
- **WHEN** a field writes `q`, a click sets `page` and the guard is declined
- **THEN** `q` stays in its signal and the address, and `page` is unchanged (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a write of a field and one of a click at once: declined, the field's stays`, and `api: ...`)

#### Scenario: Nothing is asked
- **WHEN** a draft is unsaved under a true guard and the visitor types into the box of a render key
- **THEN** no question and no `templstack:leave`, the address and the signal hold the text and the page stays (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a field's write asks nothing, fires no leave and keeps its value`, and `api: ...`)

#### Scenario: Characters typed across renders
- **WHEN** characters are typed into a box bound to `q` while the render for an earlier text is under way, the box in the layout, in the region with an id, without one, and under a layout that each render replaces
- **THEN** the page shows the render for the written address, the box holds the whole text with the caret and focus, the rest is written and rendered next, one history entry exists and nothing more is rendered (`browser/test/urlState.renderWriteLive.test.mjs`: `history, box id: characters typed across renders are neither lost nor moved`, and the boxes `layout`, `bare` and `frame`, under both drivers)

#### Scenario: A caret in the middle
- **WHEN** a character is typed in the middle of the text while a render is under way
- **THEN** the caret stays after it (`browser/test/urlState.renderWriteLive.test.mjs`: `history, box id: a caret in the middle of the text stays there`, and the other boxes, under both drivers)

#### Scenario: A followed key changed meanwhile
- **WHEN** a key the browser follows is set while the render is under way
- **THEN** it keeps its value and is written, and nothing is rendered for it (`browser/test/urlState.renderWriteLive.test.mjs`: `history: a followed key changed during the render keeps its value and is written`, and `api: ...`)

#### Scenario: A view's render
- **WHEN** `q` goes on to `abc` while the view's render of `q=a` is under way
- **THEN** the signal keeps `abc`, the page shows `a`, and `abc` is written and rendered next (`browser/test/urlState.renderWriteView.test.mjs`: `what ran ahead of a view's render stays and is rendered next`)

#### Scenario: Something that would be lost
- **WHEN** the part holds a changed field of a `State` that is not kept, one whose id repeats, a changed field the server renders with another value, one of a `State` seeded from the written key, edited editable text, a moved range, a typed textarea, a ticked checkbox or another choice in a field without a binding, a chosen file, or a true leave guard, and text is typed twice
- **THEN** the address changes, the page stays, nothing is asked and no document is loaded, the console says it once, and for the guard no page is requested (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a chosen file holds the render of a field's write back: the address alone changes, nothing is asked`, and the other cases and `api`)

#### Scenario: Entered while the page was asked for
- **WHEN** one of those is entered while the answer is on its way
- **THEN** the answer is dropped and the page stays under the written address (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a chosen file, entered while the page was asked for, drops the answer`, and the other cases and `api`)

#### Scenario: Fields nobody touched
- **WHEN** the part holds an untouched range, color field, sized and empty selects, a checkbox written checked and a hidden input
- **THEN** the page is rendered (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: fields nobody touched hold nothing back`, and `api: ...`)

#### Scenario: A field that cannot be told from another
- **WHEN** two boxes bound alike have no id and the visitor types into one
- **THEN** no page is requested, the box keeps the text and focus and the console says to give it an id (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a typed field nothing tells from another holds the render back`, and `api: ...`)

#### Scenario: Once nothing would be lost
- **WHEN** a chosen file held the render back, it is taken away, and then more is typed, the field loses the focus, its form is reset, a call ends, the page is clicked or the page is updated
- **THEN** the page is rendered for the written address (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: once nothing would be lost the next write the page is rendered`, `history: once nothing would be lost and the field loses the focus the page is rendered`, `history: once nothing would be lost and its form is reset the page is rendered`, `history: once nothing would be lost and a call ends the page is rendered`, `history: once nothing would be lost and the page is clicked the page is rendered`, `history: once nothing would be lost and the page is updated the page is rendered`, and `api: ...`)

#### Scenario: A guard that turns false
- **WHEN** the state a `ConfirmLeave` watches turns false with no event and no call
- **THEN** the page is rendered (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: once the leave guard is false the page is rendered`, and `api: ...`)

#### Scenario: Not asked again while the reason stands
- **WHEN** the answer showed that a changed field would be lost and the page is updated five times
- **THEN** no further request is made until the field is as it was (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a render held back by its answer is not asked for again while the reason stands`, and `api: ...`)

#### Scenario: A date in the making
- **WHEN** the focused date field of the part is half filled when the answer arrives
- **THEN** the page is not swapped until the date is whole, and then keeps the date and the focus (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a date in the making holds the render back until it is whole`, and `api: ...`)

#### Scenario: A date typed in Chrome
- **WHEN** a date is typed with real keys while a render is wanted
- **THEN** nothing is swapped while it is filled, and once whole the page is rendered with the focus and the date (`internal/browsercases` `TestDateTypedAcrossARender`, build tag `e2e`)

#### Scenario: A file in Chrome
- **WHEN** a file is chosen in the page and a letter typed into the box of the render key
- **THEN** the address changes, no page is requested, and the file and the focus stay (`internal/browsercases` `TestFileHoldsTheRenderBack`, build tag `e2e`)

#### Scenario: Editable content
- **WHEN** the `input` handler of editable content sets a render key beside a draft
- **THEN** the key and the address take the value, the draft stays, nothing is asked or requested, and development says that the address alone changed (`browser/test/urlState.renderWriteControls.test.mjs`: `history: what the input handler of editable content sets is typed text: held beside a draft, never asked`, and `api: ...`)

#### Scenario: What the render keeps or leaves
- **WHEN** a value is entered into a field inside an element kept with `Keep`, a field of a stored value or a field of the layout's `State`, and a render key is written
- **THEN** the page is rendered and the field holds the value (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: an element kept with Keep keeps what was entered and holds nothing back`, `history: a field of a stored value keeps what was entered and holds nothing back`, `history: a field of the layout's State keeps what was entered and holds nothing back`, and `api: ...`)

#### Scenario: A link while a render is held back
- **WHEN** a draft seeded from `q` holds the render of the typed `q=a` back, and a link to `/a?page=2`, or to `/a?page=2&q=a`, is followed
- **THEN** after the first the draft keeps its text, and after the second it starts again (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: after a render held back a link to /a?page=2 keeps a State of the text`, `history: after a render held back a link to /a?page=2&q=a starts a State of the text again`, and `api: ...`)

#### Scenario: Another visitor's page would lose it
- **WHEN** typed text renders the page, and while it is asked for a snapshot is edited, or a focused field without a binding is typed into, and the answer is another visitor's page
- **THEN** the page on screen stays with what was entered and no document is loaded (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: an edited snapshot, typed text: the page stays where another visitor's would lose it`, `history: the focused field without a binding, typed text: the page stays where another visitor's would lose it`, and `api: ...`)

#### Scenario: The same visitor's page keeps it
- **WHEN** the same is done and the answer is the same visitor's page
- **THEN** the page is rendered and the field holds what was entered (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: an edited snapshot, typed text: the same visitor's page is shown and keeps it`, `history: the focused field without a binding, typed text: the same visitor's page is shown and keeps it`, and `api: ...`)

### Requirement: A move is the visitor's or a script's
A move SHALL be the visitor's when it is written while a handler of a visitor's
act runs: a trusted click, double, auxiliary or context click, key, pointer,
mouse or touch press or release, `beforeinput`, `input`, `change` or drop; for
`submit`, `reset`, `toggle`, `beforetoggle` and the clipboard events only with
user activation or inside the handler of another such event. The visitor's move
SHALL ask the leave guard as a link does, the layouts' guards once the answer
shows that the layouts are replaced, run `templstack:leave` and the leave
handlers once, and discard what a link discards. Declined, or with no answer,
the key, the address and the controls SHALL be unchanged; a plain `State` the
handler set stays set.

Any other move SHALL be a script's: a timer's, an effect's, a delayed handler's
(but of a control's `input` or `change`), code after an await outside the rule
for one handler's writes, an event a script dispatched, a focus, a blur or a scroll. It
SHALL never ask and never discard: it is made only where nothing entered would
be lost, the page's leave handlers running before it is shown, else dropped.
Where its page is another visitor's (requirement "What a render after a write
keeps"), what no address or storage holds counts as lost, what a link to the
same page would have kept included. It
SHALL be dropped too while a visitor's move is under way, and SHALL never join
the visitor's move or a choice being made. In development mode the console SHALL
say once per page, key and reason: `templstack: a write of "KEY" that no event of
the visitor's made was dropped: WHY`.

#### Scenario: Accepted
- **WHEN** a draft is unsaved under a true leave guard, a click's handler sets `page` and the question is accepted
- **THEN** the guard was asked once, the page of `page=2` shows with an empty draft under the same id, history holds no new entry and `templstack:leave` fired with that address (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a click's write asks the leave guard; accepted, the next record is shown without the draft`, and `api: ...`)

#### Scenario: Declined
- **WHEN** the question is declined
- **THEN** the address, the signal and the page are those of before, the draft stays, nothing is requested, and the next click asks again (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: declined, a click's write leaves the key, the address and the page as they are`, and `api: ...`)

#### Scenario: No guard
- **WHEN** no guard is true and a click sets `page`
- **THEN** the next record is shown and the draft goes (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: without a guard a click's write renders as a link does: the draft goes, no other record shows it`, and `api: ...`)

#### Scenario: A layout's guard
- **WHEN** a move's answer replaces the layouts, a layout's guard is true and the question is declined
- **THEN** the address and the signal are unchanged and the page stays (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: the layouts' guard is asked once the answer replaces them; declined, the page stays`, and `api: ...`)

#### Scenario: Saving the record on screen
- **WHEN** a record page with an unsaved draft has a Next button that sets the record's key, the question is accepted, declined, or not asked for want of a guard, and Save is clicked meanwhile and after
- **THEN** until the next page is shown Save and the leave handler write the record on screen, no history entry is added, and after it Save writes the record the page shows (`internal/browsercases` `TestNextRecordWithADraft`, build tag `e2e`)

#### Scenario: A button that sets the text typed
- **WHEN** typed text is written and held back under a true guard and a button sets the same value
- **THEN** the guard is asked: accepted, the page of that text is shown without the draft; declined, everything stays (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a button that sets the text typed and not rendered asks and renders it`, `history: a button that sets the text typed and not rendered asks; declined, all stays`, and `api: ...`); in Chrome (`internal/browsercases` `TestGoToTheTextTyped`, build tag `e2e`)

#### Scenario: A timer under a guard
- **WHEN** a timer sets the key every second while a guard is true
- **THEN** nothing is asked, requested or left, the console says once that the write was dropped, and then the brake stops it (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a timer that writes a key under a true guard never asks: dropped, said once, then stopped by the brake`, and `api: ...`)

#### Scenario: A timer beside a draft
- **WHEN** a timer sets the key while a draft is unsaved, without a guard, and again after the draft is emptied
- **THEN** the first is dropped, the second is made and runs the leave handlers (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a timer's write is dropped for a draft without a guard, and made once it is gone`, and `api: ...`); in Chrome with and without a guard (`internal/browsercases` `TestTimerBesideADraft`, build tag `e2e`)

#### Scenario: Leave work before the fetch
- **WHEN** a script's move is made on a page with leave work before the fetch
- **THEN** the work runs and the page is asked for again after it (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a timer's move runs the leave work before the page it shows is fetched`, and `api: ...`)

#### Scenario: An effect of the key
- **WHEN** an effect sets the key it reads, on a page where the move is dropped
- **THEN** it runs once, asks nothing and logs no error (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: an effect that writes the key it reads asks nothing and does not loop on a dropped move`, and `api: ...`)

#### Scenario: Delayed and awaited
- **WHEN** a debounced click handler sets the key, or a handler sets it after an await with no move before
- **THEN** no guard is asked and the write is a script's (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: what a delayed handler of a click writes is no visitor's`, `history: what a handler writes after an await is no visitor's`, and `api: ...`)

#### Scenario: A script's write during the visitor's move
- **WHEN** a key is set by no event while a click's move is under way
- **THEN** it is dropped and said, and the click's page is shown (`browser/test/urlState.renderWriteScript.test.mjs`: `history: another write during the visitor's move is dropped and says so`, and `api: ...`)

#### Scenario: A timer in a click's task
- **WHEN** a key is set by no event right after a click, before its move starts
- **THEN** the click's move asks and is made alone (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a timer's write in the task of a click is not the click's`, and `api: ...`)

#### Scenario: Events a script can fire
- **WHEN** the handler of `submit`, `reset`, `toggle` or `beforetoggle` sets the key with no user activation, with one, and inside another visitor event's handler
- **THEN** the first is a script's, the others the visitor's, asked (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a submit without an act of the visitor's is a script's`, `history: a submit after one, or while the handler of one runs, is the visitor's`, and `api: ...`), and the same for the other events

#### Scenario: Clipboard events
- **WHEN** the handler of `copy`, `cut` or `paste` sets the key with no user activation, with one, and inside another visitor event's handler
- **THEN** the first is a script's, the others the visitor's, asked (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a copy without an act of the visitor's is a script's`, `history: a copy after one, or while the handler of one runs, is the visitor's`, the same for `cut` and `paste`, and `api: ...`)

#### Scenario: A focus, a blur or a scroll
- **WHEN** the handler of `focus`, `blur` or `scroll` sets the key while the user activation is active
- **THEN** it is a script's: no guard is asked, and beside the draft the write is dropped and said once in development (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a focus is a script's, also after an act of the visitor's`, `history: a blur is a script's, also after an act of the visitor's`, `history: a scroll is a script's, also after an act of the visitor's`, and `api: ...`)

#### Scenario: A script's move answered with another visitor's page
- **WHEN** a script's move is under way, a focused field without a binding is typed into and the answer is another visitor's page
- **THEN** the page on screen stays with the text and no document is loaded (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: the focused field without a binding, a script's move: the page stays where another visitor's would lose it`, and `api: ...`)

#### Scenario: A script's move answered with the same visitor's page
- **WHEN** the same is done and the answer is the same visitor's page
- **THEN** the page is shown and the field holds the text (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: the focused field without a binding, a script's move: the same visitor's page is shown and keeps it`, and `api: ...`)
