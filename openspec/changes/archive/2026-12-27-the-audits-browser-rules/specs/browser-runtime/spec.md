## MODIFIED Requirements

### Requirement: A kept element is not bound
The runtime SHALL bind no marker on or inside an element whose mark of the
whole form (`Keep()`) carries the token of its render, in a page's first
binding and after a shard's update alike, and SHALL mark no link inside it as
current. In development mode a kept element that contains a marker the walk
binds (an element's, or the comment of a text, an effect, a shard, a block, a
block's rows or the page region) SHALL be reported, in one report per document.
An element whose `data-templstack-keep` lacks the token SHALL be bound as any
other.

#### Scenario: Reactive text inside a kept element
- **WHEN** a page has `<div id="w" { Keep()... }>` holding a reactive text
- **THEN** the text is not bound, and in development mode the console says once that bindings inside a kept element are not bound

#### Scenario: A block, rows or the page region alone
- **WHEN** a kept element holds the comments of a block, of a block's rows or of the page region, and no other marker
- **THEN** in development mode the console says once that bindings inside a kept element are not bound (`browser/test/runtime.keep.test.mjs`: `development reports a kept element that holds a block alone`, `... rows alone`, `... the page region alone`)
