## ADDED Requirements

### Requirement: The live connection tells what a live shard's guard said of the session
The answer to a live connection's request (the 200, also when other names are
kept) and the answer to an update of its names (the 204, or the 409 of checks
that started or ended a session) SHALL carry `X-Templstack-Session` when the
chain run of a listed live shard refused it and set that header to `gone` or
`gone refresh` (`ui.SessionGone`, capability `sessions`): `gone refresh` when
any such run said so, else `gone`. The run of a server event or of a live
resource, a run that handed the request on, a run that panicked or answered
500 or above, a name the server does not know and any other value of the
header SHALL contribute nothing.

When another answer ended or replaced the connection's session while the
checks ran, the answer SHALL NOT carry the header: the guards judged a
session the browser no longer has, and the page connects again and is told
then. A session ended after that, before the answer is sent, SHALL take the
header off a connect that keeps no name, then answered without a frame, and
off an update refused because its connection ended. A session the checks
themselves ended SHALL NOT silence it. An update's answer SHALL also be
without it when its connection is meanwhile to end for another cause, its
queue of events full.

This protects only a session of `ui.StartSession`, ended in the same process,
on a connection that process holds: the framework SHALL drop nothing for a
session cookie of the application's own, for a shard that polls or for a
connection another process holds, so such a guard passes `refresh` only for a
session it can tell expired or lost from one it signed out. A session that ends later still, or
under a connect that keeps another name, MAY leave the header on the answer.

#### Scenario: A refused live shard
- **WHEN** a page connects and the guard of its live shard calls `ui.SessionGone` and answers 401 or a 303, alone or beside a public shard that is kept
- **THEN** the 200 answer carries what the guard said (`ui` `TestSessionGoneLiveConnect`: `401`, `303`, `refresh`, `beside a kept shard`)

#### Scenario: Two guards
- **WHEN** of two refused live shards one says `gone` and the other `gone refresh`, in either order of the names
- **THEN** the answer carries `gone refresh` (`ui` `TestSessionGoneLiveConnect`: `refresh first of two`, `refresh second of two`)

#### Scenario: Runs that say nothing
- **WHEN** the chain does not call `ui.SessionGone`, calls it and hands on, writes another value, panics or answers 500 after the call, or is that of a server event or a live resource, or the name is unknown
- **THEN** the connection's answer carries no `X-Templstack-Session` (`ui` `TestSessionGoneLiveConnect`: `not said`, `handed on`, `another value`, `panic`, `500`, `event`, `resource`, `unknown name`)

#### Scenario: The session replaced during a connect
- **WHEN** another answer replaces the connection's session while its guard runs, and then the page connects again
- **THEN** the first answer carries no header and the second `gone refresh` (`ui` `TestSessionGoneLiveSessionReplaced`)

#### Scenario: A guard that writes nothing
- **WHEN** the guard of a live shard calls `ui.SessionGone(w, true)` and returns without writing or handing on
- **THEN** the shard is refused and the answer carries `gone refresh` (`ui` `TestSessionGoneLiveConnect`: `nothing written`)

#### Scenario: A guard that ends the session at a connect
- **WHEN** the guard ends the carried session, calls `ui.SessionGone(w, true)` and answers a 303
- **THEN** the answer carries `gone refresh`, `X-Templstack-Live: reconnect` and the session cookie's deletion, with an open frame that keeps nothing and no frame after it (`ui` `TestSessionGoneLiveConnectEndsSession`)

#### Scenario: The session replaced before the answer is sent
- **WHEN** another answer replaces the session after the checks, when the header is already set, during a connect that keeps no name or an update
- **THEN** the connect is answered 200 without a frame and the update 409, both without the header (`ui` `TestSessionGoneSessionReplacedLate`: `connect`, `names`)

#### Scenario: An update of the names
- **WHEN** an update adds a live shard whose guard refuses it and says `gone` or `gone refresh`, or says nothing, or adds only a server event whose guard says `gone refresh`
- **THEN** the 204 carries the shard's guard's word, and nothing in the other two cases (`ui` `TestSessionGoneLiveNames`: `shard`, `shard, refresh`, `shard, not said`, `event`)

#### Scenario: An update whose guard ends the session
- **WHEN** an update's guard ends the connection's session, says `gone refresh` and answers a 303
- **THEN** the update is answered 409 with `gone refresh` (`ui` `TestSessionGoneLiveNames`: `the guard ends the session`)

#### Scenario: The session replaced during an update
- **WHEN** another answer replaces the connection's session while an update's guard runs
- **THEN** the update is answered 409 without the header (`ui` `TestSessionGoneLiveNames`: `another answer replaces the session`)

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
run other than `Set-Cookie` SHALL go nowhere, but for what a refusing live
shard's run says of the session in `X-Templstack-Session` ("The live
connection tells what a live shard's guard said of the session").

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
