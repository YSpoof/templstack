## MODIFIED Requirements

### Requirement: Pending writes and navigation
A write of URL state not yet made SHALL be made at once when the runtime
starts a navigation and when the page is hidden, and SHALL be dropped when
back or forward changes the current entry first, with the change of URL state
held back while writes were paused for a navigation under way, which was for
the entry left (`dropWrites`). A waiting write (`Bind(s, Debounce(d))`,
`Lazy`) of a field SHALL be held by the focused field alone (a field that
lost the focus got `change`, which made it). On a back or forward (a
traversal) that write SHALL be made first, in this order: the effects of the
state left run once with the typed text, the write of URL state they cause is
dropped, so that neither the entry left nor the entry reached is written to
(no `replaceState` touches either, no write comes late), then the entry
reached is shown as it was, its field included; forward alike. This holds for
a traversal within the page (URL state alone), to another page shown in
place, from a page that showed a flash, and, under the Navigation API driver,
for an entry the runtime loads as a document and for a traversal to another
document (the `navigate` event fires before the page goes); under the History
driver an entry the runtime loads as a document gets it too, while a back or
forward to another document gives the page no event, so no write is made. A
field bound to a `Query` signal itself SHALL do the same. A link, a GET form,
`ui.Go` and `ui.Replace` SHALL make the write when the navigation begins, as
before. A traversal the leave guard refuses (Navigation API driver only) SHALL
make no write at the refusal: the page stays, and the write lands after its
own wait, on the entry still shown. Limits: a procedure an effect calls with
the typed text is an ordinary call, which the browser may cancel when the page
goes (only a leave handler's lasting call outlives it).

#### Scenario: Link right after typing
- **WHEN** the visitor types into the field bound to `q` and clicks a link to another page within 300 ms, then goes back
- **THEN** the entry gone back to holds the typed value and shows it

#### Scenario: A link with typed text waiting
- **WHEN** a visitor follows a link to `/a?q=an&page=2`, types `x` into a field bound with a waiting write, and follows a link to `/b`
- **THEN** the effects of the page left see `an` and `anx`, `/b` is shown, no address is written and no shard request leaves for the typed text, under both drivers (`browser/test/navigate.waitingWritePages.test.mjs`: `history: a link with typed text waiting: the effects see it before the page leaves; nothing is written`, and `api: ...`)

#### Scenario: Back with typed text waiting
- **WHEN** a visitor follows a link to `/a?q=an&page=2`, types `x` into the focused field bound with `Debounce(300)` or `Lazy`, whose effect on the text saves it and sets `q` and `page`, and goes back before the wait ends
- **THEN** the effect saw `an`, `anx` and `` once each in that order, the address is `/a`, the field shows nothing, no shard request is made for the typed text (the requests are those of the entries: `an` and then the one reached), neither entry was written and nothing is saved late, under both drivers (`browser/test/navigate.waitingWrite.test.mjs`: `history, debounce:300: back with typed text waiting shows the entry reached as it was; the typed text reaches the effects first`, `history, lazy: ...`, `api, debounce:300: ...`, `api, lazy: ...`)

#### Scenario: Forward with typed text waiting
- **WHEN** the visitor goes back to `/a`, types `x` and goes forward to `/a?q=an&page=2`
- **THEN** the effects saw `x` once, the entry reached is shown with its field `an`, and neither entry was written, under both drivers (`browser/test/navigate.waitingWrite.test.mjs`: `history: forward with typed text waiting shows the entry reached as it was`, and `api: ...`)

#### Scenario: A field bound to the key itself
- **WHEN** the field is bound to the `Query` signal `q` and the visitor types `x` and goes back
- **THEN** the effects saw the typed text once, the address is `/a`, `q` is empty and neither entry was written, under both drivers (`browser/test/navigate.waitingWrite.test.mjs`: `history: back with typed text waiting in a field bound to URL state itself`, and `api: ...`)

#### Scenario: Forward to another page
- **WHEN** the visitor goes back from `/b` to `/a`, types `x` and goes forward, and, in another run, `/b?tab=` was the entry (a URL state the writer would write as `/b`)
- **THEN** the effect saw `x` once, `/b` is shown, no entry is written and `/b?tab=` keeps its address, under both drivers (`browser/test/navigate.waitingWritePages.test.mjs`: `history: forward to another page with typed text waiting: the page left's effect sees it once; nothing is written`, `history: forward to another page's entry with its URL state written out: the entry keeps its address`, and `api: ...`)

#### Scenario: Back from a flashed page
- **WHEN** a page `/a` shows a flash, the visitor types `x` and goes back
- **THEN** the effect saw `x`, the page was fetched and is shown as it was without the flash and no entry was written, under both drivers (`browser/test/navigate.waitingWritePages.test.mjs`: `history: back from a flashed page with typed text waiting: fetched, shown as it was; nothing is written`, and `api: ...`)

#### Scenario: A traversal to a document
- **WHEN** a visitor types `x` and goes forward to an entry the runtime does not know (loaded as a document)
- **THEN** the effects saw `x` once before the load and nothing is written, under both drivers; under the Navigation API driver a traversal to another origin's document does the same (`browser/test/navigate.waitingWriteDocument.test.mjs`: `history: forward to an entry loaded as a document with typed text waiting: the effects see it before the load`, `api: ...`, `api: back to another document with typed text waiting: the effects see it before the page leaves`)

#### Scenario: A traversal the leave guard refuses
- **WHEN** a visitor types `x` and goes forward under the Navigation API driver and the leave guard's question is answered no
- **THEN** nothing is saved at the refusal and the page stays on `/a`; 300 ms later the effects saw `x` and the signal is set, and 3 seconds later the address is `/a?q=x` on the entry still shown (`browser/test/navigate.waitingWritePages.test.mjs`: `api: a forward the leave guard refuses keeps the page and its waiting write, which lands after its delay`)

#### Scenario: A change held back while writes are paused
- **WHEN** writes are paused for a navigation, a URL-state signal changes, back or forward drops the waiting writes, and writes resume
- **THEN** nothing is written to the address (`browser/test/runtime.urlstate.test.mjs`: `dropWrites forgets a change held back while writes are paused`)
