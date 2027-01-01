## ADDED Requirements

### Requirement: Another visitor's live connection locks the page when it brings content
Where the answer to a live connection's request says `changed`, the page SHALL
be marked, and before the first `event` or `value` frame read over that
connection is delivered it SHALL count as holding another visitor's content
(capability `browser-runtime`, "A page with another visitor's content sends no
act"). The frame that
locks the page SHALL mark it `changed`, in place of a guard's `gone`; a later
frame SHALL leave the mark as it is. The answer alone SHALL NOT lock the page: the other frames carry no
content, and the requests they cause are answered and marked themselves. The
answer to an update of the connection's names is a part's answer, and a marked
one locks the page. A
connection of the page's own visitor, and one asked for before a page of another
tag was shown, SHALL lock nothing.

#### Scenario: The answer alone
- **WHEN** the connection is made again for another visitor while a renewal of the page's session is under way, and no frame follows
- **THEN** the page takes the renewal's tag, acts on and loses the mark (`browser/test/visitor.mixed.test.mjs`: `a live connection of another visitor: its answer alone locks nothing`)

#### Scenario: An event or a value
- **WHEN** such a connection brings a server event or a stream's value, before or after the renewal's answer
- **THEN** it is delivered, the page sends no act and keeps its old tag (`visitor.mixed.test.mjs`: `a live connection of another visitor: its first event frame locks the page, before and after a renewal`, `... value frame ...`)

#### Scenario: The page's own, or an old one
- **WHEN** the connection is the page's own visitor's, or was marked before a page of another tag was shown
- **THEN** its frames lock nothing (`visitor.mixed.test.mjs`: `a live connection of the page's own visitor locks nothing, nor one from before another visitor's page`)

#### Scenario: A guard's word after the lock
- **WHEN** a guard says `gone` on the locked page and another event comes
- **THEN** the mark stays `gone` (`visitor.mixed.test.mjs`: `a guard's word on a locked page stays as more frames come over the live connection`)

## MODIFIED Requirements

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
checks ran, the answer SHALL NOT carry the guards' word (it may carry the
`changed` of capability `sessions`, "A read of another visitor's page is served
and marked"): the guards judged a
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
