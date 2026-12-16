## ADDED Requirements

### Requirement: Elements whose inline handler changes
An element whose response has an inline event handler attribute (a name
starting with `on`, in no namespace) that the element lacks or holds with
another value SHALL NOT be kept: writing a handler is a Trusted Types sink.
An element that only loses a handler SHALL be kept, the attribute removed.
A whole `Keep()` mark SHALL override this, as "Kept elements" says.

#### Scenario: Changed inline handler
- **WHEN** unkeyed rows hold `<button onclick="del(1)">` and the response, after a delete, renders `<button onclick="del(2)">` at that place, under `require-trusted-types-for 'script'; trusted-types templstack`
- **THEN** the row is kept, the button from the response replaces the old one, no handler attribute is written, and a field typed into elsewhere in the shard keeps its text and focus

#### Scenario: Handler removed
- **WHEN** a kept position holds `<button onclick="x()">` and the response renders `<button>`
- **THEN** the button is kept and its `onclick` removed
