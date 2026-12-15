## MODIFIED Requirements

### Requirement: Forwarded marker built at the spread
A forwarded handler or trigger SHALL encode its captures, and record them in
the page's signal table, only when its spread is rendered; the check of its
captures, a signal of another render among them, SHALL stay where the caller
writes it. A signal outside every shard that only markers never spread
capture SHALL not reach the page; a signal made inside a shard reaches it in
any case.

#### Scenario: Signals of a handler never spread
- **WHEN** a caller forwards `on.Click(func() { note.Set("read") })` to a component that writes `if show { <button { attrs... }> }`, no other marker captures `note`, and the page renders with `show` false
- **THEN** the page's signal table has no entry for `note`; with `show` true it has one
