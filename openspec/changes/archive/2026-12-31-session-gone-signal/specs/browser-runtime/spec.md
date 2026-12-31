## ADDED Requirements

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

- a page is shown: one the runtime shows in place, the one fetched with the
  header included, or this one again from the back-forward cache;
- the live connection opens with a live shard kept, and its answer carried no
  `X-Templstack-Session`;
- an answer other than the live connection's own says that the session
  started or ended (`X-Templstack-Live: reconnect`), one to a request made for
  another tab's news included.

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
   next connect is answered and when it fails. That connect SHALL only mark,
   and if it says "gone" it SHALL count as news. A later attempt of the live
   connection, after that connect failed without saying "gone", MAY refresh.
5. A live shard kept, an answer that says the session changed and a
   back-forward cache return SHALL remove the attribute but not the memory of
   the news; a page shown SHALL clear both.
6. A refresh SHALL run at most once a minute per tab, counted in
   `sessionStorage`, only while the page is visible, a hidden page waiting
   until it is shown, and never while a leave guard is true (the visitor SHALL
   NOT be asked), a document load is under way or there is no
   `sessionStorage`.

The page still refreshes on a connect after a real loss, with no news and no
renewed connection that said "gone" since it was shown (a server restart), and
on the answer to a shard, a poll or a stream with no news and no renewed
connection since the visitor's last act or since it was shown.

The page only marks: on any ask, poll, stream or live retry after news in an
untouched tab; on live answers after news, also once the visitor acted; on an
expiry found as the server renews the connection; on a page fetch; and on a
followed redirect. An answer that arrives before the news is heard, or before
the answer of a renewed connection, MAY still refresh: with a session cookie
of its own, the application's guard is what tells signed out from expired.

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
