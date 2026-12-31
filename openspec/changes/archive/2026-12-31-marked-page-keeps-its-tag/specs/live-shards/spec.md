## MODIFIED Requirements

### Requirement: What a tab does with another tab's news
A tab SHALL ignore a message of another kind or shape, an id it has heard (it
remembers the last 64 of the well-formed ones) and a tag equal to the one it
knows, but for the first such tag after its document found the mark of a session
change ("A page that finds the mark tells the other tabs"). It knows at first its page's tag, `""` for a page that names no
visitor, and none on a page a shared cache may keep. A document that found the
mark of a session change knows its page's tag too, but none when its page names
no visitor ("A page that finds the mark tells the other tabs"). News it takes
with a visitor's tag makes that the known one. After taking news with the tag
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

### Requirement: A page that finds the mark tells the other tabs
A document that starts the runtime and finds the mark ("The mark of a session
change") SHALL delete it and send exactly one message of news with the tag null
in place of the one with its page's tag. It SHALL then know the tag of the
visitor its page names, and no tag when its page names none or a shared cache
may keep it. The page may have been asked for before the change, and a change
may keep the session and so its tag, so the first tag it hears that equals the
kept one SHALL make it, once, drop the pages it fetched ahead and ask its live
parts again, spaced as news is, but SHALL NOT count as another tab's news for
the refresh of a page whose session is gone (capability `browser-runtime`, "A
page told that its session is gone may fetch itself again"); the connection it
makes is held as one made after the server's own `reconnect`. After that, or
after any news it took, an equal tag is ignored; another tag, `""` or null is
news as in any tab. The accepted cost is that a page rendered after the change
asks once for nothing. A page
shown again from the back-forward cache SHALL take the mark as a starting
document does, send that message and then act as on news. A tab that hears it
SHALL take it as news of an answer's header: drop the pages fetched ahead, make
its live connection again and ask every live part, the redirects of those asks
not followed ("What only another tab's news makes a tab ask never navigates
it"), also on a page that names no visitor. Two documents that both find the
mark before either deleted it SHALL both send, and a tab that hears both acts
on them spaced as any news is ("News is spaced and causes no news").

#### Scenario: One message without a tag
- **WHEN** documents of a visitor's page, of a page of no visitor, of a shared cache's and of one that names no tag start with the mark, under each name, and another starts after each
- **THEN** each sends one message with the tag null and deletes the mark, and the next one sends only its own tag (`browser/test/sessionNews.mark.test.mjs`: `a document that finds the mark posts one message without a tag, in place of its own tag's`)

#### Scenario: It knows its own tag
- **WHEN** a document of a visitor's page found the mark, under either name, and then two documents of the same visitor start, and two of another
- **THEN** it drops its fetched pages, connects again and asks its live parts for the first, does nothing for the second, takes the third as news and ignores the fourth (`sessionNews.mark.test.mjs`: `the document that found the mark asks its live parts again for the first page of its own tag, once`)

#### Scenario: It knows no tag
- **WHEN** a document of a page that names no visitor, or of a shared cache's, found the mark, and then a document of no visitor starts
- **THEN** it takes it as news (`sessionNews.mark.test.mjs`: `a document that found the mark and names no visitor knows no tag: the next such document is news to it`)

#### Scenario: A document asked for before the change
- **WHEN** a document whose page names the old session finds the mark, and then documents of the new one start
- **THEN** it takes the first one's tag as news, and not that of a second of the same visitor (`sessionNews.mark.test.mjs`: `a document of the old session that finds the mark takes the next document's tag as news, once`)

#### Scenario: Two documents of one sign-in
- **WHEN** two documents of the same visitor start at once after a sign-in and one takes the mark before the other looks
- **THEN** one message with the tag null and one with the visitor's tag are sent, each acts once, and the one that took the mark does nothing for a third (`sessionNews.mark.test.mjs`: `two documents of one sign-in start at once: each asks its live parts again once`)

#### Scenario: The same tag before and after
- **WHEN** a tab knows a visitor's tag and a document of the same tag starts without the mark, and then one with it
- **THEN** the tab does nothing for the first and acts for the second (`sessionNews.mark.test.mjs`: `the same account signs in again, its tag the same: the mark's news reaches the other tabs`)

#### Scenario: A restart after a plain sign-in
- **WHEN** a page that found the mark is followed by a document of its visitor in another tab, its live connection is lost twice, and its guard answers `gone refresh` each time
- **THEN** it asked its live parts again for the document and fetches itself again once, and not at all when the document was another visitor's (`browser/test/sessionGone.news.test.mjs`: `the page that found the mark refreshes once after a restart, whatever pages of its visitor started since`)

#### Scenario: Its own tag while hidden
- **WHEN** a page that found the mark is hidden, a document of its visitor starts in another tab, and as the page is shown its guard answers the live connection `gone refresh`
- **THEN** it dropped its fetched pages once and fetches itself again once (`sessionGone.news.test.mjs`: `the page that found the mark hears its own tag while hidden: it refreshes for a session lost meanwhile`)

#### Scenario: A tab that hears it
- **WHEN** a tab with two live shards is open as a document of the same visitor starts with the mark
- **THEN** it drops its fetched pages, makes the connection again listing both names with 0 and asks both (`sessionNews.mark.test.mjs`: `a tab takes the mark's news as a header's: it drops its pages, connects again and asks every live part`)

#### Scenario: A guard redirects what it asks
- **WHEN** a tab whose guard redirects to the login hears the mark's news and its ask is refused
- **THEN** it does not navigate (`sessionNews.mark.test.mjs`: `the mark's news never navigates the tab that hears it`)

#### Scenario: Pages of no visitor
- **WHEN** two tabs of pages that name no visitor are open and a third such document starts with the mark
- **THEN** both act, though the one's start told the other nothing (`sessionNews.mark.test.mjs`: `tabs whose pages name no visitor ignore each other's documents, and hear the mark's news`)

#### Scenario: Two documents find it
- **WHEN** two documents each find the mark while a third tab is open
- **THEN** two messages with different ids are sent, the third tab acts at once and once more after the wait, and all go quiet (`sessionNews.mark.test.mjs`: `two documents that both find the mark both post: a tab that hears them acts at once and once more`)

#### Scenario: Shown from the back-forward cache
- **WHEN** a page is hidden into the back-forward cache, the mark is set, and the page is shown again
- **THEN** it deletes the mark, sends one message with the tag null and connects again (`sessionNews.mark.test.mjs`: `a page shown from the back-forward cache takes the mark: no document started since the handler left it`)
