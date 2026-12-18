## RENAMED Requirements

- FROM: `### Requirement: The connection sets no cookie`
- TO: `### Requirement: The connection's answer carries the cookies of its checks`

## MODIFIED Requirements

### Requirement: The connection's answer carries the cookies of its checks
The chain runs of a connect, one per live shard, live resource and server
event it lists, SHALL be runs of one HTTP request: they SHALL share the
connection's request record, so that a later run reads the cookies an earlier
one set (`ui.Cookie`), the session it started (`ui.Session`) and the values
`ui.OncePerRequest` kept. Every check SHALL run before the connection's answer
header, which SHALL carry the cookies of every run, a refusing run's included:
those set with `ui.SetCookie` or by starting or ending a session, and the
`Set-Cookie` lines the runs add to their writers, of which only the last of
each cookie, a name with its path and domain, SHALL be kept, before the
record's own cookies, so that a name set both ways ends with the record's
value. A run that panics, whose audience function fails or whose chain
answers 500 or above SHALL leave its item out and send none of its own
cookies, but a deletion of the session cookie, which SHALL be sent so a
sign-out is never undone, and the cookies set inside a `OncePerRequest`
function that returned, which stay with the kept value. A session ended by a
check SHALL leave every item on the connection, the answer deleting the
session cookie. What a chain hands on after its run ended (a
`http.TimeoutHandler` past its deadline) SHALL be ignored. Header lines of a
run other than `Set-Cookie` SHALL go nowhere.

#### Scenario: Middleware renews the session
- **WHEN** a middleware calls `ui.StartSession` on every request it hands on and a page connects
- **THEN** the connection's answer sets the new session cookie, once (`ui` `TestLiveServeCookies`, `TestLiveConnectionSession`)

#### Scenario: Middleware ends the session
- **WHEN** a middleware calls `ui.EndSession` for an expired session during the connect checks
- **THEN** the connection's answer deletes the session cookie (`ui` `TestLiveServeCookies`)

#### Scenario: Runs share the record
- **WHEN** the first run of a connect sets the cookie `seen` and starts a session, and the second run reads them
- **THEN** the second run is on the same record, `ui.Cookie` reads `seen`, `r.Cookie` has none and `ui.Session` is the session started, and the answer sets the cookie and the session once each (`ui` `TestLiveConnectSharesTheRecord`, `TestMiddlewareRunsShareTheRecord`)

#### Scenario: A refusing run and a run that panics
- **WHEN** one item's chain sets a cookie, adds a `Set-Cookie` line and a `WWW-Authenticate` line, ends the session and answers 401, and another's chain sets a cookie, adds a `Set-Cookie` line and panics
- **THEN** both items are left out of the open frame, the answer carries the refusing run's cookies and its `Set-Cookie` line, then the deletion of the session cookie, and nothing of the other run nor the `WWW-Authenticate` line (`ui` `TestLiveConnectRefusedItemCookies`)

#### Scenario: A token refresh at a connect
- **WHEN** a root middleware refreshes an expired access token at a provider that revokes a used refresh token, and a page lists two live shards and two live resources, with and without `OncePerRequest`
- **THEN** with it the provider is asked once, every run hands on the refreshed identity and the answer sets the two new cookies once each; without it the provider is asked once per run, the later runs fail, and every cookie set goes out, each line once (`ui` `TestLiveConnectTokenRefresh`)

#### Scenario: A run that fails after a refresh
- **WHEN** the first listed item's audience function panics, or its chain panics, after the refresh was kept
- **THEN** the item is left out, the other items are on the connection, the provider was asked once and the answer sets the refresh's two cookies once each (`ui` `TestLiveConnectFailedRunKeepsTheRefresh`: `audience panics`, `chain panics`)

#### Scenario: A chain that answers 5xx
- **WHEN** a chain sets a cookie, ends the session, adds a `Set-Cookie` line and answers 502
- **THEN** its item is left out and the answer carries only the deletion of the session cookie (`ui` `TestLiveConnectServerErrorRun`)

#### Scenario: One line per cookie
- **WHEN** a middleware sets a fresh value on every run with `ui.SetCookie` and as `Set-Cookie` lines of two paths, and a page lists the most names
- **THEN** the answer carries one line per cookie, the value of the last run, in the order of their last runs (`ui` `TestLiveConnectOneLinePerCookie`)

#### Scenario: Session ended at connect
- **WHEN** the chain of the second of three live shards, whose audience is the session, ends a carried session
- **THEN** the three shards stay on the connection, the first keeps the audience of the ended session, the others have none, the connection belongs to no session and the answer deletes the session cookie (`ui` `TestLiveConnectSessionEnded`)

#### Scenario: A late hand-on
- **WHEN** a chain hands the check on from a goroutine of its own after its handler returned
- **THEN** its item is left out, the other items stay and the late run's result is ignored (`ui` `TestLiveConnectLateHandOn`)

### Requirement: A connection bound to its session
A connection SHALL record the id of the session its answer leaves the browser
with: the one the cookie of its request carried when it arrived, unless a
chain of its checks started a session, which SHALL be the new one, or ended
it, which SHALL leave none; none when the cookie carried none that is valid.
Its id SHALL be drawn from 16 random bytes for each connection and SHALL
NOT be derived from the session.

#### Scenario: Carried, started and invalid
- **WHEN** a page connects with a session cookie, a page without one connects through a chain that starts a session, and a page connects with a cookie that is not a token
- **THEN** the connections are recorded with the carried session, the session the answer sets and no session (`ui` `TestLiveConnectionSession`)

#### Scenario: Chain that starts a session
- **WHEN** a chain starts a session during the connect checks of a request without a session cookie, and the page updates the connection's names with the cookie the answer set
- **THEN** the update is taken, answered 204 (`ui` `TestLiveConnectSharesTheRecord`)

#### Scenario: Session ended at connect
- **WHEN** a chain ends a carried session during the connect checks
- **THEN** the connection is recorded without a session (`ui` `TestLiveConnectSessionEnded`)

## ADDED Requirements

### Requirement: The checks of a names update send their cookies
An update of a connection's names, a request of its own whose chain runs are
those of one HTTP request as at a connect, SHALL answer with the cookies its
chains set, as the connect's answer does. When its checks start a session, or
end one, so that the session its answer leaves the browser with differs from
the connection's, it SHALL be answered 409 with the session's cookie and
leave the connection unchanged, its names and its session, so that the page
connects again with the session the answer leaves it. An answer that ends a
session SHALL carry `X-Templstack-Live: reconnect`.

#### Scenario: Cookie of an update's chain
- **WHEN** an update adds a live shard whose chain sets the cookie `later`
- **THEN** the update is answered 204 with that cookie, and the connect's answer, which listed the first shard only, set none (`ui` `TestLiveNamesUpdateCookies`)

#### Scenario: Update whose checks start a session
- **WHEN** an update adds a live shard whose chain starts a session
- **THEN** it is answered 409 with the session cookie, the connection keeps its names and has no session, and ending that session leaves no connection of it (`ui` `TestLiveNamesUpdateStartsASession`)

#### Scenario: Update whose checks end a session
- **WHEN** an update adds a name whose chain ends the session the connection carried
- **THEN** the answer carries `X-Templstack-Live: reconnect` and the connection ends with `["reconnect"]` (`ui` `TestLiveNamesSessionEnded`)
