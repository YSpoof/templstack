## MODIFIED Requirements

### Requirement: Planned reconnects are not failures
A reconnect after `["reconnect"]` SHALL start without a wait and SHALL
write nothing to the console and dispatch no failure event. Only when the new
connection fails SHALL it count as a lost connection. A `["reconnect"]` that
ends a connection right after another reconnect end, with no other end and no
frame after the open one between, SHALL wait as after a loss (1 s doubling to
the bound, plus up to a tenth), so that a server that answers every
connection with it does not get a connection per round trip; any other frame
after the open one (a ping included) or any other end SHALL make the next
reconnect immediate again.

#### Scenario: Maximum age reached
- **WHEN** a connection receives `["reconnect"]`, a frame is written for one of its names, and the new connection opens
- **THEN** the console holds nothing new, and exactly that shard renders again once

#### Scenario: Reconnect frames in a row
- **WHEN** each new connection receives `["reconnect"]` right after its open frame
- **THEN** the first reconnect connects at once and the following ones wait 1, 2, 4, 8, 16, 30 and 30 s (`browser` `live.reconnectLoop.test.mjs`: `consecutive reconnect frames wait doubling to the bound, the first at once`)

#### Scenario: No connection per round trip
- **WHEN** a server sends `["reconnect"]` right after every open frame, ten times
- **THEN** at most three connections are made without a wait (`browser` `live.reconnectLoop.test.mjs`: `reconnect frames right after each open do not make a connection per round trip`)

#### Scenario: Another frame resets the wait
- **WHEN** a connection receives a `["ping"]` or a refresh frame after its open frame and then `["reconnect"]`, after a reconnect that waited
- **THEN** the next connection is made at once (`browser` `live.reconnectLoop.test.mjs`: `a frame after the open one makes the next reconnect frame immediate again`)
