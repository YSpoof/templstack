## MODIFIED Requirements

### Requirement: A navigation in place writes the focused field
A navigation in place SHALL make the waiting write (`lazy`, `debounce:N`) of
the focused field when it begins, before the page's part leaves, so the
effects of the leaving page see what was typed, also when no `blur`
happens (a `ui.Go` from a timer). A back or forward SHALL make it first too,
for the effects of the state left, then drop the URL-state write those effects
cause, and show the entry reached as it was (capability `url-state`,
requirement "Pending writes and navigation"). Only the focused field can hold
a waiting write: a field that lost the focus got `change`, which made it.

#### Scenario: Navigation inside a debounce
- **WHEN** a debounced field has the focus and typed text, and a link to another page of the same layout is followed before the wait ends
- **THEN** the region's effect that saves the field is called once with the typed text before the swap, and not again (`browser` `model.handoverNavigate.test.mjs`)

#### Scenario: Back inside a debounce
- **WHEN** a debounced field has the focus and typed text, and the visitor goes back within URL state before the wait ends
- **THEN** the effect that saves the field is called once with the typed text, then with the entry's value, and nothing is saved late (`browser/test/navigate.waitingWrite.test.mjs`: `history, debounce:300: back with typed text waiting shows the entry reached as it was; the typed text reaches the effects first`, and `api, debounce:300: ...`)
