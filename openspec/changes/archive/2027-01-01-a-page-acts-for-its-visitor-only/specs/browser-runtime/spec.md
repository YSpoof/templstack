## ADDED Requirements

### Requirement: Every request of a page names its visitor
Every request the runtime stamps with the page's build, a procedure call, a
stream, a form in place, an upload hook, a shard, a resource, the live
connection and an update of its names, SHALL carry `X-Templstack-Visitor`: the
tag the page sends now, which is the tag of the page on screen or one it adopted
since. It SHALL be `""` for a page that names no one, `?` for a page a shared
cache may keep, and absent for a tag that cannot be read. A request that is not
the runtime's, and one of a page without a build, SHALL carry none. The page data
request of a view navigation SHALL name the same tag, and `""` for a page with
another visitor's content. A request made while the old page is
removed SHALL name the old page's tag.

#### Scenario: Every kind
- **WHEN** a page of a tag, of none, of `?` or of an unreadable tag sends each kind of request
- **THEN** each names the tag, `""`, `?` or nothing (`browser/test/visitor.test.mjs`: `every kind of request names the page's visitor: a visitor's tag` and its three siblings, `an upload hook's request names the page's visitor: ...`)

#### Scenario: Not the runtime's
- **WHEN** a request lacks the runtime's header, or the page announces no build
- **THEN** no tag is added (`visitor.test.mjs`: `a request that is not the runtime's, and a page without a build, name no one`)

#### Scenario: As the old body is removed
- **WHEN** removing a focused field of the page left makes a call
- **THEN** the call names the old page's tag (`visitor.test.mjs`: `a change as the old body is removed calls with the old page's tag`, `a change as the old page region is removed calls with the old page's tag`)

#### Scenario: The names of the server
- **WHEN** the runtime's constants are read
- **THEN** its header names, its word `changed` and its refusal status are the server's (`ui` `TestVisitorNamesInTheRuntime`)

#### Scenario: A view navigation
- **WHEN** a view navigation is sent by a page whose session was renewed, or by a page of no one that became ann's
- **THEN** it names the new tag (`browser/test/visitor.mixedView.test.mjs`: `a view navigation from a page whose session was renewed names the new tag and keeps its layouts`, `a view navigation from a page of no one that became ann's names her, and no frame`)

### Requirement: A page adopts a new tag only along its own
A page SHALL send a tag an answer gives from then on only:

- on the answer to a request of its parts, when the request was sent with a tag
  the page has held since it was shown and the page still takes tags; a tag
  given to a request sent as `""` only while the page still sends `""`;
- on the answer to a page fetch, shown or not, whatever its status and also one
  that names no build, as a declined prefetch, when
  `X-Templstack-Visitor-From` is a tag the page has held since it was shown and
  the page still takes tags.

