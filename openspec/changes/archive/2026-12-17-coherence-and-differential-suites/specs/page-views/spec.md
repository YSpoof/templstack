## ADDED Requirements

### Requirement: Each marker names the state the view's marker names
The pages coherence suite SHALL compare, for each marker of the server's page
region and of the view's markup, in the markup's order (a reactive text, an
effect, a block's start, a `data-ts-REF` marker, a binding), the identities of the
signals its payload captures, not only the identities of the region as sets: a
view whose two states took each other's identity SHALL fail the suite, since a page
refresh, a kept element and a shard's request pair state by identity. The
driver SHALL list, per marker in the markup's order, the identities its entry
captures, sorted, and the suite SHALL compare them with those the server's payloads
name (`markerSignals`), the derived values of the page's table counted.

#### Scenario: Two states that took each other's identity
- **WHEN** the markers of a region are read (`data-ts-ab12.0` capturing `0:0`, `.1` capturing `0:2`, a reactive text capturing `0:1` and a derived value, a model binding capturing `0:1`, an effect capturing none, a handler capturing `0:0`, a block capturing `0:3`), and a view whose states `0:0` and `0:1` swapped is read
- **THEN** the markers' signals are `[[0:0] [0:2] [0:1] [0:1] [] [0:0] [0:3]]` for the server's and differ for the swapped view, where `sameIDs` of the sets agrees (`internal/coherence/pages` `TestMarkerSignals`)

#### Scenario: Every case page
- **WHEN** the suite renders each case page in development and its view in Node
- **THEN** the signals of each marker, in order, are equal in the view and the server (`internal/coherence/pages` `TestPagesCoherence`)
