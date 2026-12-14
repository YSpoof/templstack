## ADDED Requirements

### Requirement: A kept element is not bound
The runtime SHALL bind no marker on or inside an element whose mark of the
whole form (`Keep()`) carries the token of its render, in a page's first
binding and after a shard's update alike, and SHALL mark no link inside it as
current. In development mode a kept element that contains a marker SHALL be
reported once per document. An element whose `data-templstack-keep` lacks
the token SHALL be bound as any other.

#### Scenario: Reactive text inside a kept element
- **WHEN** a page has `<div id="w" { Keep()... }>` holding a reactive text
- **THEN** the text is not bound, and in development mode the console says once that bindings inside a kept element are not bound
