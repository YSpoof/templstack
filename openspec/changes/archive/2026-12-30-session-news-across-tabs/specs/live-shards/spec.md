## ADDED Requirements

### Requirement: News of a session change between a browser's tabs
The runtime of a page SHALL open the channel `templstack:session` between the
tabs as it starts ("Messages between the tabs", capability `browser-tabs`).
A message of it SHALL be `[1, "session", {id, tag}]`: `id` 32 lower-case
hexadecimal digits of 16 random bytes, new for each message; `tag` null, or
the visitor's tag of a page: 16 lower-case hexadecimal digits, or `""` for a
page that names no visitor. A tab SHALL send news with the tag null for each
answer of the server that carries `X-Templstack-Live: reconnect`, whatever
its status, be it the answer to a request of the runtime or a page of its
build fetched in place. It SHALL NOT send for the answer of
`POST /_templstack/live`, nor for the answer to a flagged request ("Requests
whose answers are no news").
A tab SHALL also send news as its document starts, with the tag of the
visitor the page was rendered for ("Pages name their visitor", capability
`snapshots`), since no script sees the answer of a document load; a page a
shared cache may keep (tag `?`) SHALL send none then. A page without live
parts sends as any other.

#### Scenario: A sign-in by an answer
- **WHEN** one of three tabs gets an answer that says the session changed
- **THEN** the two others take it as news, and nothing comes back to the sender (`browser/test/sessionNews.test.mjs`: `an answer saying the session changed makes the other tabs connect again and ask every live part`)

#### Scenario: A document starts
- **WHEN** the runtime boots on a page rendered for a visitor, with no live part on it, and then gets an answer that says the session changed
- **THEN** it sent the page's tag and then a null one (`sessionNews.test.mjs`: `boot tells the other tabs the page's visitor, with no live part on it`)

#### Scenario: A page of a shared cache
- **WHEN** a tab starts on a page of tag `?`, and another on a page of a visitor
- **THEN** the first sends nothing and the second one message, `[1, "session", {id, tag}]` with an id of 32 hexadecimal digits (`sessionNews.test.mjs`: `a page from a shared cache sends no tag, and knows none`)

#### Scenario: The live connection's own answer
- **WHEN** the answer of `POST /_templstack/live` says the session changed
- **THEN** nothing is sent (`sessionNews.test.mjs`: `a tab never sends for a message, nor for its live connection's own answer`)

#### Scenario: A page without live parts
- **WHEN** a page with no live shard gets an answer that says the session changed
- **THEN** it sends news that another tab acts on (`sessionNews.test.mjs`: `a page without live parts sends, and does nothing for news`)

### Requirement: Requests whose answers are no news
A request of the runtime SHALL be flagged when a change of the session that
every tab is told of, by news or by an answer of its own, is all that causes
it, so that its answer sends no news: the ask of a live shard or live resource
for news; what a member asks as a connection made again for that change opens,
also one made again because the server no longer knew the connection a stream
attached to; in the content of an answer to a flagged shard request, the first
load of a deferred or lazy shard, the ask of a live shard or resource that
joins or is filled with another generation than known, or that had failed, and
the first frame of the name of such a part until the next `ping`; a resource
set first read while an answer to a flagged request, a shard's or a live
resource's, is put in place, or in the update its values cause, one read with
a value such an answer brought included; the attach of a restarting stream
that its own last attach caused (capability `browser-runtime`, "Planned ends
restart quietly"); and an update of the connection's names,
unless a change of the page's own shares it. A retry SHALL keep the flag. A
request that several causes share SHALL be flagged only when every one of them
is, whatever their order, so a change the tab's own request notices first is
always told. A read by the page of a set already queued, outside such an
answer, is one more cause of its request. A cause SHALL end with the request it asked for, or with the
answer that settled it. Any other request SHALL NOT be flagged: a mutation and
what it carries, a stream's first attach, and the request of a shard whose
argument a handler or an `Effect` changed, among them.

#### Scenario: A nested live shard
- **WHEN** a re-asked shard's answer holds a live shard of another generation than the connection's, and a later frame of that shard comes
- **THEN** the ask it joins with sends no news, and the later frame's answer does (`browser/test/sessionNews.causes.test.mjs`: `a live shard in a re-asked shard's answer asks for its generation without news`)

#### Scenario: A live resource the answer fills
- **WHEN** a re-asked shard's answer fills a live resource with another generation, or one that had failed
- **THEN** it asks, and sends no news (`sessionNews.causes.test.mjs`: `a live resource a re-asked shard's answer fills asks for its generation without news`, `a live resource that failed and that a re-asked shard's answer fills asks again without news`)

#### Scenario: A resource read anew
- **WHEN** the content of a re-asked shard reads a set its answer does not carry, with new arguments or one that failed before
- **THEN** it asks, and sends no news (`browser/test/sessionNews.causes.test.mjs`: `a resource the content of a re-asked shard reads anew is asked without news`)

#### Scenario: A resource read with what a re-asked one brought
- **WHEN** another resource is asked for with the value that a re-asked live resource brought
- **THEN** it asks, and sends no news (`sessionNews.causes.test.mjs`: `a resource read with what a re-asked one brought is asked without news`)

#### Scenario: A mutation after a re-ask
- **WHEN** a mutation carries a shard that news had asked for before, and its answer brings a deferred shard
- **THEN** neither the mutation nor that shard's load is flagged (`browser/test/sessionNews.merge.test.mjs`: `a mutation's ride after a request by news is the page's own: so are its content's requests`)

#### Scenario: A frame a mutation settled
- **WHEN** a frame of the server's own is settled by a mutation's answer, and news asks later
- **THEN** the later request is flagged (`sessionNews.merge.test.mjs`: `a frame a mutation's answer settled leaves nothing to the next request by news`)

#### Scenario: A queued set that the page reads of its own
- **WHEN** the content of a re-asked shard queues a set of a debounced resource, and the visitor's click reads that set before the request leaves
- **THEN** the request is not flagged, and without the click it is (`browser/test/sessionNews.merge.test.mjs`: `a set queued by news that the page reads of its own is asked for by both`)

#### Scenario: A frame after a ping
- **WHEN** a frame comes later for a live shard that news brought
- **THEN** its answer is news (`sessionNews.causes.test.mjs`: `a frame that comes later for a live shard news brought is the server's own: its answer is news`)

#### Scenario: Names that news changes
- **WHEN** the content news brought changes the names of the connection
- **THEN** the updates, answered with the header, send no news (`sessionNews.causes.test.mjs`: `an update of the live names that news caused sends none`)

#### Scenario: Names that the page changes too
- **WHEN** one update is of a change of the page's own, one of news alone, and one of both
- **THEN** only the second is flagged (`sessionNews.causes.test.mjs`: `an update of the live names that the page's own change shares with news is news`)

#### Scenario: A member waiting for its turn
- **WHEN** a member that waits for a place is pushed for news and for a frame of the server's own, in either order
- **THEN** it asks unflagged, and flagged only when both were for news (`browser/test/sessionNews.merge.test.mjs`: `a member waiting for its turn asks by news only when every push was`)

#### Scenario: A shard's request queued, under way or waiting to be sent again
- **WHEN** frames for news and of the server's own find a shard's request not sent yet, follow the one under way, or replace one that waits for its retry
- **THEN** the request that stands for them is flagged only when every cause was (`sessionNews.merge.test.mjs`: `a frame of the server's own that finds the request by news not sent yet makes it the page's own`, `the request that follows a shard's one under way is by news only when every frame meanwhile was`, `a frame that replaces a shard's request waiting to be sent again keeps its cause`)

#### Scenario: A live resource's request
- **WHEN** such causes meet in the request that follows a live resource's one under way, in the one a mutation held back, or in the sets queued for one request
- **THEN** it is flagged only when every cause was (`sessionNews.merge.test.mjs`: `the request that follows a live resource's one under way is by news only when every frame meanwhile was`, `the request a mutation held back is by news only when every frame held was`, `sets of a live resource queued for one request ask by news only when every cause was`)

### Requirement: What a tab does with another tab's news
A tab SHALL ignore a message of another kind or shape, an id it has heard (it
remembers the last 64 of the well-formed ones) and a tag equal to the one it
knows. It knows at first its page's tag, `""` for a page that names no
visitor, and none on a page a shared cache may keep. News it takes with a
visitor's tag makes that the known one. After taking news with the tag
null or `""`, after a change the tab noticed itself and after a restore from the
back-forward cache it knows none: every later tag is news, `""` too, until it
takes a visitor's. A tab whose page names no visitor and that took no news
knows `""` and ignores another such page. On news it takes, a tab SHALL drop
at once the pages it fetched ahead, also one with no live part or hidden, and
SHALL ask its live parts again ("Asking every live part after news"); a
hidden tab only when it is shown. A page shown again from the back-forward
cache SHALL act as on news. Without a `BroadcastChannel`, or when the browser
refuses one, a tab SHALL learn of a change from its own answers alone.

#### Scenario: Malformed or heard before
- **WHEN** a tab gets payloads of other shapes, ids and tags, a message of another kind, and twice the same well-formed news
- **THEN** it acts once, on the first well-formed one (`browser/test/sessionNews.test.mjs`: `malformed news and news heard before are ignored`)

#### Scenario: Sixty-four ids
- **WHEN** a tab heard 63 other news after one, and then 64
- **THEN** the first one's id is still known after 63 and taken again after 64 (`sessionNews.test.mjs`: `a tab remembers the last 64 ids of the news it heard`)

#### Scenario: The tag of a document that starts
- **WHEN** tabs start on pages of the same visitor, of another one, of that one again and of none
- **THEN** a tab that knows the first acts for another and for none, not for the one it knows (`sessionNews.test.mjs`: `the tag of a document that starts makes a tab act only when it is another than the last one known`)

#### Scenario: After a change without a tag
- **WHEN** tabs took news of an answer's header, and then a page of no visitor starts
- **THEN** they act again, the tab that sent the news too (`sessionNews.test.mjs`: `after news without a tag any tag is another one`)

#### Scenario: A second page of no visitor is news too
- **WHEN** a tab that knows a visitor takes another's tag, then `""`, and hears `""` again
- **THEN** it acts again: a sign-out may lie between (`sessionNews.test.mjs`: `a second document of no visitor is news too: a sign-out may lie between`)

#### Scenario: The pages fetched ahead
- **WHEN** a tab hears a known tag and a malformed message, then three news in a row, then is restored from the cache
- **THEN** it drops its fetched pages for none of the first two, at once for each of the three, with or without a live part, and at the restore (`sessionNews.test.mjs`: `each news taken drops the pages fetched ahead at once, however the asks are spaced`)

#### Scenario: News before navigation loaded
- **WHEN** news arrive while the runtime boots, before its navigation module loaded, and after it
- **THEN** the boot takes them, and navigation's pages are dropped for the later one (`sessionNews.test.mjs`: `boot drops the pages navigation fetched ahead for news, and takes news before navigation loaded`)

#### Scenario: A hidden tab
- **WHEN** a hidden tab hears five news and is then shown
- **THEN** it holds no connection while hidden, then connects once, listing every name with 0 (`sessionNews.test.mjs`: `a hidden tab connects once when shown, and asks every live part then`)

#### Scenario: Without a BroadcastChannel
- **WHEN** `BroadcastChannel` is absent or throws, and one tab gets an answer that says the session changed
- **THEN** only that tab connects again (`sessionNews.test.mjs`: `without BroadcastChannel a tab is told by its own answers alone`)

#### Scenario: The other window of a browser
- **WHEN** two windows of one browser show the inbox with no session, and one signs in by the form
- **THEN** the other, which nobody touched, shows the account's inbox (`examples/live` `TestSessionNewsReachesTheOtherTab`)

### Requirement: Asking every live part after news
For news a tab takes, and whatever replica it is connected to, a page with
live parts SHALL make its live connection again, names refused before
included, and SHALL have every live shard and live resource it shows ask
again, as a frame of its name makes it, though its generation did not move.
The connection SHALL list each of those names with 0, and until a name's
first frame a frame of it SHALL make its members ask whatever generation they
hold, so an answer from before the change that lands late does not keep a
part from asking. Members that no connection will frame soon SHALL ask on
their own: those of a name the new connection does not keep, all of them when
it is refused, and all while the server is full (`capped`), once for each
news, the wait for the next attempt unchanged. These requests SHALL take the
places of requests caused by frames, at most 4 at a time. A live resource
whose frame for news waits for a mutation that rides it SHALL be asked after
the mutation's answer, whatever generation that answer brings ("A frame waits
for the mutation that rides its resource", capability `live-resources`).

#### Scenario: Another tab signed in
- **WHEN** two tabs hear of a sign-in and their new connections frame the names at the generations they held
- **THEN** each had listed every name with 0, and each live shard asks once (`browser/test/sessionNews.test.mjs`: `an answer saying the session changed makes the other tabs connect again and ask every live part`)

#### Scenario: A live resource
- **WHEN** a tab with a live resource hears news and the new connection frames the resource at the same generation
- **THEN** it was listed with 0 and is asked once (`sessionNews.test.mjs`: `a live resource is asked again as a live shard is`)

#### Scenario: A name not kept
- **WHEN** the new connection keeps one of two names, none, or is answered 403
- **THEN** the parts it will not frame ask at once on their own (`sessionNews.test.mjs`: `a live part the new session's connection does not keep is asked again too`)

#### Scenario: The server is full
- **WHEN** a page of five live shards hears news, its new connection is answered 503, and more news follows during the wait
- **THEN** the shards ask on their own, four first and then the fifth, once for each news, and no further attempt or request is made meanwhile (`sessionNews.test.mjs`: `while the server is full the live parts ask on their own, once per news, four at a time`)

#### Scenario: A late answer from before the change
- **WHEN** a shard's request sent before the news is answered after it, with a new live instance and a resource of the old generations, before the connection opens or while the tab is hidden
- **THEN** the new connection lists every name with 0 and every part asks, and after the name's frame a frame of a held generation asks nothing again (`sessionNews.test.mjs`: `an answer from before the change that lands late does not keep a live part from asking`)

#### Scenario: News during a mutation
- **WHEN** a tab hears news while a call that rides a live resource is under way, the new connection frames the resource, and the call's riders carry that generation
- **THEN** the riders, read under the old session, land, and the page then asks every set shown once (`browser/test/live.resource.test.mjs`: `another tab's news during a mutation: its riders, read under the old session, land, then the page asks`)

### Requirement: News is spaced and causes no news
A tab SHALL ask its live parts for the first news at once, then no sooner
than 1 s after the last such ask, the wait doubling up to 30 s and starting
from 1 s again once a minute passed without one; news heard while an ask
waits SHALL join it. An ask that comes due while the tab is hidden SHALL wait
until it is shown. No wait SHALL be longer than the current one, also when
the clock was set back. Dropping the fetched pages SHALL NOT wait. A message
SHALL NOT itself cause a message, and neither does the answer to a flagged
request ("Requests whose answers are no news"), so the tabs of an application
that starts a session on every request do not call each other in a loop. Two
cases stay there, in which a request the ask leads to is the page's own, so
the tabs answer each other once at each spaced ask: an `Effect` that feeds a
shard's argument from what an ask brought, and `on.Visible` in a live shard's
content that calls a procedure or attaches a stream.

#### Scenario: News after news
- **WHEN** news arrive without pause for two minutes, stop for long, and come again
- **THEN** the connection is made again after 1, 2, 4, 8, 16, 30, 30 and 30 s, and after the quiet at once and then after 1 s (`browser/test/sessionNews.test.mjs`: `news after news acts after a second, doubling to thirty, and at once after a quiet minute`)

#### Scenario: Due while hidden
- **WHEN** an ask held back comes due while the tab is hidden
- **THEN** nothing is sent until it is shown, then the connection and the parts once (`sessionNews.test.mjs`: `an ask held back that comes due while the tab is hidden waits until it is shown`)

#### Scenario: Every answer starts a session
- **WHEN** every shard and resource answer says the session changed, and one tab gets such an answer of its own
- **THEN** one message is sent, the other tab asks its parts once, the deferred shard their new content holds included, and both go quiet; a later frame's answer is news again (`sessionNews.test.mjs`: `the answers to what news made a tab ask send no news: two tabs go quiet after one round`)

#### Scenario: Both tabs get the header
- **WHEN** two tabs each get an answer that says the session changed
- **THEN** two messages are sent, each tab connects once for its own and once for the other's, and then nothing more (`sessionNews.test.mjs`: `two tabs that both get the header connect once more each for the other's news, then are quiet`)

#### Scenario: Asks of the tabs' own merged with those of news
- **WHEN** each of two tabs has requests of its own under way or queued as the news comes, and every answer says the session changed
- **THEN** the tabs' own requests send news, and the two go quiet (`browser/test/sessionNews.merge.test.mjs`: `two tabs whose own asks merge with those by news go quiet`)

## MODIFIED Requirements

### Requirement: Other connections of a changed session
An answer that carries `X-Templstack-Live: reconnect`, unless it is a live
connection's own, SHALL write `["reconnect"]` to every open connection of
this process whose connect carried the session the request carried, and
end it. The server SHALL tell no other
process: a connection there stays bounded by the maximum connection age,
unless a tab of the same browser that noticed the change tells its tab
("News of a session change between a browser's tabs").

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

### Requirement: A connection remade for another session asks every failed member
The first open of a connection remade because an answer of the tab's own
said the session changed (`X-Templstack-Live: reconnect`: a sign-in or
sign-out) SHALL render again every live instance whose `Failed()` is set, a
final status too: the visitor is someone else now. These requests SHALL be
flagged ("Requests whose answers are no news"). When the answer that says so
is one to a flagged request, the open connection SHALL be made again too, but
at its first open only the members whose request got no answer (`network`)
SHALL ask, none that got an answer: that answer may be the one that told, and
asking again would loop. When that connection ends or is refused before it
opens, a later one follows the rule of any open. A connection remade for another tab's news asks
every live part instead ("Asking every live part after news"). Later opens, and `online`, follow the
rule of a connection that drops and comes back again.

#### Scenario: Remade for another session
- **WHEN** one live shard's request got no answer through its retries, another's was answered 403, and an answer carries `X-Templstack-Live: reconnect`
- **THEN** both shards ask again when the new connection opens (`browser` `live.askAgain.test.mjs`)

#### Scenario: A later reopen
- **WHEN** the remade connection opened, the shard is answered 403 again, and the connection drops and opens again
- **THEN** that shard does not ask again (`browser` `live.askAgain.test.mjs`)

#### Scenario: A part always refused with the header
- **WHEN** a shard's every answer is 403, or 500, and says the session changed, and a tab asks it for news
- **THEN** it is asked once for the change and sends no news, and a frame of the server's own later is news once, after which it is asked once more (`browser/test/sessionNews.test.mjs`: `a live part that is always refused, with the header, is asked again once for a change, and sends no news`)

#### Scenario: Refused before it opens
- **WHEN** the connection made again for the answer to a flagged request is answered 403, and new names then connect
- **THEN** what failed asks again at that open, unflagged (`browser/test/sessionNews.merge.test.mjs`: `a connection refused after an answer by news leaves nothing to the next one`)

### Requirement: A live shard that joins behind the known generation asks once
The live connection SHALL know, of each name it lists, the generation current:
the one it listed at connect (the server compared it), at a change of its
names only for the names it did not know, then the latest a frame of the name
told. A name listed with 0 SHALL stay unknown until its frame. A live shard
instance that joins the connection (a page refresh, a navigation in place
that keeps the connection, a parent shard's answer that holds a nested live
shard, a block rendered in the browser) with another generation than the one
known SHALL ask once for its content, through the path a frame uses, so the
limit of requests caused by frames applies. It SHALL keep its render's
generation, so a late frame of that generation asks nothing; a frame whose
generation an instance already holds asks nothing of it, unless it is the
first frame of the name since another tab's news of a session change ("Asking
every live part after news"). A join with the
known generation SHALL ask nothing. Nothing SHALL be asked while the
connection is down or the generation is unknown: the next connection lists
the generation and the server compares it. The answer to such an ask replaces
the content of the instance, not the instance, so no join follows it. Each
instance SHALL ask at most once per task.

#### Scenario: A refresh overtaken by a frame
- **WHEN** a frame of generation 8 arrives after a page refresh rendered `tool.cards` at 7, and the refresh swaps in
- **THEN** the old instance's request is cancelled, the new instance asks once, shows the answer, and the connection and its names stay (`browser/test/live.refreshRace.test.mjs`: `a refresh rendered before a frame asks once for the frame's generation`)

#### Scenario: An update held by the old instance
- **WHEN** the old instance's update is held by `detail.hold` of `templstack:beforeshard` while the swap happens
- **THEN** the new instance asks once and shows the answer (`live.refreshRace.test.mjs`: `a refresh rendered before a frame whose update the old instance held asks once`)

#### Scenario: A nested live shard
- **WHEN** a parent shard's answer holds a live shard rendered at 7 and a frame of 8 arrived after that render
- **THEN** the inner instance asks once with its own instance address and the page ends showing its answer (`live.refreshRace.test.mjs`: `a live shard in a parent's answer rendered before a frame asks once`)

#### Scenario: Joins with the generation known
- **WHEN** an instance joins with the generation listed at connect, or with the latest one framed
- **THEN** nothing is asked (`live.refreshRace.test.mjs`: `an instance that joins with the latest generation asks nothing`)

#### Scenario: A render ahead of its frame
- **WHEN** an instance joins with generation 9 while the known one is 8, and a frame of 9 arrives, then one of 10
- **THEN** the join asks once, the frame of 9 asks nothing, the frame of 10 asks, and a later join with 8 asks (`live.refreshRace.test.mjs`: `an instance rendered ahead of its frame asks once, and the late frame nothing`)

#### Scenario: A load and a rename
- **WHEN** a page loads, then a navigation lists a name new to the connection with its generation, then an instance joins with the generation a frame told
- **THEN** none of them asks, and the names update lists each name's generation (`live.refreshRaceKnown.test.mjs`: `a page load, a navigation to other names and a join at the known generation ask nothing`)

#### Scenario: A merged frame
- **WHEN** the server sent one frame of generation 9 for a name whose generation 8 was never framed, and an instance rendered at 8 joins
- **THEN** it asks once (`live.refreshRaceKnown.test.mjs`: `a render at a generation whose frame the server merged into a later one asks once`)

#### Scenario: A page fetched ahead
- **WHEN** 600 frames of a name arrive and a page fetched ahead 25 s earlier is then shown
- **THEN** its instance asks once (`live.refreshRaceKnown.test.mjs`: `a page fetched ahead and shown after 600 frames of its name asks once`)

#### Scenario: An answer that beats its frame
- **WHEN** a `RefreshPage` answer holds two instances at 8 before the frame of 8, then a frame of 9 arrives
- **THEN** each instance asks once at the join, the frame of 8 asks nothing, the frame of 9 asks one request per instance (`live.refreshRaceKnown.test.mjs`: `a refresh whose answer beat its frame asks once per instance; the frame asks nothing`)

#### Scenario: A frame that beats its answer
- **WHEN** a frame of 8 arrives, two instances send their requests, and the answer then swaps in at 8
- **THEN** nothing more is asked (`live.refreshRaceKnown.test.mjs`: `a refresh whose frame beat its answer, the answer current, asks nothing`)

#### Scenario: No loop
- **WHEN** the ask of a live parent shard is answered with content holding a live shard that joins anew
- **THEN** each instance asks once, the inner one again inside its parent's answer, and late frames of their generations ask nothing (`live.refreshRaceKnown.test.mjs`: `asks that joins cause end: a live parent and a live shard inside it`)

#### Scenario: A navigation in place
- **WHEN** a region swap keeps the connection and the destination's live shard was rendered at 7 after a frame of 8 the old region took, or at 8
- **THEN** it asks once at 7 and nothing at 8, and the connection and its names stay (`browser/test/live.refreshRaceRegion.test.mjs`: `a region rendered at 7 after a frame of 8 the old region took asks 1 more`, `a region rendered at 8 after a frame of 8 the old region took asks 0 more`)

#### Scenario: A render of an outage that joins before the connection is made again
- **WHEN** the connection is lost and a render made meanwhile joins before the connection is made again
- **THEN** nothing is asked, the new connection lists its generation, and a frame of another generation asks once (`browser/test/live.refreshRaceOutage.test.mjs`: `a render of the outage that joins before the connection is made again is listed with its generation`)

#### Scenario: A render of an outage that joins after
- **WHEN** a render made during the outage joins after the connection was made again and listed its names
- **THEN** it asks once, and shows the answer (`live.refreshRaceOutage.test.mjs`: `a render of the outage that joins after the connection was made again asks once`)

### Requirement: Live names of a page
A page SHALL list a live shard's name while it has a bound instance of it,
a deferred or lazy one that has not loaded included, with the generation its
instances share, set by every frame received, or 0 when its instances carry
different generations. After another tab's news of a session change the name
SHALL be listed with 0 until its next frame. More than 64 names SHALL be cut to the first 64 in
sorted order, reported once. A page with no live name SHALL open no
connection unless it listens to a server event or runs a restarting stream.

#### Scenario: No live shard
- **WHEN** a page without live shards, server event handlers or restarting streams loads
- **THEN** no request to `/_templstack/live` is sent

#### Scenario: New name after navigation
- **WHEN** a connected page navigates in place to a page with a live shard it did not list
- **THEN** the open connection changes its names in place to the new page's, and no new connection is made

#### Scenario: Instances that differ
- **WHEN** a page holds two instances of `tool.cards` whose markers carry generations 7 and 9
- **THEN** the connection lists `tool.cards` with 0, and the server answers with a refresh frame for it

#### Scenario: Only a restarting stream
- **WHEN** a page without live shards runs `Each` of a stream declared with `ui.Restart`
- **THEN** the page connects with `{"shards":{}}` and the stream attaches to that connection

### Requirement: Back-forward cache
A page left for another document SHALL hold no live connection, so the
connection does not keep it out of the back-forward cache; a page restored
from it SHALL connect again. It heard no news of a session change while it
was cached, so with a `BroadcastChannel` it SHALL act as on news ("What a tab
does with another tab's news"): every live shard and live resource it shows
asks again, moved or not. Without one it SHALL render what moved.

#### Scenario: Restored page
- **WHEN** a connected page is hidden into the back-forward cache and shown again from it
- **THEN** a connection opens that lists every name with 0, so each live shard renders again, and the tab sends no news (`browser/test/sessionNews.test.mjs`: `a page shown from the back-forward cache acts as on news: it heard none`)

#### Scenario: Restored page in Chrome
- **WHEN** a connected page is left for another site and restored with the back button
- **THEN** `pageshow` reports it as persisted and a connection opens (`examples/live` `TestLiveInTheBrowser`)

#### Scenario: Restored page without a BroadcastChannel
- **WHEN** a page of a browser without `BroadcastChannel` is restored from the cache
- **THEN** a connection opens and only the shards whose generation moved render again
