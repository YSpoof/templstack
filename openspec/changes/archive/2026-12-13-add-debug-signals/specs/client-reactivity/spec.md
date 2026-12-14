# Spec Delta

## ADDED Requirements

### Requirement: Seeing the page's state
In development mode a template SHALL be able to show the page's signals and
derived values with their current values through `@debug.Signals()`.

#### Scenario: Counter
- **WHEN** a development page with `{{ count := State(ctx, 0) }}`, a button that adds one and `@debug.Signals()` is clicked twice
- **THEN** the list shows `0 i = 2`
