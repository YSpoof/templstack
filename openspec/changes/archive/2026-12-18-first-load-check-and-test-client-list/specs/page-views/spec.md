## ADDED Requirements

### Requirement: The first-load check renders with the page's query
The development check of a first load SHALL render the view with the page's
query as the address carries it, so that URL state (`Query`, `QueryFlag`) and
what is bound to it start from the same values as the server's render did:
a bound control's value or checked, a condition on the state, a text and an
island's argument, whether the query is present, absent, empty or hostile. A
page that agrees with its server render SHALL report nothing.

#### Scenario: A search page
- **WHEN** the check renders a view that binds `Query(ctx, "q", "")` to a search input, shows it in a text, a `hidden` attribute and an island's argument, for `?q=test`, no query, `?q=` and `?q=%22%3C%26%C3%A9+a%20b`
- **THEN** it reports neither a difference nor a failure of the view (`browser` `blockPage.test.mjs`: `URL state starts from the page's query: a bound input, a condition and an island's argument agree`)

### Requirement: Bound controls in the pages coherence suite
The pages coherence suite SHALL hold pages that bind every control kind
(text, search, textarea, select, checkbox, number, radio group, `details`) to
URL state, a debounced search input to URL state with live shards and a
procedure's form, and controls to storage signals, a snapshot and states
initialised from expressions, rendered with the query absent, present, empty,
repeated and hostile: the view SHALL write the server's region for each.

#### Scenario: Controls bound to URL state
- **WHEN** `/bindquery` renders with no query, with every parameter, with every parameter empty, with hostile values and with repeated or malformed ones, and `/bindsearch` with no query, `?q=test`, `?q=` and a hostile one
- **THEN** the view's region equals the server's, with the same reads and state identities (`internal/coherence/pages` `TestPagesCoherence`)

#### Scenario: Storage, snapshot and expression states
- **WHEN** `/bindstorage` renders
- **THEN** the view writes the initials of its storage signals, snapshot and expression states as the server does (`internal/coherence/pages` `TestPagesCoherence`)
