## MODIFIED Requirements

### Requirement: Back and forward fetch again
Going back or forward to an entry of another page SHALL fetch the page
again, so state in the page starts fresh. An entry of the page on screen
that differs only in the page's URL-state keys, none of them a render key
(capability `url-state`), SHALL NOT be fetched: its URL state is set from the
entry's URL. An entry that differs in a render key SHALL be fetched, and so
SHALL every entry when the render of the page on screen got a flash
(capability `url-state`, requirement "A flash goes with the next
navigation").

#### Scenario: State after back
- **WHEN** a visitor raises a counter, follows a link and goes back
- **THEN** the counter shows the value the server rendered

#### Scenario: Back within URL state
- **WHEN** a visitor on `/posts?page=2`, reached by a link from `/posts` that declares `page`, goes back
- **THEN** nothing is fetched and `page` is 1

#### Scenario: Back over a render key
- **WHEN** a visitor on `/a?page=2`, reached by a link from `/a`, where `page` is a render key, goes back
- **THEN** `/a` is fetched and shown (`browser/test/navigate.renderKeys.test.mjs`: `history: back over a render key change shows the earlier page again`, and `api: ...`)

### Requirement: Links to the page on screen
The runtime SHALL set `aria-current="page"` on every link of the page that the
rule "Which links are current" accepts: on the loaded page, on a page shown in
place, on a shard's new content, and on a link whose `href` a reactive
attribute changed. The links SHALL be marked again, once per change, wherever
the address changes without a page navigation: after a navigation that swaps
nothing, a change of URL state alone by a link, a GET form or `ui.Go`, back or
forward between entries of the page on screen, and a field or `Set` that
writes a `Query` signal to the address (after its debounce, once per write). A
link that stops being current SHALL lose the mark the runtime set. A document
in which the runtime binds nothing SHALL get no mark. The links the page on
screen shows SHALL be those a fresh load of its address marks (the one
difference is the limit of "Which links are current"). One limit stands: the
application's own `history.pushState` and `replaceState` do not mark again; the
links are marked at the next navigation or shard render.

#### Scenario: Navigation bar after a navigation
- **WHEN** the page `/about` has links to `/` and `/about` and a visitor navigates in place to `/`
- **THEN** on the new page the link to `/` carries `aria-current="page"` and the link to `/about` does not

#### Scenario: Shard content
- **WHEN** a shard rendered again holds a link to the page on screen
- **THEN** that link carries `aria-current="page"`

#### Scenario: Reactive href
- **WHEN** a reactive `href` of a link the runtime marked changes to another page
- **THEN** the link no longer carries `aria-current`

#### Scenario: A change of URL state alone
- **WHEN** the page `/a` declares the URL state `page` (an int, 1 at first) and holds links to `/a?page=1`, `/a?page=2` and `/a`, and a visitor follows the link to `/a?page=2`, then the link to `/a?page=1`, under the History driver and under the Navigation API driver
- **THEN** the links to `/a?page=1` and `/a` are marked at first; after the first click the links to `/a?page=2` and `/a` are marked and the one to `/a?page=1` is not; after the second, the first and the third again (`browser/test/current.query.test.mjs`: `history: a change of URL state alone marks the links for the new address`, `api: a change of URL state alone marks the links for the new address`)

#### Scenario: Marking again by call
- **WHEN** `markLinks` runs for a document whose address changed to `/items?page=3`, holding links to `/items?page=1` to `/items?page=5`
- **THEN** only the link to `/items?page=3` is marked (`browser/test/current.query.test.mjs`: `markLinks marks the links for the address on screen`)

#### Scenario: Back and forward within the page
- **WHEN** the page `/a` declares the URL state `page` (an int, 1 at first) and holds links `p1` to `/a?page=1` and `p2` to `/a?page=2`, a visitor follows `p2`, goes back, then forward, under the History driver and under the Navigation API driver
- **THEN** after back the address is `/a` and only `p1` is marked; after forward the address is `/a?page=2` and only `p2` is marked (`browser/test/current.query.test.mjs`: `history: back and forward over two URL states mark the links for each`, and `api: ...`)

#### Scenario: The marks against a fresh load
- **WHEN** a visitor arrives by clicks at `/filter` (`tag` read where the browser follows it) and follows its filter links, goes back and forward, and at `/list`, `/wizard` and `/mixed` (keys read in statements) follows the pager, the steps and the choices, goes back and forward, in both navigation modes
- **THEN** after each step the links marked current, those of the navigation bar and of the page region, are those of a fresh load of the address, in a tab of its own browser context (`browser/e2e/freshload` `TestFreshLoad`: steps `filter sweet`, `filter salty`, `back`, `forward`, `filter all` of `filter`, and the steps of `list`, `wizard` and `mixed` that are not skipped for the one known difference)

#### Scenario: A field's write
- **WHEN** a field sets the `page` signal to 2 on `/a`
- **THEN** before its debounce ends the address is unchanged and the link to `/a?page=1` is marked; when it ends the address is `/a?page=2`, the link to `/a?page=2` is marked and the one to `/a?page=1` is not (`browser/test/current.query.test.mjs`: `history: a field's write of URL state marks the links for the address it wrote`, and `api: ...`)

#### Scenario: One pass per change
- **WHEN** a visitor follows a link that changes URL state alone
- **THEN** the body's links were queried once (`browser/test/current.query.test.mjs`: `history: a change of URL state by a link marks the links in one pass`, and `api: ...`)

### Requirement: Which links are current
A link SHALL be current when it is an `a` or `area` with `href`, of the
page's origin and of scheme `http` or `https`, with no `#` in its URL, and
its path, compared segment by segment with each segment percent-decoded and
one trailing empty segment dropped, is the path on screen (exact) or a
prefix of it (prefix), and its query agrees. A link without a query SHALL be
current by its path, whatever the query of the address. A link with a query
SHALL be current only when the address holds every pair of it, compared
decoded (`a+b` is `a%20b`), in any order, among other pairs, each value of a
repeated key included; prefix mode SHALL make the same check. A pair of a
URL-state key (`Query`) the page declares SHALL also be held where the page
reads the same value from the address as from the link, a value it reads as
its default being the default (the key absent, which is where the runtime
leaves a key at its default, or `?page=01`, `?page=` and `?page=abc` for an
int `page` of 1 at first, which the page reads as 1); a presence flag
(`QueryFlag`) is compared as written, and a declared key SHALL count only for
the links after the first element that reads the key. The table `browser/testdata/current.json` SHALL pin the
rule. One limit stands, which a later change lifts: a key the page reads only
in `{{ }}` statements (a render key, capability `url-state`) is not known to
the marking of a page the server rendered, so on the bare address after a
load the link with the key's default value (`?page=1`, `?step=1`) is not
current, while the page a view rendered for a navigation marks it.

#### Scenario: Exact
- **WHEN** the page on screen is `/posts?page=2` and a link points to `/posts`
- **THEN** the link is current

#### Scenario: Fragment
- **WHEN** the page on screen is `/about` and a link points to `/about#team`
- **THEN** the link is not current

#### Scenario: Prefix by segments
- **WHEN** the page on screen is `/posts/7` and links to `/posts` and `/post` ask for prefix matching
- **THEN** the link to `/posts` is current and the link to `/post` is not

#### Scenario: Encoded path
- **WHEN** the page on screen is `/caf%C3%A9` and a link points to `/café`
- **THEN** the link is current

#### Scenario: Trailing slash
- **WHEN** the page on screen is `/posts/` and a link points to `/posts`, or the page is `/posts` and the link `/posts/`
- **THEN** the link is current

#### Scenario: Prefix in a slash tree
- **WHEN** the page on screen is `/posts/1/` and a link to `/posts/` asks for prefix matching
- **THEN** the link is current

#### Scenario: A link without a query
- **WHEN** the page on screen is `/items?page=2&sort=new` and links point to `/items`, `/items/` and `/other`
- **THEN** the first two are current and the third is not (`browser/test/current.query.test.mjs`: `a link without a query is current by its path, whatever the address's query`)

#### Scenario: A pair the address lacks
- **WHEN** a link points to `/posts?page=3` and the page on screen is `/posts`, or `/posts?page=2`; or the page is `/posts?page=3`
- **THEN** the link is not current on the first two and current on the third (`browser/test/current.test.mjs`: `links are current as the shared table says`, from `browser/testdata/current.json`)

#### Scenario: Every pair, any order, each value
- **WHEN** links point to `/list?tag=go&sort=new`, `/list?tag=a&tag=b` and `/list?q=a+b`, and the page on screen is `/list?tag=go`, `/list?sort=new&page=2&tag=go`, `/list?tag=b&x=1&tag=a`, `/list?tag=a` or `/list?q=a%20b`
- **THEN** on the five addresses, in that order, the links current are none, the first, the second, none and the third (`browser/test/current.query.test.mjs`: `every pair of the link is on the address, in any order, each value of a repeated key`; the table `current.json` has the same cases)

#### Scenario: Wizard steps
- **WHEN** links point to `/signup?step=1`, `/signup?step=2` and `/signup?step=3`, and the page on screen is `/signup?step=2`, or `/signup`
- **THEN** only the link to step 2 is current on the first address and none on the second (`browser/test/current.query.test.mjs`: `wizard steps: only the step on the address`)

#### Scenario: A pager and a declared default
- **WHEN** a page declares the URL state `page` (an int, 1 at first) and holds a link to `/items` and the pager `/items?page=1` to `/items?page=5`, and the page on screen is `/items`, `/items?page=2` or `/items?page=3`
- **THEN** the link to `/items` and the pager's link for the page on screen are current at each address, the first page's link on the bare address (`browser/test/current.query.test.mjs`: `a pager marks one link on every page, the first page's on the bare address`)

#### Scenario: A value the page reads as its default
- **WHEN** a page declares `page` (an int, 1 at first), holds the pager `/items?page=1` and `/items?page=2`, and the page on screen is `/items?page=01`, `/items?page=` or `/items?page=abc`
- **THEN** on each address the link to `/items?page=1` is current and the one to `/items?page=2` is not (`browser/test/current.query.test.mjs`: `a pager marks one link on every page, the first page's on the bare address`)

#### Scenario: A pager with a search term
- **WHEN** a page declares `page` (an int, 1 at first) and `q` (a string, empty at first), the pager's links are `/items?q=TERM&page=N` for N from 1 to 5, and the page on screen is `/items` and `/items?page=4` (TERM empty), `/items?page=2&q=go+fast` (TERM `go%20fast`) or `/items?q=go` (TERM `go`)
- **THEN** one pager link is current at each address: page 1's, page 4's, page 2's and page 1's, in that order (`browser/test/current.query.test.mjs`: `a pager marks one link on every page, the first page's on the bare address`)

#### Scenario: No declared key, no default
- **WHEN** the page declares no URL state, holds the pager `/items?page=1` to `/items?page=5` and the page on screen is `/items`
- **THEN** no pager link is current (`browser/test/current.query.test.mjs`: `a pager marks one link on every page, the first page's on the bare address`)

#### Scenario: A declared key at another value
- **WHEN** the page declares `page` (an int, 1 at first), holds a link to `/list?page=1` and the page on screen is `/list?page=2`
- **THEN** the link is not current: the key is there, and its value is not the link's (`browser/test/current.query.test.mjs`: `every pair of the link is on the address, in any order, each value of a repeated key`)

#### Scenario: Prefix mode with a query
- **WHEN** `<nav data-templstack-current="prefix">` holds links to `/items` and `/items?page=2`, a link `/items/7?page=2` stands inside `<footer data-templstack-current="off">`, and two exact links point to `/items/7?page=2` and `/items/7`, and the page on screen is `/items/7?page=2`, then `/items/7`
- **THEN** on the first address the two section links, the two exact links are current and the footer's is not; on the second the link to `/items` and the one to `/items/7` are current and the ones with the query are not (`browser/test/current.query.test.mjs`: `off, the modes and a link with a query in prefix mode`; the table `current.json` has the section cases)

#### Scenario: The default-value link of a key read in statements (limit)
- **WHEN** `/list` reads `page` and `q`, and `/wizard` reads `step`, only in statements and hold the links `?page=1` and `?step=1`, and the page of a view's render is shown at the bare address by a navigation in place (arriving again from `/`, a search, back to the search), and the address is then loaded fresh in another tab
- **THEN** the page the view rendered marks the default-value link and the fresh load does not; `TestFreshLoad` reports the difference and skips these steps (`browser/e2e/freshload` `TestFreshLoad`: `arrive again` of `list` and `wizard`, `search e` and `back to the search` of `list`, run with `defectDefaultMark`)

### Requirement: A mutation's redirect always fetches its destination
A redirect that answers a mutation (a form's submission, a procedure's or a
shard's call, a refused request) SHALL never be a change of URL state alone:
the runtime SHALL fetch its destination and show it, also when the destination
differs from the address on screen only in URL state, which a link would set
without a fetch, under both drivers. The destination SHALL be fetched once,
the flash set in the redirect answer being read by that render, and a redirect
to exactly the address on screen SHALL read that page again. The redirect SHALL
be asked no leave guard, as for any redirect, and the History driver SHALL
navigate to it without the check of "a change of URL state alone", the
Navigation API driver marking its navigation as a redirect, which the check
skips. The page shown SHALL be what a fresh load of the destination shows in its
region text, title, current-link marks and field values, in both navigation
modes, with the flash set in the answer shown once.

#### Scenario: A redirect that differs in URL state only
- **WHEN** a form's submission, and a procedure's call, on `/a?redirect=%2F`, whose `redirect` key is URL state the page follows, are answered with a redirect to `/a`, under the History driver and under the Navigation API driver
- **THEN** the destination `/a` is requested once and shown, and the address is `/a` (`browser/test/navigate.redirectState.test.mjs`: `history, form: a redirect that changes only URL state fetches the destination once and shows it`, and `history, procedure`, `api, form`, `api, procedure`)

#### Scenario: A redirect to the address on screen
- **WHEN** the same form and procedure are answered with a redirect to `/a?redirect=%2F`
- **THEN** that address is requested once and its page shown (`browser/test/navigate.redirectState.test.mjs`: `history, form: a redirect to the address on screen reads the page again`, and `history, procedure`, `api, form`, `api, procedure`)

#### Scenario: A form's redirect against a fresh load
- **WHEN** a visitor on `/edit` submits the form `save`, answered with a redirect to `/edit?saved=1` (a destination that differs from the address on screen in URL state alone), then submits `touch` there, answered with a redirect to that same address, in both navigation modes
- **THEN** after each the destination was fetched and shown, with the flash set once, and the region text, title, current-link marks and field values equal those of a fresh load of the address (`browser/e2e/freshload` `TestFreshLoad`: `server/edit` and `views/edit`, steps `save` and `touch, redirected to the same address`, and the page's `check`)
