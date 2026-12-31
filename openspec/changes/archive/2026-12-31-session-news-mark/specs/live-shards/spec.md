## ADDED Requirements

### Requirement: The mark of a session change
The mark of a session change SHALL be a cookie that script may read, named
`__Host-templstack-news` or `templstack-news`, which the server sets for an
answer no script sees ("An application tells of its own session change",
capability `sessions`). A page SHALL take it by deleting
each of the two names it finds, with `Path=/; Max-Age=0`, and `Secure` for the
prefixed name, and SHALL have found a mark when a cookie of either name went.
The mark SHALL count by its presence, whatever its value, also an empty one. A
cookie that outlives its deletion, as one of another domain or path does,
SHALL NOT count; a mark beside it that goes SHALL, also one of the same
name. A document that may not
read its cookies SHALL be as one without the mark. An element of the page named
`cookie` SHALL NOT hide it.

#### Scenario: Either name
- **WHEN** a document that has the mark under one name or both, among other cookies, takes it, and takes it again
- **THEN** it finds it once, deletes each name found with its own line and keeps the other cookies (`browser/test/sessionNews.mark.test.mjs`: `the mark is taken under each of its names, and nothing else is`)

#### Scenario: The names the server sends
- **WHEN** `ui.Assets` serves `sessionMark.js`
- **THEN** it takes the mark under `templstack-news` and `__Host-templstack-news`, the names the server writes (`ui` `TestSessionNewsNamesInTheScript`)

#### Scenario: Cookies that only look like it
- **WHEN** the document's cookies have names with more before or after the mark's, `__Secure-templstack-news`, or a value that names it
- **THEN** there is no mark and nothing is written (`sessionNews.mark.test.mjs`: `a cookie that only looks like the mark is none`)

#### Scenario: Any value
- **WHEN** the mark's value is empty, `0`, `2` or `a=b`
- **THEN** it is found and deleted (`sessionNews.mark.test.mjs`: `the mark counts by its presence, whatever its value`)

