# Spec Delta

## ADDED Requirements

### Requirement: Shard handles in a view
A page's view SHALL hold a shard's handle (`ui.Shard0` to `ui.Shard3`) of its
package, or one another package exports, as it holds a resource, a procedure or
a stream: `Refresh` in a handler, `Pending()` and `Failed()` read in the
template, the handle passed to a component, a shard that a component of the
view's package reads as a hidden handle. The view SHALL name a shard of its own
package by the name its declaration gives, as `a component's form` does, and
that reaches every instance of the shard on the page, the islands the view
placed included; a view that cannot read the declaration SHALL stop with the
message of a component's form.

#### Scenario: Handles in a view
- **WHEN** `Home` refreshes `panel` and reads `results.Pending()`, `results.Failed()`, `rows.Failed()` (assigned in `init`), places `results.Defer(q, nil)` and `panel.Component()`, passes `results` to `busy` and calls `spinner` and `kit.Status`, which reads `kit`'s unexported shard
- **THEN** `Home` has a view with no stop and its generated files type-check (`internal/templgen` `TestShardHandles`)

#### Scenario: The case page
- **WHEN** the case page `/shardhandles` renders on the server and its view in the browser
- **THEN** each page region, with the state identities, equals the server's (`internal/coherence/pages` `TestPagesCoherence`, page `/shardhandles`)
