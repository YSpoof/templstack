## ADDED Requirements

### Requirement: A stream cannot refresh anything
A stream's answer carries values only. `cx.Refresh` of a shard, `cx.Refresh`
of a resource and `cx.RefreshPage` called inside a stream function SHALL each
end the stream as failed, once the function returns: the body ends with
`["fail"]`, no `X-Templstack-Refresh`, resources or page-refresh header is
written, the log holds `ui: stream failed` with the stream's name and the
message `cx.Emit and cx.Refresh are not supported in a stream` (for a shard or
a resource) or `cx.RefreshPage is not supported in a stream`, and the error
hook SHALL be told once with kind `stream`, the stream's name and status 200.

#### Scenario: Refresh of a shard
- **WHEN** a stream calls `cx.Refresh` of a shard and returns
- **THEN** the body is `["fail"]`, no refresh header is written, the log names the stream and `cx.Emit and cx.Refresh are not supported in a stream`, and the hook is told with kind `stream` and status 200 (`ui` `TestStreamRefreshFails`, case `uiStreamTest.refresh`)

#### Scenario: Refresh of a resource
- **WHEN** a stream calls `cx.Refresh` of a resource and returns
- **THEN** the answer is as for a shard's refresh (`ui` `TestStreamRefreshFails`, case `uiStreamRefreshTest.resource`)

#### Scenario: Refresh of the page
- **WHEN** a stream calls `cx.RefreshPage` and returns
- **THEN** the body is `["fail"]`, no refresh header is written, the log names the stream and `cx.RefreshPage is not supported in a stream`, and the hook is told with kind `stream` and status 200 (`ui` `TestStreamRefreshFails`, case `uiStreamRefreshTest.page`)
