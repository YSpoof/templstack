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
(capability `client-navigation`, "What a refresh keeps"): the arriving page of
the visitor tag the page replaced is of by now, or the page replaced still no
one's; `?` is a visitor of its
own, and a page whose tag cannot be read takes nothing. From a page that holds
another visitor's content (capability `browser-runtime`, "A page with another
visitor's content sends no act") no page takes anything: it counts as another
visitor's. Everything above is for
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

#### Scenario: The visitor the page is of by now
- **WHEN** typed text renders a page that took a tag from an answer: one of no one, now alice's, into alice's or bob's page, or alice's with a renewed session into hers
- **THEN** only a page of the tag it sends by then takes it (`browser/test/urlState.renderWriteVisitor.test.mjs`: `history: typed text, from a page of null, by now of alice, to one of alice: what ran ahead, is open and focused stays`, `history: typed text, from a page of null, by now of alice, to one of bob: what ran ahead, is open and focused goes`, `history: typed text, from a page of alice, by now of alice2, to one of alice2: what ran ahead, is open and focused stays`, and `api: ...`)
