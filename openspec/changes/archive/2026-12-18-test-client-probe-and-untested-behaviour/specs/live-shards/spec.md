## MODIFIED Requirements

### Requirement: A changed session remakes the connection
An answer whose request started a session, or ended one the request carried,
SHALL carry `X-Templstack-Live: reconnect`, whatever its status. A page that
receives it on the answer of a runtime request, or of a page fetched in
place, SHALL close its live connection and connect again once, also when
its names did not change, and SHALL retry names refused before. The live
connection's own answer SHALL NOT make it again.

#### Scenario: Sign-in by a form in place
- **WHEN** a signed-out page with `pay.status` signs in as `a1` through a form the runtime submits, and `ui.InvalidateFor(payment, "a1")` is called afterwards
- **THEN** the form's answer carries `X-Templstack-Live: reconnect`, the page connects again, and the frame for `a1` reaches it

#### Scenario: Sign-out by a navigation in place
- **WHEN** a page of `a1` follows a link whose page ends the session and redirects in place to a page with the same live names
- **THEN** the page connects again, and a frame for `a1` no longer reaches it

#### Scenario: Session ended by the connect checks
- **WHEN** a chain ends a carried session while a page connects
- **THEN** the connection's answer carries the header and the page does not connect again for it

#### Scenario: A connect that starts a session
- **WHEN** a connect's chain starts a session, ends a session its request carried, ends none, or only reads the session
- **THEN** the first two answer with `X-Templstack-Live: reconnect` in the header before the open frame, the first with the session's cookie (`Max-Age=3600`), and the last two carry no such header (`ui` `TestLiveConnectSessionHeader`)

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

#### Scenario: Update whose checks end a session: the status
- **WHEN** an update names an event whose chain ends the session the connection carried
- **THEN** it is answered 409 with `X-Templstack-Live: reconnect`, and the connection writes `["reconnect"]` (`ui` `TestLiveNamesSessionEndedStatus`)
