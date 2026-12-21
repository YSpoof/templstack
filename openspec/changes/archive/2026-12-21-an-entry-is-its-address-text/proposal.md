# Proposal

## Why

Four units were built without a change of their own.

- Entries: under the History driver a link that changed a followed key and added a
  fragment REPLACED the entry, while the Navigation API driver pushed one; the
  decision compared the address without its followed keys. A normal load
  decides by the address's text alone.
- Option text: an option of a bound select without a `value` took only a
  variable, a field, a constant or an index as its text, though the mark needs
  only an expression that calls nothing, as a checkbox's `disabled?={ cond }`.
- Tests were missing for rules already built: the notes kept per application
  entry, a press that makes room among claimed and released prefetches, a claim
  under the other address form, `checked?={ cond }` and `checked` inside an
  `if` on a radio and a checkbox with `Field`, a hidden `Field` input over a
  `bool`.

## What Changes

- `url-state` MODIFIED "Query pairs are compared by key": an entry is its
  address's text under both drivers (a link or GET form to the address on
  screen as written re-marks and replaces the entry; any other text adds one,
  also when only the order of the pairs, a URL-state key or a key and a
  fragment differ; the address the link asked for decides, not a redirect's;
  `ui.Go` and a mutation's redirect push); the notes of the History driver use
  the same text, with the followed keys' pairs; the same state decides only
  what is fetched. Known difference left as it is: while an application's own
  `pushState` entry is current, a link to exactly that address pushes under the
  History driver and replaces under the Navigation API driver.
- `client-navigation` MODIFIED "Link to the page already shown" (the same rule),
  "A press makes room among visible prefetches" (claimed and released claims),
  "A prefetch sends what its click would send" (a claim under the other address
  form): scenarios for rules already written.
- `client-reactivity` MODIFIED "An option whose value the generator cannot
  follow": the text of an option without `value` is any expression that calls
  nothing; a call is refused with the way out in the message.
- `forms` MODIFIED "Field and ErrorFor are checked at generation" (a hidden
  input over a `bool` with `value=""` is refused; one whose value is bound by a
  string signal or reactive is accepted), "The author's checked on a radio is
  its initial state" and "... on a checkbox ..." (`checked?={ cond }` and
  `checked` in an `if`; receives and function literals in operands of
  `TestTwiceSafe`).

## Impact

`browser/navigateHistory.js`, `browser/urlState.js` (`entryAddress` lost its
`keys`), `internal/templgen/boundselect.go`, `internal/templgen/forms.go`,
`docs/navigation.md`, `docs/urlstate.md`, `docs/bindings.md`,
`docs/formfields.md`. Specification only: no code is changed here.
