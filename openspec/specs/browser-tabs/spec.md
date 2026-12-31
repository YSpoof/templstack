# browser-tabs Specification

## Purpose

Gives the browser runtime what its work across the open tabs of an origin is
built on: messages between the tabs over `BroadcastChannel` and one tab that
holds a lock by the Web Locks API, both following the back-forward cache.

## Requirements

### Requirement: Messages between the tabs
The runtime's module for messages between tabs SHALL open the
`BroadcastChannel` `templstack:NAME` and send each message as `[1, KIND,
PAYLOAD]`, `1` being the format's version. A message SHALL reach the other open
channels of the name, never the sender. A received message that is not an array
of those three members with the version 1 and a string kind, or that cannot be
read, SHALL be dropped without a report; the payload is untrusted and the caller
SHALL check it. `post` SHALL report whether the message was sent: not for a
payload that cannot be cloned, while the page is hidden, after `close`, or
without a channel. The runtime SHALL open one channel per name and window, since
a second would hear the first.

#### Scenario: Who gets a message
- **WHEN** one of three tabs of a channel posts
- **THEN** the other two get a copy in a later task, the sender and another channel get nothing (`browser/test/tabChannel.test.mjs`: `a message reaches the other tabs of the channel, as a copy, and not the sender`)

#### Scenario: Not a message of the format
- **WHEN** the channel receives values of other shapes, another version, a kind that is no string or a message that cannot be read
- **THEN** none reaches the caller and nothing is reported (`tabChannel.test.mjs`: `what is not a message of this format is dropped without a report`)

#### Scenario: What cannot be sent
- **WHEN** a payload that cannot be cloned is posted, or anything after `close`
- **THEN** `post` returns `false`, the channel still works before `close`, and a closed channel stays closed across the back-forward cache (`tabChannel.test.mjs`: `post returns false for a payload that cannot be cloned and after close`)

### Requirement: A channel and the back-forward cache
A hidden page SHALL close its channel, for good or into the back-forward cache.
A page shown again from the cache SHALL open it again and then call the caller's
`onRestore` once, since what was sent meanwhile is lost; where it cannot open
again, `onRestore` SHALL NOT be called.

#### Scenario: Hidden and shown
- **WHEN** a tab is hidden into the cache, another posts, and the first is shown again
- **THEN** it held no channel while hidden, never gets that message, runs `onRestore` once with the channel open, and hears later messages (`browser/test/tabChannel.test.mjs`: `a hidden page closes its channel; shown from the cache it opens it again and asks once`)

#### Scenario: A channel that cannot open again
- **WHEN** `BroadcastChannel` is gone when the page is shown again
- **THEN** `onRestore` does not run until a later restore opens the channel (`tabChannel.test.mjs`: `a channel that cannot open again after the cache asks nothing, until it can`)

#### Scenario: A plain show
- **WHEN** a page is shown that was not kept in the cache
- **THEN** nothing is restored (`tabChannel.test.mjs`: `a page that goes for good closes its channel, and a plain show restores nothing`)

### Requirement: One tab holds a lock
The runtime's module for locks SHALL request the Web Lock `templstack:NAME` of
the origin, and SHALL tell its caller when the tab begins to hold it and when it
stops: released, hidden, or stolen by another script. It SHALL tell it that it
holds the lock (`onChange(true)`) only in a later task than the call that asks,
and not once the lead, or the wait for it, was given up. It SHALL NOT steal. A
release SHALL give up the lock, or the place in the queue, for good. A hidden
page SHALL give both up, and a page shown again from the back-forward cache
SHALL ask again. A stolen lock SHALL be asked for again. A callback of the
caller that throws SHALL be reported and SHALL NOT end the lock. A background
tab the browser froze may keep its lock and hold it without running: a tab that
waits for the holder needs a timeout of its own.

#### Scenario: The next in line
- **WHEN** three tabs ask for one name and the first closes
- **THEN** none holds it before the grant, then the first, then the second (`browser/test/tabLock.test.mjs`: `one of three tabs leads, and the next takes over when it closes`)

#### Scenario: Released
- **WHEN** a holder and a waiting tab release, also as the lock is granted or inside the callback, and are later hidden and shown
- **THEN** they hold and ask for nothing more (`tabLock.test.mjs`: `release gives the lead up at once, and a waiting tab its place, for good`; `a tab released as its lock is granted never leads and holds nothing`; `release inside onChange ends the lead, or after a theft the asking`)

#### Scenario: Cached and shown again at once
- **WHEN** tabs are hidden into the cache and shown again in one task, also as the lock is granted to them
- **THEN** each waits once, and no old request starts or ends a lead (`tabLock.test.mjs`: `a waiting tab cached and shown again at once waits once, and leads when its turn comes`; `a tab cached and shown again as its lock is granted does not lead by the old request`)

#### Scenario: A stolen lock
- **WHEN** another script steals the lock, also before the holder's callback ran
- **THEN** the holder stops holding it, the next tab takes over when the lock is free, the robbed one waits behind, and nothing is reported (`tabLock.test.mjs`: `a stolen lock ends the lead; the next tab takes over, and the robbed one waits behind`; `a lock stolen as it is granted, before its callback ran, is a theft, not a browser without locks`)

#### Scenario: A callback that throws
- **WHEN** the callback throws as the tab gets the lock
- **THEN** the error is reported and the tab keeps the lock (`tabLock.test.mjs`: `an onChange that throws is reported and keeps the lead`)

### Requirement: Browsers without the APIs
Neither module SHALL throw into its caller for a browser that lacks its API or
refuses it. Without a `BroadcastChannel`, or when its constructor throws, the
channel SHALL send and receive nothing. Without a lock manager, or when a
request is refused, every tab SHALL be told that it holds the lock, in a later task,
and not once it gave the lead up. Each
problem SHALL be reported once per window, in development mode only, with its
cause when there is one.

#### Scenario: No channel
- **WHEN** `BroadcastChannel` is absent or refused and a page opens two channels, is hidden and shown
- **THEN** `post` returns `false`, `onRestore` never runs, and one error is reported in development and none outside it (`browser/test/tabChannel.test.mjs`: `a BroadcastChannel that is absent: the channel is inert, said once in development`, and the same for `throws`)

#### Scenario: No lock
- **WHEN** `navigator.locks` is absent or a request is refused
- **THEN** every tab holds the lock, gives it up while cached and after `release`, and development mode says why once per tab (`browser/test/tabLock.test.mjs`: `locks absent: every tab leads, said once in development and never outside it`, and the same for `refused`)

#### Scenario: Told in a later task
- **WHEN** a tab asks for a lock where `navigator.locks` is absent or refuses
- **THEN** it does not lead as the call returns nor after its microtasks, and is told once later (`browser/test/tabLock.test.mjs`: `locks absent: the lead is told once, in a later task`, and the same for `refused`)

#### Scenario: Given up before it is told
- **WHEN** such a tab releases, is hidden or closes before it is told, and another is hidden and shown again before it is told
- **THEN** the first is never told, and the second once (`tabLock.test.mjs`: `locks absent: a tab released or hidden before it is told never leads`, `locks absent: a tab cached and shown again before it is told is told once`, and the same for `refused`)
