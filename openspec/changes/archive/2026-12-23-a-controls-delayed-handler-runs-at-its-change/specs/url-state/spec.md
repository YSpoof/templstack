## MODIFIED Requirements

### Requirement: A write of a render key renders the page again
A write of a render key, a `Set` of its signal or a field bound to it, SHALL
show the page on screen again for the address with the new value, in place and in
the same history entry, prepared as a navigation to that address prepares it,
and `templstack:navigate` SHALL fire with `refresh: true`. A write of a key the
browser follows SHALL be written to the address and render nothing. What wrote
the key SHALL decide the rest: typed text writes the address and is rendered
behind its field (requirement "Typed text is rendered behind the field it was
typed into"), and any other write is a move (requirement "A move is a navigation
to the address with the written keys").

By default each render SHALL be one page request. Under
`ui.ServerNavigation(false)` a page with a view, and always a page with
`ssr=false`, SHALL ask for its data alone, one request, and its view renders it.
Where the view fails to render, the server's render of the page SHALL show it
instead, in place.
A field bound with `Lazy` SHALL render when it makes its write.

A page the runtime does not show in place, having no page list, SHALL write the
address alone, which development mode says once per page: `templstack: the page
PATH cannot be rendered again in place: a write of its render key changes the
address only (KEYS): serve it from a route tree, or list it with
ui.RegisterPages`.

The address as written SHALL be tracked apart from the address the page was
shown for: back and forward between entries that differ only in keys the browser
follows SHALL fetch nothing, under both drivers, also after a write rendered the
page, one that showed a flash included; and a link that changes a followed key
alone SHALL leave what a later navigation that changes a render key compares a
`State`'s seed with.

#### Scenario: A Set renders the page
- **WHEN** a counter of the page was incremented and a handler sets the render key `page` to 2
- **THEN** 300 ms later the address is `/a?page=2`, one request was made for it, history holds no new entry, the counter is kept, a `State` seeded from `page` starts again, `templstack:navigate` fired once with `swap` `page`, `render` `server` and `refresh` true, and nothing more is rendered, under both drivers (`browser/test/urlState.renderWrite.test.mjs`: `history: a write of a render key renders the page again for the written address, its States kept, no entry added`, and `api: ...`)

#### Scenario: A followed key
- **WHEN** a handler sets a key the browser follows on a page that has render keys
- **THEN** the address is written, no request is made and no event fires (`browser/test/urlState.renderWrite.test.mjs`: `history: a write of a key the browser follows renders nothing`, and `api: ...`)

#### Scenario: A write back before the render
- **WHEN** a render key is set and set back to the value the page was rendered for, before anything is asked
- **THEN** no request is made (`browser/test/urlState.renderWrite.test.mjs`: `history: a write back to the rendered value before the render asks for none`, and `api: ...`)

#### Scenario: Several writes within a second
- **WHEN** `q` is set to `a` and rendered, then to `ab`, `abc` and `abcd` within a second
- **THEN** one more request is made, for `abcd` (`browser/test/urlState.renderWrite.test.mjs`: `history: several writes inside a second give one render, for the last value`, and `api: ...`)

#### Scenario: A view renders it
- **WHEN** the navigations of a page are rendered by its view, a counter was incremented and the render key `page` is set
- **THEN** one data request and no page request is made, the browser renders and the counter is kept (`browser/test/urlState.renderWriteView.test.mjs`: `a write renders the page again by its view: one data request, no page, its States kept`)

#### Scenario: Typing into a box of the page
- **WHEN** a visitor types into a box of the page bound to its own render key, with pauses that write and a server that answers after more keys were typed, under both drivers, rendered by the server and by the view
- **THEN** the page region alone is replaced, the box keeps the whole text, the caret and the focus, also when typed in the middle of the text, the counter is kept, no document is loaded and Back leaves the page (`examples/page_modes` `TestTypingRendersTheReportAgain`, build tag `e2e`, the box `#own`)

#### Scenario: A Lazy box
- **WHEN** the visitor types into a box bound with `Lazy` and then another render key is written and rendered, and then the box changes
- **THEN** nothing is written while typing, the other key's render leaves the box's text, and the change writes and renders the box's key (`browser/test/urlState.renderWriteLive.test.mjs`: `history: a Lazy box renders the page on change alone`, and `api: ...`)

#### Scenario: A page not shown in place
- **WHEN** the runtime has no page list and a render key is written twice, in development
- **THEN** the address changes, no request and no document load is made, and the console says once that the page cannot be rendered again in place (`browser/test/urlState.renderWrite.test.mjs`: `history: a page not shown in place writes the address alone, said once in development`, and `api: ...`)

#### Scenario: The rendered page against a fresh one
- **WHEN** the differential test sets the report page's render key, rendered by the server and by the view
- **THEN** the two pages look the same (`examples/page_modes` `TestDifferPageModes`, build tag `e2e`)

#### Scenario: Back over a followed key after a flashed page was rendered
- **WHEN** a page at `/a?side=y` shows a flash, `q` is written and rendered, a link changes the followed key `side` alone, and the visitor goes back
- **THEN** the address is `/a?side=y&q=a`, `side` is `y` and no further request is made (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: after a flashed page was rendered back over a followed key fetches nothing`, and `api: ...`)

#### Scenario: A State after a link of a followed key
- **WHEN** a page's `State` is seeded from the followed key `tab`, a link changes `tab` alone, and a link then changes `page` and keeps that `tab`
- **THEN** the first fetches nothing and keeps the `State`, and the second starts it again (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: after a link that changed a followed key alone, a State seeded from it starts again at the next render`, and `api: ...`)

#### Scenario: A write after a link of a followed key
- **WHEN** a link changes `tab` alone and then `page` is set
- **THEN** the page is requested for the address with both (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a write after such a link renders the address with both`, and `api: ...`)

#### Scenario: A view that fails
- **WHEN** the view of the page throws as it renders the write of its render key
- **THEN** one data request and then one page request are made, the server's render is shown in place and no document is loaded (`browser/test/urlState.renderWriteView.test.mjs`: `a view that fails leaves a write's render to the server`)

### Requirement: Typed text is rendered behind the field it was typed into
Typed text SHALL be a write made by a field text is typed into: a textarea,
editable content, or an input of type `text`, `search`, `url`, `tel`, `email`,
`password` or none, by its binding, or in the handler of the visitor's `input`
or `change` event on it, delayed or not, with what the effects of that update
write. The key, the address and the field SHALL keep the typed value, the
address written as for any key, and the page SHALL then be rendered for it. What
is typed while that render is under way SHALL stay, with the caret, and be
written and rendered next.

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

### Requirement: A move is a navigation to the address with the written keys
Every write of a render key that is not typed text SHALL be a move: a navigation
to the address with the written keys, in the same history entry, without
scrolling. Until the next page is shown the key, the address, the entry's
snapshot record, what the page shows, its requests, leave guards, leave handlers
and other handlers SHALL keep the page's value, and the next page SHALL start
with its own. The code of the handler that wrote alone SHALL read the value it
set, until it returns or awaits. The keys one handler sets SHALL make one move,
and what it sets after an await SHALL join its own visitor's move while that
waits or is in flight, the page asked for again where it was asked for already. A
later move SHALL take the place of one under way, within the same leave. A write
SHALL make no move where the key has the value the page was rendered for, which
ends a move under way for that key, or where the move under way already goes to
that address.

A fragment link, another entry of the page, a link or history move that changes
followed URL state alone, and a navigation that replaces the page SHALL end a
move under way; a move written on a page being replaced is dropped with it, and
so is one written while a navigation is under way. In development mode the
console SHALL say once per page and reason that such a write of the visitor's was
dropped: `templstack: a write of "KEY" that an event of the visitor's made was
dropped: WHY`.

#### Scenario: The page until the next is shown
- **WHEN** a click sets `page`, a Save is clicked and the leave handlers run while the next page is asked for
- **THEN** they read the old value, the page shows it, and no effect of the page sees the new one (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: until the next page is shown the leave handlers, a Save and the page read the old value`, and `api: ...`)

#### Scenario: The handler's own read
- **WHEN** a handler sets two keys and reads them
- **THEN** it reads what it set, one request carries both keys, and the signals hold the page's values until it is shown (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a handler reads what it set, and the keys it sets make one move`, and `api: ...`)

#### Scenario: Another handler
- **WHEN** a handler sets the key and dispatches an event whose handler saves
- **THEN** the Save names the record on screen (`browser/test/urlState.renderWriteTried.test.mjs`: `history: another handler, run by an event the first dispatches, saves the record on screen`, and `api: ...`)

#### Scenario: Guards and leave handlers
- **WHEN** a handler sets the key and goes to another page, before or after `ui.Go`
- **THEN** the leave guard and the leave handler see the page's value, as does the next page (`browser/test/urlState.renderWriteTried.test.mjs`: `history: the guard and the leave handler of a record do not see a key its handler sets then goes elsewhere`, `history: the guard and the leave handler of a record do not see a key its handler sets after it went elsewhere`, and `api: ...`)

#### Scenario: The entry's record
- **WHEN** a handler sets the key and goes elsewhere with text typed and not yet written, and the visitor goes back
- **THEN** the entry's record and address are the first record's, and its snapshot shows (`browser/test/urlState.renderWriteTried.test.mjs`: `history: a handler that sets a key and goes elsewhere leaves its entry and record the first record's`, and `api: ...`)

#### Scenario: One handler after its call
- **WHEN** a handler sets `page`, calls a procedure and then sets `q`
- **THEN** one question, one `templstack:leave` and one page for both keys (`browser/test/urlState.renderWriteScript.test.mjs`: `history: what a handler sets after its call goes on with its move: one question, one leave, one page`, and `api: ...`)

#### Scenario: Asked for already
- **WHEN** the handler sets `q` after its await while the page is asked for
- **THEN** the request is aborted and the page asked for with both keys, with no second question (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a page asked for already is asked for again with what the handler sets then`, and `api: ...`)

#### Scenario: A later move
- **WHEN** a move is under way and the same write and then another are made
- **THEN** the same one asks nothing more, the other aborts the first, with one question and one leave (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a move takes the place of the one under way: one question, one leave`, and `api: ...`)

#### Scenario: Back to the page on screen
- **WHEN** the key is set back while its move is under way
- **THEN** the request is aborted, the page stays and no pending mark is left (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a move back to the page on screen ends the one under way`, and `api: ...`)

#### Scenario: The rendered value
- **WHEN** the key is set to the value the page was rendered for
- **THEN** nothing is asked or requested (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a write of the value the page was rendered for is nothing`, and `api: ...`)

#### Scenario: A navigation meanwhile
- **WHEN** a link to another page is followed while a move's request is open
- **THEN** the link's page is shown at its address and nothing more is requested (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a navigation meanwhile ends a click's write`, and `api: ...`)

#### Scenario: A write as a navigation starts
- **WHEN** a key is set and a link is followed at once
- **THEN** only the link's page is requested (`browser/test/urlState.renderWrite.test.mjs`: `history: a write made as a navigation starts asks for no render`, and `api: ...`)

#### Scenario: Another entry during a move
- **WHEN** a fragment link is followed, or the application pushes an entry, while a move is under way
- **THEN** the request is aborted, the new entry keeps its address and the page stays with no pending mark (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a fragment link during a move ends it: the new entry keeps its address`, `history: an entry of the application during a move ends it: the new entry keeps its address`, and `api: ...`); in Chrome for a fragment link (`internal/browsercases` `TestFragmentLinkDuringAMove`, build tag `e2e`)

#### Scenario: Typed while a move is under way
- **WHEN** text is typed into the box of another render key while a move is under way
- **THEN** the address waits, the move's page keeps the text, and it is written and rendered next (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: what is typed while a move is under way stays, and is rendered next`, and `api: ...`)

#### Scenario: A write that a navigation drops
- **WHEN** a click sets the key twice while a navigation to another page is under way, or right before that page is shown
- **THEN** no move is made, the other page is shown at its address, and the console says once `templstack: a write of "page" that an event of the visitor's made was dropped:` with `a navigation is under way` or `another page was shown before` (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a write made while a navigation is under way makes no move and says so once`, `history: a write made right before the next page is shown makes no move and says so once`, and `api: ...`)

#### Scenario: A link of a followed key during a move
- **WHEN** a link that changes the followed key `tab` alone is followed while a move's request is open
- **THEN** the request is aborted, the link's address shows with the page's record, the draft stays, one history entry is added and no pending mark is left (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a link that changes a followed key alone ends the move under way`, and `api: ...`)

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
be lost, the page's leave handlers running before it is shown, else dropped. It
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

### Requirement: A control that is picked from moves when its choice is made
A select, a checkbox, a radio button, a range, a color, a date or time field
(`date`, `time`, `datetime-local`, `month`, `week`) and a number box SHALL write
a render key as that control's move, made once, at its `change`: a range or a
color not on each `input`; a number box at its blur, Enter or a spinner step; a
date or time typed with keys on Enter or when the focus moves within the page,
not when the window loses it; a picked one at once. A value the field's type
does not take (`validity.badInput`) SHALL move nowhere, the control keeping it,
and so SHALL an emptied number box. What a handler of the control's `input` or
`change` sets, delayed or not, SHALL be that control's move, the visitor's, with
the last value set, made at that change and never before. A handler of its
`input` that still waits (`Debounce`, `Throttle`) SHALL run as the choice is made
(at the control's `change`; for a date or a time typed with keys on Enter or when
it is left), so the move is made then with the value the handler sets, never
later, and what the visitor enters next is not discarded by a late move. A
select, a checkbox, a radio button and a step of a number box's arrows fire
`change` with each `input`, so a `Debounce` on their `on.Input` delays nothing. A
delayed handler of the control's `change` begins to wait only as that `change`
is told: it SHALL run once that event is over, not after its delay, so its move
too is made as the choice is made. As the move starts, the control SHALL show
the page's choice again, and the new one with the new page, so a declined or
dropped move leaves it put back.

Until the choice is made no key, address, effect or Save SHALL know it; a
script's write meanwhile is judged alone, and the choice being made holds back
the render of typed text and drops a script's move. A field bound to a key the
browser follows, or to a `State`, writes as it did.

#### Scenario: A select beside a draft
- **WHEN** a select, bound or with a handler, is chosen from beside an unsaved draft and the question is declined, twice
- **THEN** the guard is asked each time and the key, the page and the select are as before (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a select bound beside a draft asks the guard; declined, it shows the page's value again`, `history: a select with a handler beside a draft asks the guard; declined, it shows the page's value again`, and `api: ...`)

#### Scenario: A select accepted
- **WHEN** the question is accepted
- **THEN** the page of the choice is shown with a draft of its own (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a select bound renders the page of its choice`, `history: a select with a handler renders the page of its choice`, and `api: ...`)

#### Scenario: A select in Chrome
- **WHEN** a select bound to a render key gets another choice by the keyboard, beside a draft declined and accepted, and on a page without one
- **THEN** declined nothing is requested and the select shows the page's value; accepted the page of the choice is shown with the select in focus (`internal/browsercases` `TestSelectBesideADraft`, `TestSelectWritesARenderKey`, build tag `e2e`)

#### Scenario: Other controls declined
- **WHEN** the `change` handler of a checkbox, radio button, range, color, date, time or week field sets the key and the question is declined
- **THEN** the control shows what it showed and the page stays (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a checkbox whose handler sets a key moves, and goes back when declined`, and `api: ...`), and the other types

#### Scenario: A range dragged
- **WHEN** a range is dragged over several values and let go
- **THEN** nothing is asked while dragged and one move carries the last value (`browser/test/urlState.renderWriteLeave.test.mjs`: `history: a range being dragged moves once, as it is let go`, and `api: ...`)

#### Scenario: A number box typed
- **WHEN** a record's number is typed into a bound number box, or one with an `on.Input` handler (debounced or throttled too), beside a draft
- **THEN** while typed no key, request, question or autosave names it and Save keeps the record; at `change` one move of the visitor's; declined the box shows the page's number; emptied it moves nowhere (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a number box bound beside a draft writes nothing while it is typed in: Save and the autosave keep their record`, `history: a number box bound moves once, at its change, as the visitor's`, `history: declined, a number box bound shows the page's number again`, `history: a number box bound, emptied again, moves nowhere`, and `api: ...`), and the other kinds of box

#### Scenario: A number box in Chrome
- **WHEN** a number is typed with real keys and ended with Enter or Tab, or Save is clicked right after the digits
- **THEN** nothing happens before the end, the move is asked once, and Save after a declined one writes the record on screen (`internal/browsercases` `TestNumberOfARecordTyped`, `TestSaveAfterANumberTyped`, build tag `e2e`)

#### Scenario: Left before a delayed handler
- **WHEN** a number box whose `on.Input` handler is debounced or throttled by 2 s gets its `change` before the handler ran, and text is then typed into the draft
- **THEN** one move of the visitor's is made at the `change` with the last number, and 5 s later nothing more was asked or requested and the draft holds the text (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a number box left before its debounced handler ran moves once, at its change, with the last number; what is typed next stays`, `history: a number box left before its throttled handler ran moves once, at its change, with the last number; what is typed next stays`, and `api: ...`)

#### Scenario: A delayed handler of the change itself
- **WHEN** a number box whose `on.Change` handler is debounced by 2 s is left, and text is then typed into the draft
- **THEN** the handler runs once the event is over: one move of the visitor's is made then with the number, and 5 s later nothing more was asked or requested and the draft holds the text (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a number box whose debounced on.Change handler sets the key moves as it is left; what is typed next stays`, and under `api`)

#### Scenario: A date's delayed handler
- **WHEN** a date whose `on.Input` handler is debounced is typed with keys, `change` firing at each digit of the year, and then left
- **THEN** the handler has not run while the date had the focus, and runs once as it is left, with the whole date, in one move of the visitor's (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a date typed with keys runs its debounced handler once, as it is left`, and `api: ...`)

#### Scenario: A followed key
- **WHEN** a number box is bound to a key the browser follows
- **THEN** it writes at each digit (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a number box bound to a key the browser follows writes at each digit`, and `api: ...`)

#### Scenario: Typed text waits for the number
- **WHEN** text of another render key is typed and then digits into a number box
- **THEN** the text's address is written and nothing requested until the number's `change`, which renders both (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a render of typed text waits for the number being typed`, and `api: ...`)

#### Scenario: A date typed with keys
- **WHEN** a date is typed part by part, `change` firing at each digit of the year, and ended by leaving the field or with Enter, accepted or declined
- **THEN** one move is made at the end, and declined the field shows the page's date (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a date bound typed with keys moves once, when it is left`, `history: a date bound typed with keys moves once, with Enter`, `history: a date bound typed with keys, declined, shows the page's date again`, and `api: ...`), and with a handler; in Chrome (`internal/browsercases` `TestDateOfARecordTyped`, build tag `e2e`)

#### Scenario: A date that is not whole
- **WHEN** the window loses the focus while a date is half typed, or a part is deleted and the field left
- **THEN** nothing moves, and the field keeps what it shows (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a date bound half typed as the window loses the focus moves nowhere until it is left`, `history: a date bound with a part deleted moves nowhere: it is no date`, and `api: ...`), and with a handler; in Chrome (`internal/browsercases` `TestDateNotWhole`, build tag `e2e`)

