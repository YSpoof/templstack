# Spec Delta

## ADDED Requirements

### Requirement: Debug list component
`@debug.Signals()` of package `github.com/yspoof/templstack/rx/debug` SHALL
render `<pre class="templstack-debug" data-ts-debug="TOKEN signals"></pre>` when the
application runs in development mode (`TEMPLSTACK_DEV=1`) and SHALL render
nothing otherwise.

#### Scenario: Production
- **WHEN** a page with `@debug.Signals()` is rendered without `TEMPLSTACK_DEV=1`
- **THEN** its HTML holds no trace of the component