#### Scenario: A cookie that stays
- **WHEN** a cookie of a mark's name outlives its deletion and a document of a visitor starts
- **THEN** it is no mark and the document sends its page's tag (`sessionNews.mark.test.mjs`: `a mark that survives its deletion is none: another site's cookie of that name tells no tab at every start`)

#### Scenario: A mark beside one that stays
- **WHEN** a cookie outlives its deletion and a mark of either name, its own too, is set beside it
- **THEN** the mark is found once and deleted, and the other cookie stays (`sessionNews.mark.test.mjs`: `a mark beside one that survives counts, under the same name too`)

#### Scenario: Cookies refused
- **WHEN** reading `document.cookie` throws as a document of a visitor starts
- **THEN** it finds no mark, throws nothing and sends its page's tag (`sessionNews.mark.test.mjs`: `a document that may not read its cookies starts as one without the mark`)

#### Scenario: An element named cookie
- **WHEN** the document's `cookie` member is shadowed by an element of the page
- **THEN** the mark is still found and deleted (`sessionNews.mark.test.mjs`: `an element of the page named cookie does not hide the mark`)

### Requirement: A page that finds the mark tells the other tabs
A document that starts the runtime and finds the mark ("The mark of a session
change") SHALL delete it and send exactly one message of news with the tag null
in place of the one with its page's tag, and SHALL then know no tag. A page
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

#### Scenario: It knows no tag
- **WHEN** a document that found the mark hears the tag of its own page's visitor
- **THEN** it takes it as news (`sessionNews.mark.test.mjs`: `the document that found the mark knows no tag: that of the next document is news to it`)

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

### Requirement: The script element of a page without the runtime
`ui.SessionNewsScript()` SHALL return a component that writes `<script
type="module" src="/_templstack/runtime-HASH/sessionNewsScript.js"></script>`,
`HASH` naming the runtime's directory, with the attribute `nonce`, escaped,
when the render's context has a nonce. In a shard's own answer, whose scripts
never run, it SHALL write nothing. In a page the framework renders (`ui.Page`,
as the generated handler serves) it SHALL write nothing once `ui.Scripts` was
called or in the framework's document, unless the page is `csr=false`, which
loads no runtime: there it SHALL write the element. In a render that holds
nothing of the framework, as a plain handler's, it SHALL write the element,
also beside a `ui.Scripts` of that page; the handler needs only `ui.Assets`
mounted at `AssetsPath` for the files. Where the element stands on a page that
loads the runtime, as one written before `ui.Scripts`, its script SHALL leave
the mark to the runtime ("The script of a page without the runtime").

#### Scenario: A plain handler
- **WHEN** the component is rendered with an empty context, with a nonce and with a nonce holding a quote
- **THEN** it writes the element, the first without `nonce`, the others with it, escaped (`ui` `TestSessionNewsScript`)

#### Scenario: A shard's answer
- **WHEN** the component is rendered in a shard's own render
- **THEN** it writes nothing (`ui` `TestSessionNewsScript`)

#### Scenario: Its files
- **WHEN** `ui.Assets` is asked for `sessionNewsScript.js` and `sessionMark.js` of the runtime's directory
- **THEN** each answers 200 as JavaScript, `Cache-Control: public, max-age=31536000, immutable` (`ui` `TestSessionNewsScriptServed`)

#### Scenario: Beside the runtime
- **WHEN** a page that renders the component is served under a layout that calls `ui.Scripts` and in the framework's document, and then as a `csr=false` page
- **THEN** neither of the first two holds the element, and each `csr=false` one holds it once (`ui` `TestSessionNewsScriptBesideRuntime`)

### Requirement: The script of a page without the runtime
`sessionNewsScript.js` SHALL import no module of the runtime but the one that
takes the mark. It SHALL look as it runs, and again each time its page is
shown from the back-forward cache (`pageshow` with `persisted`), which does
not run it again. Where the page has no script element of the runtime of its
directory and finds the mark ("The mark of a session change"), it SHALL delete
it, send one message on the channel `templstack:session` in the form of the
runtime's, with the tag null ("News of a session change between a browser's
tabs"), and close the channel, so that it keeps the page from no back-forward
cache. Without the mark it SHALL send nothing and write no cookie. On a page
that loads the runtime it SHALL leave the mark to the runtime. Without a
`BroadcastChannel`, or when the browser refuses it, it SHALL still delete the
mark and SHALL NOT throw, nor when the cookies are refused.

#### Scenario: With the mark
- **WHEN** the script runs on a page whose browser has the mark under either name
- **THEN** it deletes it, keeps the other cookies, sends one message `[1, "session", {id, tag: null}]` and holds no channel open (`browser/test/sessionNewsScript.test.mjs`: `a page that finds the mark deletes it, posts one message without a tag and keeps no channel open`)

#### Scenario: A tab that hears it
- **WHEN** a tab with the runtime is open as the script runs with the mark
- **THEN** it takes the message as news and connects again (`sessionNewsScript.test.mjs`: `a tab with the runtime takes the message as news`)

#### Scenario: Without the mark
- **WHEN** the script runs on a page whose browser has other cookies alone
- **THEN** nothing is sent and no cookie is written (`sessionNewsScript.test.mjs`: `a page without the mark posts nothing`)

#### Scenario: A page that loads the runtime
- **WHEN** the script runs on a page that has the runtime's script element, with the mark set
- **THEN** nothing is sent and the mark stays (`sessionNewsScript.test.mjs`: `a page that loads the runtime leaves the mark to it`)

#### Scenario: No channel, or no cookies
- **WHEN** `BroadcastChannel` is absent or throws, or `document.cookie` does
- **THEN** nothing is sent and nothing throws (`sessionNewsScript.test.mjs`: `without a BroadcastChannel, or where the browser refuses it or the cookies, nothing is sent and nothing throws`)

#### Scenario: Shown from the back-forward cache
- **WHEN** the script ran without the mark, its page is hidden, the mark is set, and the page is shown, first as no page from the cache and then as one
- **THEN** only the second time it deletes the mark, sends one message with the tag null and holds no channel open (`sessionNewsScript.test.mjs`: `a page shown from the back-forward cache looks again: the handler left the mark while it was away`)

## MODIFIED Requirements

### Requirement: Back-forward cache
A page left for another document SHALL hold no live connection, so the
connection does not keep it out of the back-forward cache; a page restored
from it SHALL connect again. It heard no news of a session change while it
was cached, and no document may have started since the change's mark was left,
so with a `BroadcastChannel` it SHALL first take a mark there is ("A page that
finds the mark tells the other tabs") and then act as on news ("What a tab
does with another tab's news"): every live shard and live resource it shows
asks again, moved or not. Without one it SHALL render what moved.

#### Scenario: Restored page
- **WHEN** a connected page is hidden into the back-forward cache and shown again from it, with no mark of a session change
- **THEN** a connection opens that lists every name with 0, so each live shard renders again, and the tab sends no news (`browser/test/sessionNews.test.mjs`: `a page shown from the back-forward cache acts as on news: it heard none`)

#### Scenario: Restored page in Chrome
- **WHEN** a connected page is left for another site and restored with the back button
- **THEN** `pageshow` reports it as persisted and a connection opens (`examples/live` `TestLiveInTheBrowser`)

#### Scenario: Restored page without a BroadcastChannel
- **WHEN** a page of a browser without `BroadcastChannel` is restored from the cache
- **THEN** a connection opens and only the shards whose generation moved render again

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
shared cache may keep (tag `?`) SHALL send none then. A document that finds
the mark of a session change SHALL send news with the tag null instead,
whatever tag its page names ("A page that finds the mark tells the other
tabs"). A page without live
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

### Requirement: What a tab does with another tab's news
A tab SHALL ignore a message of another kind or shape, an id it has heard (it
remembers the last 64 of the well-formed ones) and a tag equal to the one it
knows. It knows at first its page's tag, `""` for a page that names no
visitor, and none on a page a shared cache may keep or on a document that
found the mark of a session change. News it takes with a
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

### Requirement: Other connections of a changed session
An answer whose request started a session, or ended one the request carried
("A changed session remakes the connection"), unless it is a live
connection's own, SHALL write `["reconnect"]` to every open connection of
this process whose connect carried the session the request carried, and
end it. The server SHALL tell no other
process: a connection there stays bounded by the maximum connection age,
unless a tab of the same browser that noticed the change tells its tab
("News of a session change between a browser's tabs"). The header an
application sets for a session of its own ("An application tells of its own
session change", capability `sessions`) SHALL end no connection of the
server, which knows no such session: the tab that gets the answer makes its
connection again and tells the others.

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
