## ADDED Requirements

### Requirement: What only another tab's news makes a tab ask never navigates it
A request whose only reason to exist is another tab's news of a session change
SHALL NOT have its redirect followed, so that a guard answering an anonymous
visitor leaves a tab nobody touched where it is. Every other request,
whatever a tab asked before it heard other tabs, SHALL have its redirect
followed. The cause of a request SHALL be two bits that stand only when every
cause of the request has them (`browser/stale.js`): do not follow the
redirect, and do not tell the other tabs ("Requests whose answers are no
news").

A connection is made for the news when another tab's news, or an answer that
says the session changed to a request whose redirect is not followed, cuts an
open one or revives a refused one. It stays so until a connection opens: a
remake for an attach the server calls stale keeps it, and it ends when the
connection is lost, shut down or hidden first, the tab's session changes by a
request that is followed or, for a revived one, the page's live names change.

Not followed SHALL be the redirect of:
- every ask made because of news while the connection is refused or the server
  full;
- an ask after news of a part whose name the new connection does not keep,
  unless it had failed and the connection was not made for the news;
- an ask that news alone makes of a part whose generation did not move;
- where a connection is made for the news, everything the news makes the page
  ask until it opens and at its open, moved and failed parts included, and the
  first frame on it of each part the page then holds, moved or not, until the
  connection's first `ping`;
- an ask made again for a failure, at a connection's open, at `online` or by a
  frame of the generation held, when the failures of that shard or resource
  name since its last success are all of requests whose redirect is not
  followed;
- what is asked for while the answer to a request that is itself not followed
  is put in place: a deferred or lazy shard (a lazy one however late it loads),
  a nested live part or a resource in its content, and what an `Effect` its
  values run calls, fetches, refreshes, starts or gives a shard as argument,
  with the shards that such a call names;
- after a restore from the back-forward cache, the asks of parts that neither
  moved nor failed so that they would ask again;
- the attach, or the direct read, of a restarting stream whose live connection
  news ended, also one whose attach had no answer yet, unless the connection
  was lost, shut down or hidden since.

Followed SHALL be the redirect of: a request the visitor's act causes; a
part's own poll; a restarting stream's attempt after its own end or failure; a
frame the server sends for a part, but for the first ones above; the asks a
lost live connection makes, news heard during the loss or not, unless news
revived it; the asks of parts that failed, as a connection opens that was not
made for the news, and at `online`, but for the failures above; a restarting
stream's attempt after a loss, a shutdown, a hidden page or the server's
`["reconnect"]`; what this tab's own session change makes it ask, although
their answers are no news, but for the failures above; and a request that any
of these causes shares. When news came while the connection was lost, was not
yet made, or the page was in the back-forward cache, the asks at the open of
parts that had failed and would have asked anyway, and of parts whose
generation moved, SHALL be followed. When the connection that news cut is
then lost, shut down or hidden, the later asks SHALL be judged the same way.

A part whose redirect is not followed SHALL end as after a redirect whose
destination the navigation refused: its content, a fallback included, and
`Failed()` stay, it is not pending, no `templstack:error` is dispatched, and
the next request the visitor's act causes has its redirect followed. The sets
of a resource request SHALL end without a value, silently; a resource
request SHALL be followed when a handler of a followed cause waits for one of
its current sets. A call or a stream SHALL stop its caller without a report,
its events not emitted; a restarting stream SHALL stop until a new `Each`
starts it.

In development mode the runtime SHALL write one console error per shard,
resource, procedure and stream name whose redirect it did not follow, naming
it and the destination; outside development mode none.

The first frame of a part on a connection made for the news costs this: a
`ui.Invalidate` of the server's own that arrives there, before that frame and
the first `ping`, is asked and its redirect not followed.

Limits, followed, and so able to lead a tab nobody touched to the login: the
asks and attaches after a lost connection, the server's `["reconnect"]` or
this tab's own session change, so also after a server restart or a sign-out in
the same process; what a later trigger or later code asks (`on.Visible`, an
interval, a timer, an `Effect` after its first `await`); polls and the
server's other frames; and the page fetched again for a procedure's
`cx.RefreshPage`.

#### Scenario: A name the news' connection does not keep
- **WHEN** news makes the connection again and it is answered 403 or keeps no name, on an open connection or after a loss
- **THEN** each part, none of which had failed, asks and nothing navigates (`sessionNews.follow.test.mjs`: `news, the name refused (G1): every part asks, not followed`, `news during a loss, the name refused: every part asks, not followed`)

#### Scenario: A generation that did not move
- **WHEN** news cuts an open connection, or comes during a loss, and the new one frames the name at the generation held
- **THEN** the part is asked again and its redirect is not followed; a later frame of the server's own is followed (`sessionNews.follow.test.mjs`: `news cuts an open connection: its frame is not followed, a later one is`, `news during a loss: a moved generation is followed, one listed as 0 alone is not`)

#### Scenario: The server is full
- **WHEN** news cuts an open connection, the new one is answered 503, and the server has room later
- **THEN** neither the asks made at once nor those at the open, the failed part and a moved generation among them, are followed (`sessionNews.follow.test.mjs`: `news cuts an open connection, the server is full: neither its asks nor those at the open are followed`)

#### Scenario: News revives a refused connection
- **WHEN** a page whose connection was refused hears news, and the attempt is refused again, fails, or opens with a moved generation
- **THEN** nothing it asks is followed (`sessionNews.follow.test.mjs`: `news revives a refused connection: nothing it asks is followed`)

#### Scenario: What a news answer brings
- **WHEN** a re-asked shard's answer brings a deferred shard, a lazy shard, a live shard or live resource of another generation, or a resource read first, and its request is redirected
- **THEN** the new content shows and nothing navigates (`sessionNews.redirect.test.mjs`: `nothing in a re-asked shard's answer takes the page to the login`)

#### Scenario: An Effect a news answer runs
- **WHEN** the values of a news answer run an `Effect` that calls a procedure, starts a stream or a restarting one, sets a shard's argument, or refreshes or fetches a resource or a shard
- **THEN** nothing navigates; the same run by a server frame or by a recovering connection is followed (`sessionNews.redirect.test.mjs`: `what is asked for while such an answer is put in place is not followed either`)

#### Scenario: The shard such a call refreshes
- **WHEN** such a call's answer refreshes a guarded shard
- **THEN** its redirect is not followed after news and is after a frame (`sessionNews.redirect.test.mjs`: `the shard that such a call refreshes does not take the page to the login`)

#### Scenario: Back-forward cache
- **WHEN** a restored page's connection frames a name at the generation held, or at a new one
- **THEN** only the new generation's redirect is followed (`sessionNews.follow.test.mjs`: `a page from the back-forward cache: a moved generation is followed, one listed as 0 alone is not`)

#### Scenario: A stream news cut
- **WHEN** news cuts the live connection a restarting stream rode, the connection then opens or is refused, and the stream's next request, or one after a failed try, is redirected
- **THEN** nothing navigates (`browser/test/stream.attach.test.mjs`: `a stream's redirect is followed after any end but another tab's news`)

#### Scenario: How a shard not followed ends
- **WHEN** another tab signs out, the shard's ask is redirected to `/login`, and the visitor then changes its argument
- **THEN** first the content stays, `Pending()` is false, `Failed()` empty and no `templstack:error` is dispatched; the change is followed (`sessionNews.redirect.test.mjs`: `a live shard asked again for another tab's sign-out does not take the page to the login`)

#### Scenario: How a resource not followed ends
- **WHEN** news makes a live resource ask, the answer is redirected, and the visitor asks for another page of it
- **THEN** the first keeps the value shown and the second is followed (`sessionNews.redirect.test.mjs`: `a live resource asked again for another tab's sign-out does not take the page to the login`)

#### Scenario: A resource asked again later
- **WHEN** a live resource's redirect was not followed and a later frame makes it ask
- **THEN** the answer lands (`sessionNews.redirect.test.mjs`: `a live resource whose redirect was not followed lands the next answer`)

#### Scenario: A stream started anew
- **WHEN** a stream's redirect was not followed and the handler runs `Each` again
- **THEN** no event or report followed the first, and the new attempt's redirect is followed (`browser/test/stream.attach.test.mjs`: `a stream whose redirect was not followed starts anew by the visitor, and follows then`)

#### Scenario: Development mode
- **WHEN** a live shard and a live resource each have three redirects not followed, in development mode and outside it
- **THEN** development mode writes one console error for each of the two, and outside it none (`sessionNews.redirect.test.mjs`: `development mode says once per part that a redirect was not followed`)

#### Scenario: The visitor's act joins
- **WHEN** the visitor changes a shard's argument while the ask by news is under way or waits its debounce
- **THEN** the redirect is followed (`sessionNews.follow.test.mjs`: `mixed causes are followed: a frame, or the visitor's change, that joins an ask by news`) and (`sessionNews.redirect.test.mjs`: `a visitor's change that joins a debounced ask makes it the visitor's`)

#### Scenario: A handler waits
- **WHEN** a handler reads a set that the request by news already asks for
- **THEN** the redirect is followed, with one request for both (`sessionNews.redirect.test.mjs`: `a handler that waits for what news asked is the visitor's own: the redirect is followed`)

#### Scenario: A server frame joins
- **WHEN** a frame of the server's own joins the ask that the news made
- **THEN** the redirect is followed (`sessionNews.redirect.test.mjs`: `a request by news that a frame of the server's own shares follows the redirect`)

#### Scenario: A poll
- **WHEN** a polled shard's redirect after news was not followed and its next poll is redirected
- **THEN** the poll's is followed (`sessionNews.follow.test.mjs`: `a poll is followed, also after news whose redirect was not`)

#### Scenario: A frame
- **WHEN** a frame of a new generation arrives without news, also after a server restart or the server's `["reconnect"]`
- **THEN** the redirect is followed (`sessionNews.follow.test.mjs`: `a frame is followed`, `restart, the names are kept (G2): the frame of the new generation is followed`, `the server's reconnect without news, another generation (G2): followed`)

#### Scenario: A lost connection
- **WHEN** the first attempt after a loss fails, news heard before it, during it or never
- **THEN** every part asks and is followed (`sessionNews.follow.test.mjs`: `restart, the first attempt fails: every part asks, and is followed`, `news during a loss: what the next attempt's failure asks is followed`)

#### Scenario: Lost when an outer guard redirects the connection
- **WHEN** the connection made again is answered with a redirect, with news before it, after it or none
- **THEN** the parts' redirects are followed (`sessionNews.redirect.test.mjs`: `parts that ask because the live connection was not made again take the page to the login`)

#### Scenario: A failed part at the next open
- **WHEN** a part failed by a request of the page's own and the connection opens again after a loss
- **THEN** its ask is followed (`sessionNews.follow.test.mjs`: `a part that failed asks at the open after a loss, and is followed`)

#### Scenario: News during a loss
- **WHEN** news comes while the connection is lost, and the next one opens
- **THEN** a failed part is followed, its name kept or not, and one not kept that did not fail is not (`sessionNews.follow.test.mjs`: `news during a loss: a failed part is followed, kept or not; one not kept that did not fail is not`)

#### Scenario: News cut, then lost or hidden
- **WHEN** news cuts an open connection, which is then lost or hidden before it opens
- **THEN** a moved generation is followed, an unmoved one is not (`sessionNews.follow.test.mjs`: `news cut the connection, which was then lost or hidden: the frame of a new generation is followed`)

#### Scenario: Back online
- **WHEN** the browser is online again with a part that failed
- **THEN** its ask is followed (`sessionNews.follow.test.mjs`: `back online: the failed part is followed`)

#### Scenario: A stream after any other end
- **WHEN** a restarting stream ends by the server's `["reconnect"]`, a change its own attach told of, this tab's session change, news and then a hidden page, a shutdown, a loss, a hidden page, its own end or its own failure, and the next request is redirected
- **THEN** the redirect is followed (`browser/test/stream.attach.test.mjs`: `a stream's redirect is followed after any end but another tab's news`)

#### Scenario: This tab's own session change
- **WHEN** an answer of the tab says the session changed, alone, before news or after it, and a failed part asks as the connection opens
- **THEN** its redirect is followed and its answer is no news (`sessionNews.follow.test.mjs`: `this tab's own session change: the failed part is followed, and its answer is no news`)

#### Scenario: A change told by a request that was followed
- **WHEN** the answer to a request flagged as no news, but followed, says the session changed, and a part without an answer asks as the connection made for it opens
- **THEN** its redirect is followed (`sessionNews.follow.test.mjs`: `this tab's own session change, told by an answer that was no news: the part without an answer is followed`)

#### Scenario: A change told by the answer to what news asked
- **WHEN** the answer to an ask by news says the session changed, the connection is open, and the one made for it frames a moved generation
- **THEN** nothing navigates (`sessionNews.born.test.mjs`: `the answer to what news asked tells of a change: the connection made again for it is news'`)

#### Scenario: Such an answer while the connection is refused
- **WHEN** the asks of a refused connection include one answered so, and the connection it revives opens with a moved generation, or fails
- **THEN** nothing navigates (`sessionNews.born.test.mjs`: `such an answer while the connection is refused: what it revives is not followed`)

#### Scenario: An answer that is news itself
- **WHEN** an answer that tells the other tabs, to what another tab's news led to, makes the connection again, which frames a moved generation
- **THEN** nothing navigates, and one message was sent (`sessionNews.born.test.mjs`: `an answer that is news itself, to what another tab's news led to, makes the connection again as news'`)

#### Scenario: After the first frame, or a ping
- **WHEN** the connection made for news has framed a part once, or sent a `ping`, and a frame of a new generation follows
- **THEN** its redirect is followed (`sessionNews.born.test.mjs`: `after the first frame, or a ping, the server's own frames are followed again`)

#### Scenario: The visitor's own change
- **WHEN** the answer to what the visitor's change asked says the session changed, and the new connection frames a moved generation
- **THEN** the redirect is followed (`sessionNews.born.test.mjs`: `an answer to what the visitor's own change asked is followed as before, however often it tells of a change`)

#### Scenario: Made for news, then again for the tab's own reasons
- **WHEN** a connection made for news opens, and is then made again for the tab's own session change or after a loss
- **THEN** a moved generation is followed (`sessionNews.born.test.mjs`: `a connection made for news and then again for the tab's own reasons is the tab's`)

#### Scenario: A stale attach
- **WHEN** an attach is called stale, after news or without
- **THEN** after news a moved generation is not followed on the connection made again; without it, it is (`sessionNews.born.test.mjs`: `a connection made again for a stale attach is still news'`)

#### Scenario: A stale attach without news and a failed part
- **WHEN** a part failed with 403 and an attach is called stale
- **THEN** the part asks and is followed (`sessionNews.born.test.mjs`: `a stale attach without news has every failed part ask, followed`)

#### Scenario: A failure of an ask by news
- **WHEN** a shard's ask by news failed, as the news' connection opened or while the server was full, and it is asked again at a later open or at `online`
- **THEN** it is not followed; a frame of a new generation is (`sessionNews.born.test.mjs`: `a part that failed as news asked it is not followed when it asks again for the failure`)

#### Scenario: A failure of the page's own ask
- **WHEN** a shard's ask by a server frame failed, before or after one by news did, or after a success that followed one
- **THEN** asked again at `online`, its redirect is followed (`sessionNews.born.test.mjs`: `a part that failed as the page asked it, before or after news did, is followed when it asks again`)

#### Scenario: A resource that failed as news asked it
- **WHEN** a live resource's ask failed, after news or without, and the browser is online again
- **THEN** only without news is it followed (`sessionNews.born.test.mjs`: `a live resource that failed as news asked it is not followed when it asks again for the failure`)

#### Scenario: An attach still held as news cut
- **WHEN** news, or the server's `["reconnect"]`, ends the connection of an attach with no answer yet, which then comes stale, full, 500 or not at all
- **THEN** after news the next attempt's redirect is not followed, and the stream makes no second remake; after the server's own it is followed (`browser/test/stream.attach.test.mjs`: `an attach that news left without its connection is not followed, whatever its own answer`)

#### Scenario: A stream news cut, then the connection lost
- **WHEN** news cut a stream's connection, and the next one opens, fails to open, is cut, is shut down or is answered that the server is full
- **THEN** the next attempt's redirect is followed after a failed attempt, a cut and a shutdown, and not after an open or a full server (`browser/test/stream.attach.test.mjs`: `a stream that news cut is followed once the connection was lost meanwhile`)

## MODIFIED Requirements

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
cache SHALL act as on news: it knows no tag then, since a sign-in whose news
it missed may lie in the gap. The accepted cost is that on a site without
sessions such a tab acts on every later document start of another tab, spaced
as any news is. What the news alone makes a tab ask does not navigate it
("What only another tab's news makes a tab ask never navigates it"). Without a `BroadcastChannel`, or when the browser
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

#### Scenario: A sign-in missed in the back-forward cache
- **WHEN** a tab on a page of no visitor is in the back-forward cache while another tab signs in, is restored, and after its ask another tab starts on a page of no visitor
- **THEN** it acts at the restore and again for the `""` of that page (`browser/test/sessionNews.test.mjs`: `a page of no visitor that missed a sign-in in the back-forward cache acts on the sign-out after it`)

#### Scenario: A site without sessions
- **WHEN** a restored tab of a page of no visitor then gets three document starts of other tabs, each of no visitor
- **THEN** it takes each as news and asks once more for the three, after the wait (`sessionNews.test.mjs`: `accepted cost: on a site without sessions a page shown from the back-forward cache acts on every later document of another tab, paced`)

#### Scenario: A session known before the back-forward cache
- **WHEN** a tab of a page of no visitor knew of a session, from news or from an answer of its own, is restored from the cache and then hears `""`
- **THEN** it acts on it (`sessionNews.test.mjs`: `a page of no visitor that knew of a session before the back-forward cache acts on the sign-out after it`)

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
a value such an answer brought included; what an `Effect` refreshes, fetches
or gives a shard as argument then; the attach of a restarting stream
that its own last attach caused (capability `browser-runtime`, "Planned ends
restart quietly"); and an update of the connection's names,
unless a change of the page's own shares it. The flag is one of the two bits
of a request's cause ("What only another tab's news makes a tab ask never navigates it"). A retry SHALL keep the flag. A
request that several causes share SHALL be flagged only when every one of them
is, whatever their order, so a change the tab's own request notices first is
always told. A read by the page of a set already queued, outside such an
answer, is one more cause of its request. A cause SHALL end with the request it asked for, or with the
answer that settled it. Any other request SHALL NOT be flagged: a mutation and
what it carries, a procedure call or a stream's first attach whoever makes
it, and the request of a shard whose argument a handler, or an `Effect` of its
own run, changed, among them.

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
- **THEN** it asks unflagged, and flagged only when both were for news (`browser/test/sessionNews.merge.test.mjs`: `a member waiting for its turn asks for what all causes of its pushes have`)

#### Scenario: A shard's request queued, under way or waiting to be sent again
- **WHEN** frames for news and of the server's own find a shard's request not sent yet, follow the one under way, or replace one that waits for its retry
- **THEN** the request that stands for them is flagged only when every cause was (`sessionNews.merge.test.mjs`: `a frame of the server's own that finds the request by news not sent yet makes it the page's own`, `the request that follows a shard's one under way is by news only when every frame meanwhile was`, `a frame that replaces a shard's request waiting to be sent again keeps its cause`)

#### Scenario: A live resource's request
- **WHEN** such causes meet in the request that follows a live resource's one under way, in the one a mutation held back, or in the sets queued for one request
- **THEN** it is flagged only when every cause was (`sessionNews.merge.test.mjs`: `the request that follows a live resource's one under way is by news only when every frame meanwhile was`, `the request a mutation held back is by news only when every frame held was`, `sets of a live resource queued for one request ask by news only when every cause was`)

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
cases stay there, in which a request the ask leads to is not flagged, so the
tabs answer each other once at each spaced ask: an `Effect` that calls a
procedure or attaches a stream with what an ask brought, and `on.Visible` in a
live shard's content that does.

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
