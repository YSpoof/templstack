## ADDED Requirements

### Requirement: Messages from the page to the own worker
A handler SHALL be able to send a string to the application's own worker
(`ui.Worker{Source}`) with `ui.PostToWorker`, which the worker receives
as the `data` of a `message` event. The built-in worker SHALL ignore such
messages.

#### Scenario: Worker answers
- **WHEN** a page's handler calls `ui.PostToWorker("ping")` and the own worker answers each `message` with a broadcast of `pong:` and the data
- **THEN** the page hears `pong:ping`
