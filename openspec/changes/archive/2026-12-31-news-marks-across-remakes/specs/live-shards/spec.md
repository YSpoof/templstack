## MODIFIED Requirements

### Requirement: The live connection request
A connection SHALL be `POST /_templstack/live` with the checks of a shard
request (405, 403, 412, 415) and a JSON body `{"shards": {NAME: GEN}}`,
optionally with `"resources": {NAME: GEN}` (live resources, see
`live-resources`) and `"events": [NAME...]` after it: at most 64 names of
all kinds together, GEN a whole number below 2^53, each name once, at most
64 KiB; another body SHALL get 400, a larger one 413. The answer SHALL be
200 `application/x-ndjson`, `Cache-Control: no-cache, no-transform`,
`X-Accel-Buffering: no`.

The page SHALL send this request without following an HTTP redirect
(`redirect: "manual"`). An HTTP redirect that
answers it, one of something before the framework, navigates nothing: the
connection ends as `lost` ("Causes of an end") and is tried again after 1, 2,
4, 8 s and so on. Made for another tab's news, such an attempt is no loss for
the restarting streams ("What only another tab's news makes a tab ask never
navigates it"). The update of a connection's names follows no redirect either,
and takes one for no answer.

#### Scenario: Missing header
- **WHEN** a connection request arrives without `X-Templstack-Request: 1`
- **THEN** the answer is 403 and no name is registered

#### Scenario: Too many names
- **WHEN** a connection request lists 65 names
- **THEN** the answer is 400

#### Scenario: Shards and events together
- **WHEN** a connection request lists 40 shards and 25 events
- **THEN** the answer is 400

#### Scenario: Visible page of another build
- **WHEN** a visible page of build `b1` connects to a server of build `b2`
- **THEN** the answer is 412 and the page reloads as for any stale runtime request

#### Scenario: An HTTP redirect of the live request
- **WHEN** the live request is answered with an HTTP redirect four times in a row
- **THEN** each time the page's state is `lost`, nothing navigates, and the next attempt comes after 1, 2, 4 and then 8 s (`browser/test/sessionNews.born.test.mjs`: `an HTTP redirect of the news' connection navigates nothing, and is tried again as after a loss`)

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
open one or revives a refused one. So is the one made again for an attach of a
stream whose redirect is not followed, that of a stream news cut included,
that the server calls stale, and the one made again because the server
answered below 500, with another status than 204 and 412, an update of the
connection's names whose causes, with those of the names changed while it was
under way, are all of requests whose redirect is not followed; the streams
such an update's connection held are cut by news. An update with no answer, or
answered 5xx, tells of a loss of the server: the connection made again for it SHALL
NOT be made for the news, as SHALL NOT the one made for an attach, or a
refused update, of a followed cause.

It stays so until a connection opens: a remake for an attach the server calls
stale keeps it. An attempt made for the news that the server answers below 500
without opening a connection (an answer of something before the framework, an
HTTP redirect included, or a body that is read to its end or is no connection)
is no loss: it keeps the mark, and a restarting stream that news cut stays
cut by news. The mark ends when the tab's session changes by a request that is
followed or the server refuses the connection for good; for one that cut an
open connection also when it is lost (no answer, a 5xx but 503, an answer that
breaks off), shut down or hidden before it opens, not when the server is full
(429, 503); and for a revived one when the page's live names change. A revived
connection stays one made for the news through a loss and a hidden page.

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

The live request follows no HTTP redirect ("The live connection request"): one
that answers an attempt, made for the news or not, navigates nothing.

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
- **WHEN** a page whose connection was refused hears news, and the attempt is refused again, fails, opens with a moved generation, or fails and a later one does so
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

#### Scenario: A stale attach of a stream news cut
- **WHEN** a restarting stream that news cut, or one the server's `["reconnect"]` ended, attaches again and is answered `stale`, and the connection made for it frames a moved generation
- **THEN** after news nothing navigates; after the server's `["reconnect"]` the redirect is followed (`browser/test/sessionNews.born.test.mjs`: `a stale attach of the stream news cut makes the connection again as news'`)

#### Scenario: A names update the server refused
- **WHEN** an update of the live names is answered 409, that of news content or that of a frame's, and the connection made again frames a moved generation
- **THEN** only after the frame's is the redirect followed (`sessionNews.born.test.mjs`: `a connection made again for a refused update of the names is news' when the update was`)

#### Scenario: A names update the server did not answer
- **WHEN** the update of news content gets no answer, or a 502, or is refused while the page changed its names of its own
- **THEN** the redirect of a moved generation on the connection made again is followed (`sessionNews.born.test.mjs`: `a connection made again for a refused update of the names is news' when the update was`)

#### Scenario: A stream cut by a names update
- **WHEN** an update of the live names is answered 409 while a restarting stream is attached, and the stream's next request is redirected
- **THEN** only the update of news content has the redirect not followed: that of a frame, and one with no answer or a 502, are followed (`sessionNews.born.test.mjs`: `a stream cut by a refused update of the names is followed unless the update was news'`)

#### Scenario: An attempt for news that the server answered
- **WHEN** news cut a stream's connection, and the next attempt is answered with a redirect of the framework, an HTTP redirect, a page or a 503, or fails with no answer, a 500 or an answer that breaks off
- **THEN** the stream's next redirect is followed only after the last three (`browser/test/stream.attach.test.mjs`: `a stream that news cut is followed once the connection was lost meanwhile`)

#### Scenario: Answered more than once
- **WHEN** news cut a stream's connection, two attempts in a row are answered with a redirect, and then one opens nothing again or fails with no answer
- **THEN** the stream, reading directly by then, is followed only after the failure (`stream.attach.test.mjs`: `a stream that news cut is not followed however often the server answers without a connection`)

#### Scenario: An HTTP redirect of the news' connection
- **WHEN** the connection made for news is answered with an HTTP redirect four times, and then opens and frames a moved generation
- **THEN** nothing navigates, at the redirects nor at the frame (`sessionNews.born.test.mjs`: `an HTTP redirect of the news' connection navigates nothing, and is tried again as after a loss`)
