## ADDED Requirements

### Requirement: A guard says that a request came without a session
`ui.SessionGone(w, refresh)` SHALL set the header `X-Templstack-Session` of
`w` to `gone`, or to `gone refresh` when `refresh` is true, and SHALL do
nothing else: it writes no status and no body. The framework SHALL NOT set
that header without a guard's call: no status and no redirect makes it. An
ordinary answer SHALL carry the header as the guard set it, whatever the
guard answers with: the answer to a shard, a resource or a procedure, its
`http.Redirect` turned into the runtime's redirect answer (204 with
`X-Templstack-Redirect`) included, and a page's error page or redirect,
answered as a document or to a navigation in place, whatever its status, a
5xx included; a guard that writes nothing leaves the empty 200 with it. What
the answers of the live connection carry is in capability `live-shards`.

A guard that answers a 5xx, as for a session store that fails, or that hides
a page's existence behind a 404, is not to call it: the framework SHALL NOT
take the header back from an ordinary answer.

#### Scenario: The call
- **WHEN** `ui.SessionGone` is called with `refresh` false, and with it true
- **THEN** the writer's header is `X-Templstack-Session: gone`, and `gone refresh`, and no answer was written (`ui` `TestSessionGoneHeader`)

#### Scenario: Runtime requests
- **WHEN** the middleware of a shard, a resource or a procedure calls it and then answers with `http.Error`, a 303, `ui.ErrorPage` or the framework's plain error answer, each with status 401 or 303
- **THEN** the answer carries the guard's value, and the 303 is answered 204 with `X-Templstack-Redirect: /login` (`ui` `TestSessionGoneEndpoints`)

#### Scenario: A page's guard
- **WHEN** a page's middleware calls `ui.SessionGone(w, true)` and then answers an error page or a 303, to a document request or a navigation in place
- **THEN** the answer carries `gone refresh` (`ui` `TestSessionGonePages`)

#### Scenario: Nothing written
- **WHEN** a shard's middleware calls `ui.SessionGone(w, false)` and returns without writing or handing on
- **THEN** the answer is an empty 200 with `gone`, and the shard did not run (`ui` `TestSessionGoneNothingWritten`)

#### Scenario: No call
- **WHEN** the same guards answer without calling it
- **THEN** no answer carries `X-Templstack-Session` (`ui` `TestSessionGoneEndpoints`, `TestSessionGonePages`)
