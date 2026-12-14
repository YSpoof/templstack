## ADDED Requirements

### Requirement: Kept elements
An element with an `id` or a `data-templstack-key` that a template marks with
`{ Keep()... }` SHALL be left as it is, with its subtree, when a shard's
answer has an element with the same key, name and namespace that the answer's
template marks with `Keep()` too, among siblings whose keys do not repeat. No
attribute of it SHALL be written and no child changed; the answer's version
SHALL be dropped. This SHALL hold for a `script`, an `iframe` and an element
hosting a shadow root as well.

#### Scenario: Playing video
- **WHEN** a shard holds `<video id="intro" { Keep()... }>` and renders again with the same element
- **THEN** the video element is the same node, still playing, and its sibling shows the new content

#### Scenario: Empty key
- **WHEN** a kept element's key is `data-templstack-key=""`
- **THEN** it follows the answer like any element

#### Scenario: Answer drops the mark
- **WHEN** the answer's element with that `id` is not marked with `Keep()`
- **THEN** the element follows the answer

#### Scenario: Frame with another source
- **WHEN** a kept `iframe` is answered with the same kept `iframe` whose `src` differs
- **THEN** the old frame stays, with its document, and nothing is loaded

### Requirement: The mark carries the render's token
`Keep()` SHALL write `data-templstack-keep` with the token of the render that
wrote it, followed by the names of the list form. The runtime SHALL count a
mark only when it carries the token of the render it came with (the page's
when the page is bound, the answer's on the answer's side of an update), and
SHALL ignore any other `data-templstack-keep`, reporting it once in
development mode.

#### Scenario: Planted mark
- **WHEN** user HTML in a shard writes `<div id="player" data-templstack-keep>` and a later answer renders the server's own `#player` with `Keep()`
- **THEN** the planted element is not kept: the server's element is shown

#### Scenario: Plain attribute in a template
- **WHEN** a template writes `data-templstack-keep` as a plain attribute instead of `Keep()`
- **THEN** the element is bound and updated as any other, and in development mode the console says to write `Keep()`

### Requirement: Verified elements are remembered
The runtime SHALL remember each element whose mark it verified, also when it
moves, and SHALL keep an element only when the element on the page has a
verified mark, unchanged since, and the answer's mark verifies against the
answer's token.

#### Scenario: Mark of another render
- **WHEN** an answer's element carries the mark with the page's token instead of the answer's
- **THEN** it is not kept, and the visitor's element follows the answer

### Requirement: Kept attributes
An element marked with `{ Keep("class", ...)... }` SHALL be updated in place
as usual, except that each listed attribute SHALL keep the value, or the
absence, it has on the visitor's element, when that element has a verified
mark too. The list SHALL be the answer's element's. An element the update
would replace SHALL be replaced, the list notwithstanding.

#### Scenario: Toggled class
- **WHEN** a script set `class="open"` on `<nav id="menu" class="closed" { Keep("class")... }>` and the shard renders again with new links
- **THEN** the menu keeps `class="open"` and shows the new links

#### Scenario: Removed attribute stays removed
- **WHEN** the visitor's element lacks a listed attribute that the answer has
- **THEN** the element still lacks it after the update

### Requirement: Names a list keeps
`Keep` SHALL take only `class`, `hidden`, `open`, names starting with `aria-`
but `aria-current`, and names starting with `data-` but every name starting
with `data-ts` or `data-templstack`, each written as a string constant in
lower case. `templstack generate` SHALL refuse any other name with an error
at its position; a mark that holds one anyway (written by Go code) SHALL have
it ignored by the runtime, and reported once per shard in development mode.

#### Scenario: Refused name
- **WHEN** a template writes `{ Keep("href")... }`
- **THEN** `templstack generate` fails with an error at the name that says which names Keep keeps
