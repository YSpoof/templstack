## MODIFIED Requirements

### Requirement: Other connections of a changed session
An answer that carries `X-Templstack-Live: reconnect`, unless it is a live
connection's own, SHALL write `["reconnect"]` to every open connection of
this process whose connect carried the session the request carried, and
end it. Other processes SHALL stay bounded by the maximum connection age.

A connection SHALL count as one of the session its request's cookie carried
from the request's arrival, before its body is read. When such an answer ends
that session or starts it anew before the connection's checks end, the server
SHALL write `["reconnect"]` right after the open frame and end it. When such a
connection kept none of the names it listed, the server SHALL instead end the
answer without any frame: the page takes that for a lost connection and
connects again, where an open frame without names would refuse it for good.

#### Scenario: Sign-out in another tab
- **WHEN** two tabs of one session hold connections and a third request of that session ends it
- **THEN** both connections receive `["reconnect"]` and end, and a connection of another session receives nothing

#### Scenario: Session ended during the checks
- **WHEN** another request ends the session while a connection that carried it is at its checks
- **THEN** the connection receives `["reconnect"]` right after its open frame and ends, and a connection made after that stays open (`ui` `TestLiveSessionEndedDuringChecks`)

#### Scenario: Session ended while the body arrives
- **WHEN** a connect request's body has not arrived, another request ends the session its cookie carried, and the body then arrives
- **THEN** the connection receives its open frame and then `["reconnect"]` (`ui` `TestLiveSessionEndedDuringBody`)

#### Scenario: A session ended and no name kept
- **WHEN** another request replaces the session while a connection is at its checks, which then keep none of its names, and the page connects again
- **THEN** the first answer is 200 without any frame and the next one is the open frame that keeps nothing (`ui` `TestLiveSessionEndedDuringChecksKeepsNothing`)

#### Scenario: An answer without a frame is a loss
- **WHEN** the answer of a page's connection ends before any frame
- **THEN** the page's live state is `lost` (`browser/test/live.test.mjs`: `a line over 4 KiB without its end, a bad first frame or 45 s of silence end the connection as lost`)