#### Scenario: A date picked
- **WHEN** a date is picked from the popup
- **THEN** it moves at once (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a date bound picked from the popup moves at once`, and `api: ...`), and with a handler

#### Scenario: A script during a choice
- **WHEN** a timer sets a key while a range is dragged, and after a drag that returned to its start
- **THEN** it neither ends the drag nor asks, and is judged as a script's (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a timer's write while a range is dragged neither ends the drag nor asks`, `history: after a drag that returned to its start a timer's write is a script's`, and `api: ...`)

#### Scenario: Two quick steps of a select
- **WHEN** ArrowDown is pressed twice on a closed select before the first page is shown
- **THEN** one page is asked for, for the first step (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: two quick steps of a closed select are one`, and `api: ...`)

#### Scenario: The other fields of a date or a time
- **WHEN** a `datetime-local`, `month`, `week` or `time` field bound to a render key is typed with keys and ended by leaving it within the page or with Enter, or is picked from the popup
- **THEN** typed, nothing is asked until the end, also when the window loses the focus, and one move is made then; picked, it moves at once (`browser/test/urlState.renderWriteControls.test.mjs`: `history: a datetime-local typed with keys moves once, when the focus leaves it within the page`, `history: a datetime-local typed with keys moves once, with Enter`, `history: a datetime-local picked from the popup moves at once`, the same for `month`, `week` and `time`, and `api: ...`)

#### Scenario: A number box's arrows
- **WHEN** the arrows of a bound number box are stepped twice
- **THEN** each step is one move of the visitor's, asked and shown (`browser/test/urlState.renderWriteControls.test.mjs`: `history: each step of a number box's arrows is one move`, and `api: ...`)

#### Scenario: A checkbox or a radio button bound
- **WHEN** a checkbox or a radio button bound to a render key is pressed, the browser telling `click`, `input` and `change`, and the question is accepted, or declined twice
- **THEN** accepted, one move is made and the page of the choice is shown; declined, the key, the address and the page stay, the control shows the page's choice again and the next press asks again (`browser/test/urlState.renderWriteControls.test.mjs`: `history: a checkbox bound to a render key moves once, at its change`, `history: declined, a checkbox bound to a render key shows the page's choice again`, `history: a radio button bound to a render key moves once, at its change`, `history: declined, a radio button bound to a render key shows the page's choice again`, and `api: ...`)

### Requirement: What a render after a write keeps
A render after a write SHALL keep what a link that changes the key keeps: URL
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

### Requirement: A render waits for what is under way in the part it replaces
A render after a write SHALL wait, without a limit of its own, while the part of
the page it replaces has a procedure call or a form's submission under way, and
while in that part an input method composes text (until 2 s without an event of
it), a pointer is held down (at most 10 s), or the focused number field shows
what is not whole, one its type does not take or ending in a decimal point (until
the next input, the loss of the focus, or 2 s without input). What is under way
outside that part SHALL hold back nothing. An answer that arrives meanwhile SHALL
be kept and shown when the work ends, unless the address it was asked for is no
longer the one wanted. In development mode the console SHALL name once per page
a call or submission waited for longer than 2 s.

#### Scenario: A call of the page
- **WHEN** a button of the page calls a procedure while the page is asked for
- **THEN** the call is not aborted, the page is not swapped under it, and the answer is shown when it ends, with no second request (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a call made while the page is asked for is not aborted: the answer is kept and shown after it`, and `api: ...`)

#### Scenario: A newer write while an answer waits
- **WHEN** the key is written again while the answer waits for the call
- **THEN** the kept answer is dropped and the newest address is asked for once, after the call (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a newer write drops an answer that waits for a call, and is asked for once after it`, and `api: ...`)

#### Scenario: A page that polls
- **WHEN** a call each second meets every answer, over seven writes
- **THEN** each write is rendered once and no brake stops the page (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a page that polls is rendered, once per write, and trips no brake`, and `api: ...`)

#### Scenario: A long call
- **WHEN** in development a render waits longer than 2 s for a call
- **THEN** the console names it (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: development mode names a call the render waits for long`, and `api: ...`)

#### Scenario: A call of the layout
- **WHEN** a button of the layout calls a procedure while the page is asked for
- **THEN** the page is rendered and the call goes on (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a call of the layout holds back no render of the page`, and `api: ...`)

#### Scenario: Save while the render is on its way
- **WHEN** Save is clicked while the render of a typed filter is under way
- **THEN** it saves once, its answer is shown with no error, and then the filter's page (`internal/browsercases` `TestCallDuringARender`, build tag `e2e`)

#### Scenario: A composition
- **WHEN** a composition starts in the page before the answer, ends or stays 2 s without an event, and one starts in the layout
- **THEN** the render waits for the first two and not for the layout's (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a composition in the page is waited for, for two seconds without an event; one in the layout is not`, and `api: ...`)

#### Scenario: A pointer held
- **WHEN** a pointer is held on a button of the page when the answer arrives
- **THEN** the page is swapped only once it is let go (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a pointer held on the page is waited for, so its click is not lost`, and `api: ...`)

#### Scenario: A number not yet one
- **WHEN** a focused number field ends in a decimal point, typed or uncovered by a deletion, or holds text its type does not take
- **THEN** the render waits for the next input (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a decimal point typed is waited for until the next input`, `history: a decimal point uncovered by a deletion is waited for until the next input`, `history: text a number field does not take yet is waited for until the next input`, and `api: ...`)

#### Scenario: A pointer never let go
- **WHEN** a pointer is pressed on a button of the page and its release is never told
- **THEN** the answer is shown after 10 s and not before, with no second request (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a pointer never let go is waited for ten seconds`, and `api: ...`)

#### Scenario: A form in submission
- **WHEN** a render key is written while a form of the page is being submitted, or the form is submitted while the page is asked for
- **THEN** the submission is not aborted and the page is not swapped under it; when it ends the page is asked for, or the answer already there is shown (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a render waits for a form's submission, then asks for the page`, `history: a form submitted while the page is asked for is not aborted: the answer is shown after it`, and `api: ...`)
