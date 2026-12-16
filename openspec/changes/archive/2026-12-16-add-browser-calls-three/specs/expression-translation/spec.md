## MODIFIED Requirements

### Requirement: Ref methods with an argument
A call of `ScrollToChild(i)` on an element reference or on
`ElementByID(id)` SHALL translate to the decoded ref's `scrollToChild`
with the translated argument, then the options as `ScrollIntoView`
translates them, under the placement rules of the other ref methods. Ref
methods without arguments SHALL keep their output.

#### Scenario: ScrollToChild on a ref
- **WHEN** `func() { track.ScrollToChild(current.Get()) }` is translated
- **THEN** the output calls `track.scrollToChild(current.get())`

#### Scenario: ScrollToChild by id
- **WHEN** `func() { ElementByID("track").ScrollToChild(2) }` is translated
- **THEN** the output calls `$.byID("track").scrollToChild(2n)`

#### Scenario: ScrollToChild centred and smooth
- **WHEN** `func() { panel.ScrollToChild(at.Get(), AlignCenter, Smooth) }` is translated
- **THEN** the output calls `panel.scrollToChild(at.get(), "center", "smooth")`

## ADDED Requirements

### Requirement: Translating TargetData
`e.TargetData(selector, name)` SHALL translate to the event view's
`targetData` with both constants. A selector that is not a constant string
that is not empty, or a name that is not a constant of lower-case letters,
digits and hyphens, SHALL be refused.

#### Scenario: Row key of a delegated click
- **WHEN** `func(e Event) { picked.Set(e.TargetData("li", "key")) }` is translated
- **THEN** the output calls `e.targetData("li", "key")`

#### Scenario: Name in upper case
- **WHEN** a handler calls `e.TargetData("li", "Key")`
- **THEN** generation fails, saying the name is lower-case letters, digits and hyphens

### Requirement: Translating the pointer facts
`e.PointerType()`, `e.Button()` and `e.Buttons()` SHALL translate to the
event view's `pointerType`, `button` and `buttons`, also in a handler of
`on.Window` or `on.Document`.

#### Scenario: Pen only
- **WHEN** `func(e Event) { if e.PointerType() == "pen" { n.Set(e.Buttons()) } }` is translated
- **THEN** the output reads `e.pointerType()` and `e.buttons()`

### Requirement: Translating ShowPopoverAt
`r.ShowPopoverAt(anchor)` on a ref or on `ElementByID(id)`, with `anchor`
a ref or `ElementByID(id)`, SHALL translate to the decoded ref's
`showPopoverAt` with the anchor's decoded ref.

#### Scenario: Menu beside its button
- **WHEN** `func() { menu.ShowPopoverAt(opener) }` is translated
- **THEN** the output calls `menu.showPopoverAt(opener)`

### Requirement: Translating ui.AfterKeyed
`ui.AfterKeyed(key, d, fn)` SHALL translate to
`$.afterKeyed(run$, key, ms, fn)`, with the delay and function rules of
`ui.After` and a key that is a constant string that is not empty.

#### Scenario: Hold after any scroll
- **WHEN** `func() { held.Set(true); ui.AfterKeyed("hold", 3*time.Second, func() { held.Set(false) }) }` is translated
- **THEN** the output calls `$.afterKeyed(run$, "hold", 3000, () => { held.set(false); })`

#### Scenario: Key in a variable
- **WHEN** a handler calls `ui.AfterKeyed(key, time.Second, func() {})` with `key` a variable
- **THEN** generation fails, saying the key is a constant string that is not empty