Of several the last to arrive counts, as its cookie is the one the browser
holds. Adopting a tag SHALL drop the pages fetched ahead and remove the
session mark. A page shown whole SHALL send its own tag and forget what was
adopted, and a swap of the page region alone SHALL leave the tag as it is. But
where the swap of the body carried something over, a kept element, a kept
attribute or what was entered, from a page that takes no tag any more, or that
sends another tag, not `""`, than the arriving page's (one it took while a view
transition held the swap, or that of a renewed session), the tag, the adopted
tags and the lock SHALL stay as they were. The page is of the visitor whose tag
it sends, also for what a navigation keeps (capability `client-navigation`, "No
page swap for another visitor") and for its snapshots.

#### Scenario: A tag given
- **WHEN** an answer to a call gives a tag
- **THEN** every later request names it and the live connection is made again with it (`browser/test/visitor.test.mjs`: `a tag an answer gives is sent from then on, by every kind of request`, `a page that names no one takes the tag of who signed in on it`)

#### Scenario: Two in flight
- **WHEN** two requests, or two page fetches, renewed the session and are answered in either order
- **THEN** the page sends the tag of the answer that arrived last (`visitor.test.mjs`: `two in flight: the last to arrive gives the tag, as its cookie is the browser's`, `two fetches that renewed the same session: the last to arrive gives the tag; another visitor's never`)

#### Scenario: A page fetch
- **WHEN** a prefetch or a navigation is answered with a renewal from the page's own tag, from another's, or without both headers
- **THEN** only the first gives the page the tag (`visitor.test.mjs`: `a prefetch whose session was renewed from the page's own gives its tag; any other gives none` and its two siblings, `a navigation superseded after its answer: the page that stays takes the tag of the session renewed`, `a page whose tag cannot be read takes none from a renewal`)

#### Scenario: A page shown
- **WHEN** a page is shown after a tag was adopted, or an answer arrives for a request of the page before
- **THEN** the page sends its own tag, and another visitor's page takes nothing (`visitor.test.mjs`: `an adopted tag ends at a page shown, which sends its own`, `an answer to a request of a page that left gives nothing to another visitor's, and marks nothing`, `a navigation shown sends its own page's tag, whatever its answer gave`, `boot sends the page's tag, then the adopted one; a refresh shows the next page, which sends its own`)

#### Scenario: A layout that outlives its page
- **WHEN** a request of a layout is answered after the next page of the same tag is shown
- **THEN** a renewal is adopted and a session started in place of it is not (`browser/test/visitor.another.test.mjs`: `a request of a layout that outlives its page gives the next page a renewal, never another visitor`)

#### Scenario: Pages fetched ahead
- **WHEN** the page adopts a tag while it holds a page fetched ahead
- **THEN** a click asks for that page again (`visitor.test.mjs`: `a tag adopted drops the pages fetched ahead, the old one's: the click asks again`)

#### Scenario: In Chrome
- **WHEN** a page of no one signs in and stays, or a page's procedure or a prefetch renews its session
- **THEN** its next act names the tag given and runs (`browser/e2e/visitor` `TestVisitorSignInStays`, `TestVisitorRenewedByAnAct`, `TestVisitorRenewedByAPrefetch`)

#### Scenario: A tag taken while the swap waits, or before the page arrives
- **WHEN** a renewal or a sign-in from no one is answered while a view transition holds a swap that carries a kept element, or a page still rendered for the session before a renewal arrives
- **THEN** the page shown goes on with the new tag (`browser/test/visitor.kept.test.mjs`: `a renewal that comes while a transition holds the swap, which carries a kept element: the page shown stays that visitor's`, `a sign-in on a page of no one that comes while a transition holds the swap, which carries a kept element: the page shown stays that visitor's`; `browser/test/visitor.now.test.mjs`: `a page on its way when the session was renewed is the same person's: the layouts stay, and the page sends the new tag`)

### Requirement: A page whose session may be another visitor's takes no more tags
A page that names a visitor SHALL take no more tags, until a page is shown
whole that the swap carried nothing into ("A page adopts a new tag only along
its own"), once the answer to a request it sent with a tag it holds either brings
another visitor's content, or says that the request started or ended a session
(`X-Templstack-Live: reconnect`, not on the live connection's answer) without
giving a tag, or gives a second sign-in to a page that was of no one. It SHALL
then send again the tag that request was sent with, unless that was `""`, so
that a renewal whose cookie is stored last cannot have what the page holds act for the first
visitor. A page that names no one is not affected. A refused act, and the live
connection's answer, SHALL NOT have this effect. As a cost, a read sent between
the moment a renewal's cookie is stored and the moment its answer is read may be
marked and hold the same person's page so until it is refreshed.

#### Scenario: A renewal after another's sign-in or content
- **WHEN** a renewal is answered after an answer that started another session in place, or brought another visitor's content, or the reverse order
- **THEN** the page sends its first tag and takes no later one (`browser/test/visitor.another.test.mjs`: `a renewal that arrives after a sign-in as another person, which stayed, is not taken`, `a renewal that arrives after another visitor's part is not taken`, `another visitor's part that arrives after a renewal takes the tag back`; `browser/test/visitor.test.mjs`: `a session change leaves changed, and a tag its answer gives is not taken`, `a page fetched ahead marks nothing, and a renewal leaves changed: the page holds another visitor's parts`)

#### Scenario: Two sign-ins in flight
- **WHEN** two requests of a page of no one each sign someone in
- **THEN** the first answer's tag is taken and no other (`visitor.another.test.mjs`: `of two sign-ins in flight on a page of no one the first is taken, whoever's the last`)

#### Scenario: What does not hold it
- **WHEN** the page's own act was refused, or its live connection's answer is marked, or a page of no one hears of a session change that names no one
- **THEN** it still takes the renewal or the sign-in (`visitor.another.test.mjs`: `a page whose own act was refused, or whose live connection is another's, still takes a renewal under way`, `a page of no one goes on with none after a change that names no one`)

#### Scenario: In Chrome
- **WHEN** a poll that renews ann's session is answered after a function signed bob in on the page
- **THEN** the page does not take the tag told, the server refuses its next act, and its next poll locks it (`browser/e2e/visitor` `TestVisitorRenewedAfterASwap`)

#### Scenario: Something carried into the next page
- **WHEN** a page whose act started another session in place is replaced by a page that keeps an element or an attribute of it, or refreshed, and a renewal of the first session is answered then
- **THEN** it takes the renewal only where the page before would have (`browser/test/visitor.kept.test.mjs`: `a page shown with a kept element takes a renewal only where the page before did`, `a page shown with what was entered, a refresh, takes a renewal only where the page before did`, `a page shown with a kept attribute takes a renewal only where the page before did`)

### Requirement: A page with another visitor's content sends no act
A page that names a visitor holds another visitor's content, and is locked,
once a success answer to a request of its parts, sent with a tag it holds and
not the live connection's own, says `changed`, or its live connection brings
content (capability `live-shards`). Until a page is shown whole that the swap
carried nothing into, every request the runtime stamps with the page's build
and did not mark as a read SHALL NOT be sent: it fails at once as the server's
refusal does, status 412 and `visitor changed`. The reads are a shard's, a
resource's, the live connection's request, its names update and detach, a
restarting stream, attached or direct, and the upload hook `abort`; they SHALL
go on. So a procedure call, a stream without `ui.Restart`, a form and the
upload hooks `begin`, `sign` and `complete` are not sent, nor a request of a
kind added later that nobody marked. Page fetches, prefetches and checks do not
pass this gate. A page that names no one is never locked. The server cannot
refuse these acts itself: an application's name for a visitor is the same after
a renewal.

#### Scenario: Acts
- **WHEN** a shard's answer marked `changed` arrived and the page calls a procedure, reads a stream or submits a form, with or without an upload
- **THEN** nothing is sent, `Failed()` is `visitor changed`, and once a page is shown, also one of the same tag, the act is sent (`browser/test/visitor.mixed.test.mjs`: `a call of a page with another visitor's content fails as visitor changed, and nothing is sent` and its siblings for `stream`, `form` and `form with an upload`)

#### Scenario: Reads go on
- **WHEN** such a page asks for a shard or a resource, makes or renames its live connection, attaches, detaches or directly reads a restarting stream, or is hidden while it uploads
- **THEN** the request is sent, of the uploads' hooks the `abort` alone (`browser/test/visitor.reads.test.mjs`: `a locked page asks for a shard`, `a locked page asks for a resource`, `a locked page makes its live connection again`, `a locked page changes the names of its live connection`, `a locked page attaches a restarting stream, and detaches it`, `a locked page reads a restarting stream directly where the connection is full`, `a locked page aborts the uploads it began, and sends no other hook`; `browser/test/visitor.mixed.test.mjs`: `a page with another visitor's content still reads, its restarting stream too`)

#### Scenario: A page of no one
- **WHEN** the same answer reaches a page that names no one
- **THEN** it goes on acting (`visitor.mixed.test.mjs`: `a page of no one goes on acting: no content is another visitor's there`)

#### Scenario: A region swap
- **WHEN** a page with layouts holds a request that started another session in place, and the region alone is swapped
- **THEN** it still takes no tag (`visitor.mixed.test.mjs`: `a region swap leaves the page's tag and its lock: the layouts are the page's before`)

#### Scenario: A kind of request nobody marked
- **WHEN** a locked page sends a stamped request of another kind
- **THEN** it is answered 412 and `changed` without being sent, and the same request marked as a read is sent (`browser/test/visitor.reads.test.mjs`: `a locked page refuses a request of a kind nobody marked as a read`)

#### Scenario: Locked while a swap waits
- **WHEN** another visitor's content comes while a view transition holds a swap
- **THEN** the page shown stays locked where the swap carries a kept element, and acts where it carries nothing; a locked page carries none into the next (`browser/test/visitor.kept.test.mjs`: `another visitor's content that comes while a transition holds the swap, which carries a kept element: the page shown stays locked`, `another visitor's content that comes while a transition holds the swap, which carries nothing: the page shown acts`, `a locked page carries no kept element into the next, which acts again`)

#### Scenario: In Chrome
- **WHEN** ann's page left open got bob's content, after bob signed in elsewhere, a renewal nobody declared, the same person signing in again, a middleware or a function that signed bob in on it
- **THEN** it sends no act, keeps what was typed and stays until it is refreshed or left, and the next page is shown whole and acts (`browser/e2e/visitor` `TestVisitorActRefused`, `TestVisitorRenewedUndeclared`, `TestVisitorSignedInAgain`, `TestVisitorSwappedByMiddleware`, `TestVisitorSwappedInPlace`, `TestVisitorRenewedAfterASwap`, `TestVisitorLockedPageReplacedWhole`)

### Requirement: A page of another visitor is marked, and never navigates by itself
On an answer below 500 that carries `X-Templstack-Session: changed` the `html`
element SHALL get `data-templstack-session="changed"`, for the page's styles.
Of `gone` and `changed` the last answer counts. An answer to a request sent with
a tag the page no longer sends SHALL NOT mark it, but one that brought another
visitor's content and locked the page SHALL. A page fetched ahead SHALL NOT
mark it. The mark SHALL be removed by a page shown, a return from the
back-forward cache and an adopted tag, and not by a live shard kept or an answer
that says the session changed. A page that holds another
visitor's content SHALL carry the mark, from the answer or frame that locked
it and again from the back-forward cache, until it is unlocked ("A page with
another visitor's content sends no act"); a
guard's `gone` said after that SHALL stand through later frames of the live
connection. The runtime SHALL NOT reload, refresh
or navigate for `changed`, and `changed` SHALL drop a refresh a `gone refresh`
waits with.

#### Scenario: Every read marks
- **WHEN** a shard, a resource, the live connection or a names update is answered with `changed`
- **THEN** the page is marked, shows what it got, and nothing moves or fails (`browser/test/visitor.test.mjs`: `the mark comes from the answer of every read, which is shown`; `browser/e2e/visitor` `TestVisitorReadMarks`)

#### Scenario: Which word counts
- **WHEN** answers say `gone`, `changed` and `gone`, one of 500 says `changed`, or `changed` is about a tag the page left
- **THEN** the last word marks, and the others mark nothing (`visitor.test.mjs`: `gone and changed: the last word counts`, `an answer of 500 or more marks nothing`, `changed about a tag the page no longer sends marks nothing; the act fails all the same`, `changed takes back the refresh a hidden page waits with`)

#### Scenario: What removes it
- **WHEN** a marked page gets a live shard kept, is shown anew or comes back from the back-forward cache
- **THEN** the shard leaves `changed` and removes `gone`, and a page shown removes either (`visitor.test.mjs`: `a live shard kept again leaves changed, and takes gone`, `a page shown takes the mark, one from the back-forward cache too`)

#### Scenario: Content of another visitor
- **WHEN** a page with another visitor's content comes back from the back-forward cache
- **THEN** it keeps the mark and sends no act (`browser/test/visitor.mixed.test.mjs`: `the mark of a page with another visitor's content stays as it comes from the back-forward cache`)

#### Scenario: The answer that locks
- **WHEN** another visitor's content answers a request of a tag the page no longer sends
- **THEN** the page is locked and marked (`browser/test/visitor.mixed.test.mjs`: `another visitor's part that answers a request of an older tag locks the page with the mark`)

#### Scenario: A guard's word on a locked page
- **WHEN** a guard says `gone` on a locked page and another frame comes over the live connection
- **THEN** the page stays marked `gone` (`browser/test/visitor.mixed.test.mjs`: `a guard's word on a locked page stays as more frames come over the live connection`)

### Requirement: A refused act fails as visitor changed
A 412 answer whose `X-Templstack-Session` is exactly `changed` SHALL fail the
act as any failure does: `Failed()` SHALL read `visitor changed`, and
`templstack:error` and `on.Failure` SHALL carry that reason with the status 412.
It SHALL NOT count as a page of another build, whatever it names, and what was
entered stays on the screen. Where the header is a guard's `gone` or
`gone refresh` instead, the act fails as `status 412` and the guard's word is
followed.

#### Scenario: Each kind of act
- **WHEN** a call, a stream, a form or an upload hook is refused
- **THEN** it fails as `visitor changed`, the page is marked, and nothing more is requested (`browser/test/visitor.test.mjs`: `a refused call fails as visitor changed, and nothing else happens` and its siblings for `stream`, `form` and `upload hook`; `the text and the reason of a refused act are the shared table's`)

#### Scenario: Other 412s
- **WHEN** an act is answered 412 with another build, with the application's own status, or with the refusal and a build
- **THEN** the first reloads as a stale page, the second is `status 412`, the third is `visitor changed` (`visitor.test.mjs`: `the build's 412 still reloads, and an application's own is a status`, `a refusal is never the build's 412, whatever it names`)

#### Scenario: A guard's word
- **WHEN** the refusal carries `gone` or `gone refresh`
- **THEN** the failure is `status 412`, the page is marked `gone` and refreshes only when asked (`visitor.test.mjs`: `a refused act whose guard said gone fails with its status, and the guard's word is followed`)

#### Scenario: In Chrome
- **WHEN** ann's page left open acts once the browser is bob's and before it got bob's content, or after a function signed bob in on it
- **THEN** the server refuses it, nothing is written, the page says `visitor changed`, keeps what was typed and stays (`browser/e2e/visitor` `TestVisitorActRefused`, `TestVisitorSwappedInPlace`, `TestVisitorRenewedAfterASwap`)

## MODIFIED Requirements

### Requirement: The page marks a session that a guard says is gone
The page SHALL learn that its session is gone from the response header
`X-Templstack-Session` alone, with the exact value `gone` or `gone refresh`,
on an answer below 500 to a request of the runtime, the live connection's
included, or on a page of its build that a navigation or a refresh fetches in
place. A page fetched ahead of a visit, a navigation's check, a status, a
refused connection, another tab's news and any other value SHALL say nothing.
On such an answer the `html` element SHALL get
`data-templstack-session="gone"`, for the page's styles. The attribute SHALL
be removed only when:

- the page adopts a new tag ("A page adopts a new tag only along its own");
- a page is shown: one the runtime shows in place, the one fetched with the
  header included, or this one again from the back-forward cache;
- the live connection opens with a live shard kept, and its answer carried no
  `X-Templstack-Session`;
- an answer other than the live connection's own says that the session
  started or ended (`X-Templstack-Live: reconnect`), one to a request made for
  another tab's news included.

The same attribute holds `changed` ("A page of another visitor is marked, and
never navigates by itself"): a live shard kept and an answer that says the
session changed SHALL leave that value.

When one answer says both that the session changed and that it is gone, gone
SHALL win. A page whose answers never carry the header SHALL never have the
attribute.

#### Scenario: The live connection and a shard
- **WHEN** the live connection's answer, or a shard's, carries `gone`
- **THEN** the `html` element has the attribute and the page is not fetched again (`browser/test/sessionGone.test.mjs`: `gone on the live connection's answer marks the page, and refreshes nothing`, `gone on a shard's answer marks the page`)

#### Scenario: Nothing but the header
- **WHEN** a shard is answered a bare 401, another one an unknown value, another tab's news arrives and the live connection is refused
- **THEN** the page has no attribute and is not fetched again (`browser/test/sessionGone.test.mjs`: `a bare 401, a refused connection, news and an unknown word say nothing`)

#### Scenario: A page fetched ahead or checked
- **WHEN** the answer to a prefetch or to a navigation's check says `gone refresh`
- **THEN** the page on screen is not marked, while the same answer to the fetch of a visit marks it (`browser/test/sessionGone.test.mjs`: `a page fetched ahead, or by the view's check, says nothing of the page on screen`)

#### Scenario: An answer of 500 or more
- **WHEN** a shard is answered 500 or 503 with `gone refresh`
- **THEN** the page is neither marked nor fetched again (`browser/test/sessionGone.test.mjs`: `an answer of 500 or more knows nothing of the session`)

#### Scenario: A live shard kept again
- **WHEN** a connection keeps a live shard while its answer says `gone`, and a later connection keeps it with an answer that says nothing
- **THEN** the first leaves the attribute and the second removes it (`browser/test/sessionGone.test.mjs`: `a live shard kept again clears the mark; a kept one beside a refused one does not`)

#### Scenario: The session changed
- **WHEN** a marked page gets an answer with `X-Templstack-Live: reconnect`, to a request of its own or one made for another tab's news
- **THEN** the attribute is removed (`browser/test/sessionGone.test.mjs`: `an answer that says the session changed clears the mark, by news too`)

#### Scenario: Both in one answer
- **WHEN** an answer carries `X-Templstack-Live: reconnect` and `X-Templstack-Session: gone`
- **THEN** the page has the attribute (`browser/test/sessionGone.test.mjs`: `an answer that ended the session and says it is gone marks the page`)

#### Scenario: A page shown
- **WHEN** a marked page is shown anew, or again from the back-forward cache
- **THEN** the attribute is removed (`browser/test/sessionGone.test.mjs`: `a page shown clears the mark, one from the back-forward cache too`)

#### Scenario: A navigation in place
- **WHEN** the started runtime gets an answer with `gone`, and a navigation then shows a page
- **THEN** the answer marks the page and the shown page has no attribute (`browser/test/sessionGone.test.mjs`: `boot hears the guards, and a page a navigation shows clears the mark`)

### Requirement: A page told that its session is gone may fetch itself again
On `gone refresh` the page SHALL fetch itself again in place, as
`ui.RefreshPage()` does, for the answer to a request of its parts (a shard, a
resource, a procedure and the like), the live connection's and a names
update's included. The mark alone SHALL be set for a page fetched in place,
for an answer whose redirect the runtime follows and for a request that
another tab's news led to. The refresh is for a session the server lost or
let expire: a tab nobody touched SHALL NOT be fetched again because another
tab signed out, so:

1. "gone" SHALL be learnt only as "The page marks a session that a guard says
   is gone" says.
2. Another tab's news of a session change SHALL count from the moment it is
   heard, with or without live parts and however long acting on it is held
   back; a return from the back-forward cache counts as news. It drops a
   refresh that waits.
3. After news, answers of the live connection SHALL only mark until a page is
   shown, and all other answers until a page is shown or the visitor acts: a
   trusted `keydown`, `pointerdown`, `click` or `input`, not `change`.
4. From the moment the server ends the live connection with `reconnect`, the
   answers other than the live connection's SHALL be held as in 3, before the
   next connect is answered and when it fails. The live connection's own
   answers SHALL only mark until it opens again, however many attempts that
   takes, or until a page is shown; an act of the visitor does not end this.
   One that says "gone" SHALL count as news. An open that keeps a name of the
   page (a shard, a resource or an event), or that a page without names makes
   for its streams, and whose answer does not say "gone", SHALL end this hold
   of the live connection's answers, and not that of news heard before the
   frame or since. A refused open, which keeps none of the names listed, SHALL
   NOT end it, nor SHALL hiding the page and showing it again. Note: a page
   shown while the first connect after the frame is under way does not free the
   answer to that connect, which only marks.
5. A live shard kept, an answer that says the session changed and a
   back-forward cache return SHALL remove the attribute but not the memory of
   the news; a page shown SHALL clear both.
6. A refresh SHALL run at most once a minute per tab, counted in
   `sessionStorage`, only while the page is visible, a hidden page waiting
   until it is shown, and never while a leave guard is true (the visitor SHALL
   NOT be asked), a document load is under way or there is no
   `sessionStorage`.
7. A later answer that says `changed`, the session being another visitor's,
   SHALL drop a refresh that waits.

The page still refreshes on a connect after a real loss, with no news, no
renewed connection that said "gone" since it was shown and no renewal that
waits for its open (a server restart), and
on the answer to a shard, a poll or a stream with no news and no renewed
connection since the visitor's last act or since it was shown.

The page only marks: on any ask, poll, stream or live retry after news in an
untouched tab; on live answers after news, also once the visitor acted; on an
expiry found as the server renews the connection, one by a server that lost
its sessions between the `reconnect` frame and the next open included; on a
page fetch; and on a followed redirect. An answer that arrives before the news
is heard, with no renewal that holds it, MAY still refresh: with a session
cookie of its own, the application's guard is what tells signed out from
expired.

#### Scenario: A server restart
- **WHEN** the reconnect after a loss is answered `gone refresh`
- **THEN** the page is marked and fetched again once (`browser/test/sessionGone.test.mjs`: `a server restart: gone refresh on the reconnect fetches the page again, once`)

#### Scenario: A part's answer, and a followed redirect
- **WHEN** a shard is answered 401 with `gone refresh`, and on another page a shard is answered with a redirect to `/login` and the same header
- **THEN** the first page is fetched again; the second is marked, follows `/login` and is not fetched again (`browser/test/sessionGone.test.mjs`: `gone refresh on a part's answer: a refresh, but none beside a redirect that is followed`)

#### Scenario: A names update
- **WHEN** a names update is answered 204 or 409 with `gone refresh`, the update of the page's own change or one that follows from news
- **THEN** the page's own is fetched again, and the other only marked (`browser/test/sessionGone.test.mjs`: `a names update's answer, 204 or 409: led it refreshes, by another tab's news it only marks`)

#### Scenario: A page fetched in place
- **WHEN** the answer to a navigation's page says `gone refresh`
- **THEN** the page is marked and not fetched again (`browser/test/sessionGone.test.mjs`: `a page's own fetch, a navigation's or one ahead, marks but does not refresh`)

#### Scenario: Another tab's news
- **WHEN** another tab's news makes the page ask and connect again, and both are answered `gone refresh`
- **THEN** the page is marked and not fetched again (`browser/test/sessionGone.test.mjs`: `another tab's news: neither its connection nor its asks refresh the page`)

#### Scenario: News while the page was hidden or its connection lost
- **WHEN** news arrives while the page is hidden or its live connection is lost, and the attempt after it is answered `gone refresh`
- **THEN** the page is not fetched again (`browser/test/sessionGone.news.test.mjs`: `news heard while the page was hidden, or its connection lost: the attempt after it refreshes nothing`)

#### Scenario: A public shard kept after news
- **WHEN** after news an open keeps a live shard, and the connection is made again after the page was hidden, after a loss or after the server's `reconnect`
- **THEN** the kept shard removes the attribute, and the later `gone refresh` only marks (`browser/test/sessionGone.news.test.mjs`: `an open that kept a public shard after the news: a later attempt refreshes nothing`)

#### Scenario: Until the visitor acts
- **WHEN** after news and a failed attempt the parts are answered `gone refresh`, after a script's event, and then after a `pointerdown` of the visitor
- **THEN** only the last one fetches the page again (`browser/test/sessionGone.news.test.mjs`: `news, then a failed attempt: what the parts ask refreshes nothing until the visitor acts`)

#### Scenario: What counts as an act
- **WHEN** after news the visitor's `keydown`, `pointerdown`, `click` or `input`, or a `change`, precedes a shard's `gone refresh`
- **THEN** the page is fetched again after each but the `change` (`browser/test/sessionGone.news.test.mjs`: `a key, a pointer, a click and an input are acts; a change, which a removed field fires, is none`)

#### Scenario: An act does not free the live connection
- **WHEN** after news the visitor acts and the live connection is answered `gone refresh`, and again after a page was shown
- **THEN** only the second fetches the page again (`browser/test/sessionGone.news.test.mjs`: `after news, an act does not free the live connection's answers: only a page shown does`)

#### Scenario: A page without live parts
- **WHEN** a page without a live connection hears news and its poll is answered `gone refresh`
- **THEN** the page is not fetched again, as it is without the news (`browser/test/sessionGone.news.test.mjs`: `a page without a live connection hears news: its poll refreshes nothing`)

#### Scenario: News whose act is held back
- **WHEN** news arrives while acting on it is held back, and an ask or a retry after a loss is answered `gone refresh`
- **THEN** the page is not fetched again (`browser/test/sessionGone.news.test.mjs`: `news whose act is held back counts at once: an ask, or a retry after a loss, refreshes nothing`)

#### Scenario: News drops a waiting refresh
- **WHEN** a hidden page is told `gone refresh`, news arrives, and the page is shown
- **THEN** it is not fetched again (`browser/test/sessionGone.news.test.mjs`: `news drops a refresh that waits for the page to be shown`)

#### Scenario: Back from the back-forward cache
- **WHEN** a marked page is shown again from the back-forward cache and its attempt is answered `gone refresh`
- **THEN** the attribute was removed and the page is not fetched again (`browser/test/sessionGone.news.test.mjs`: `back from the back-forward cache, where news may have been missed: the attempt refreshes nothing`)

#### Scenario: What forgets the news
- **WHEN** after news an answer to an ask by news says that the session changed, or instead a page is shown, and a connect after a loss is answered `gone refresh`
- **THEN** only the page shown lets it fetch the page again (`browser/test/sessionGone.news.test.mjs`: `a session change in an answer to an ask by news does not forget the news; a page shown does`)

#### Scenario: The server's reconnect frame and another tab's sign-out
- **WHEN** the server ends the connection with `reconnect`, news arrives before the next answer, after it or never, and the answers say `gone refresh`, also after a later loss
- **THEN** the page is marked and never fetched again (`browser/test/sessionGone.news.test.mjs`: `another tab signs out: the server's reconnect frame, before or after the news, refreshes nothing`)

#### Scenario: An expiry found at a renewal
- **WHEN** the connect after the server's `reconnect` and then a shard say `gone refresh`, and later the visitor acts or a page is shown and a shard says it again
- **THEN** only the last answer fetches the page again (`browser/test/sessionGone.news.test.mjs`: `an expiry found as the server renews the connection waits for the visitor's act, or a page shown`)

#### Scenario: A stream after a renewal
- **WHEN** after the server's `reconnect` a stream that attaches again is answered `gone refresh`, the connect's answer saying it too or nothing
- **THEN** the page is not fetched again (`browser/test/sessionGone.news.test.mjs`: `the server's reconnect frame: the stream that attaches again refreshes nothing`)

#### Scenario: Asked before the renewed connection is answered
- **WHEN** after the server's `reconnect` a part is answered `gone refresh` while the connect is unanswered, or after it failed, and again after the visitor acts
- **THEN** the first answer only marks and the second fetches the page again (`browser/test/sessionGone.news.test.mjs`: `the server's reconnect frame holds what the parts ask at once: before its connect is answered, or when it fails`)

#### Scenario: A renewed connection that does not open at once
- **WHEN** after the server's `reconnect` the connect gets no answer, once or twice, or a 503, and the retry is answered `gone refresh`, as is one after a later loss
- **THEN** the page is marked and never fetched again (`browser/test/sessionGone.news.test.mjs`: `the server's reconnect frame, then a connect it does not open: the retry refreshes nothing, nor one after it`)

#### Scenario: What ends the hold of a renewal
- **WHEN** after the server's `reconnect` the connect gets no answer, the retry opens and says nothing of the session, or instead a page is shown, and the next connect says `gone refresh`
- **THEN** the page is fetched again (`browser/test/sessionGone.news.test.mjs`: `the retry that opens and says nothing is gone, or a page shown, ends the hold of the server's reconnect frame`)

#### Scenario: An open that keeps no shard
- **WHEN** a page that listens to a server event alone gets the server's `reconnect`, the connect gets no answer, the retry opens with the event kept and says nothing of the session, and the connect after a loss says `gone refresh`
- **THEN** the page is fetched again (`browser/test/sessionGone.news.test.mjs`: `a page with a server event alone: the retry that opens ends the hold too, though it keeps no shard`)

#### Scenario: What does not end the hold of a renewal
- **WHEN** after the server's `reconnect` the connect gets no answer, then the retry's open keeps no name and the session changes in this tab, or instead the page is hidden and shown, and the next connect says `gone refresh`
- **THEN** the page is marked and not fetched again (`browser/test/sessionGone.news.test.mjs`: `the server's reconnect frame, then a refused open, or the page hidden and shown: neither ends the hold`)

#### Scenario: A page shown while the renewed connection is under way
- **WHEN** a page is shown between the server's `reconnect` and the answer to the next connect, which says `gone refresh`
- **THEN** the page is marked and not fetched again (`browser/test/sessionGone.news.test.mjs`: `a page shown while the connect after the server's reconnect frame is under way: that answer only marks`)

#### Scenario: News outlasts the hold of a renewal
- **WHEN** news arrives before the server's `reconnect`, before the next connect is answered or after it failed, the connection opens with nothing said of the session, and the connect after a loss says `gone refresh`
- **THEN** the page is not fetched again (`browser/test/sessionGone.news.test.mjs`: `news before or during the hold of the server's reconnect frame outlasts the open that ends it`)

#### Scenario: A renewal that says nothing
- **WHEN** the connect after the server's `reconnect` says nothing of the session, and the connect after a later loss says `gone refresh`
- **THEN** the page is fetched again (`browser/test/sessionGone.news.test.mjs`: `a renewal that says nothing is gone leaves the live connection its refresh after a loss`)

#### Scenario: A leave guard
- **WHEN** the page is told `gone refresh` while a leave guard is true
- **THEN** it is marked, not fetched again, and the visitor is asked nothing; with the guard false it is fetched again (`browser/test/sessionGone.test.mjs`: `a leave guard that is true: no refresh, and nobody is asked`)

#### Scenario: Once a minute
- **WHEN** two answers say `gone refresh` at once and a third a minute later
- **THEN** the page is fetched again once for the first two and once more for the third (`browser/test/sessionGone.test.mjs`: `twice within a minute: one refresh; a minute later another`)

#### Scenario: No session storage
- **WHEN** a page without `sessionStorage` is told `gone refresh`
- **THEN** it is marked and not fetched again (`browser/test/sessionGone.test.mjs`: `without session storage nothing stops a loop: no refresh`)

#### Scenario: A hidden page
- **WHEN** a hidden page is told `gone refresh` twice and is then shown, hidden and shown again
- **THEN** it is fetched again once when first shown, and not at all when a page was shown before that (`browser/test/sessionGone.test.mjs`: `a hidden page refreshes when it is shown, once, unless the session came back`)

#### Scenario: Another visitor meanwhile
- **WHEN** a hidden page waits to refresh and a later answer says `changed`
- **THEN** it is not fetched again when shown (`browser/test/visitor.test.mjs`: `changed takes back the refresh a hidden page waits with`)

### Requirement: Event on a failed request

The runtime SHALL dispatch `templstack:error` on the page's `document` when a request of a procedure, stream, shard, resource or form failed, after its `Failed()` was set and its pending state and policy turn ended. The detail SHALL be `{ kind, name, status, reason }`: kind `procedure`, `stream`, `shard`, `resource` or `form`; status the HTTP status once headers arrived, else 0, and 0 for a `timeout` whatever arrived before it, and 412 for an act a page with another visitor's content did not send ("A page with another visitor's content sends no act"); reason the text `Failed()` shows. It SHALL NOT bubble nor be cancelable.

#### Scenario: Procedure answered 500

- **WHEN** a call of procedure `posts.remove` is answered with status 500
- **THEN** one `templstack:error` with detail `{ kind: "procedure", name: "posts.remove", status: 500, reason: "status 500" }` reaches a listener on `document`

#### Scenario: Retry from the listener

- **WHEN** a listener of `templstack:error` for a `drop` procedure calls it again
- **THEN** `Pending()` is false inside the listener and the new call is sent

#### Scenario: No answer

- **WHEN** a shard request fails without an answer, or a form submission is refused in the browser as too large
- **THEN** the event's status is 0 and its reason is `network` or `too large`

#### Scenario: A timeout after the headers

- **WHEN** a shard's, a resource's or a form's answer has its headers but its body does not end within the limit
- **THEN** the event's status is 0 and its reason is `timeout` (`browser` `shard.limit.test.mjs`: `an answer whose body never ends times out`; `resource.limit.test.mjs`: `an answer whose body never ends times out`; `form.limit.test.mjs`: `an answer whose body never ends times out`)
