## MODIFIED Requirements

### Requirement: Links to the page on screen
The runtime SHALL set `aria-current="page"` on every link of the page that the
rule "Which links are current" accepts: on the loaded page, on a page shown in
place, on a shard's new content, and on a link whose `href` a reactive
attribute changed. On a first load and on a body swap the walk SHALL hold its
marks back and mark every link of the document once at the end, in one pass,
once every key of the page is bound (the page's and the region's held render
keys, requirement "Render keys" of `url-state`), as a region swap and
`RefreshPage` mark them, the links inside a wholly kept element included on a
first load. The links SHALL be marked again, once per change, wherever
the address changes without a page navigation: after a navigation that swaps
nothing, a change of URL state alone by a link, a GET form or `ui.Go`, back or
forward between entries of the page on screen, and a field or `Set` that
writes a `Query` signal to the address (after its debounce, once per write). A
link that stops being current SHALL lose the mark the runtime set. A document
in which the runtime binds nothing SHALL get no mark. The links the page on
screen shows SHALL be those a fresh load of its address marks, the
default-value link of a key read only in statements included ("Which links are
current"). One limit stands: the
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
- **THEN** after each step the links marked current, those of the navigation bar and of the page region, are those of a fresh load of the address, in a tab of its own browser context (`browser/e2e/freshload` `TestFreshLoad`: steps `filter sweet`, `filter salty`, `back`, `forward`, `filter all` of `filter`, and every step of `list`, `wizard` and `mixed`, those that carried the default-value difference included)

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
(`QueryFlag`) is compared as written, and a declared key SHALL count for every link of the
document, a layout's header link before the page region included (the links are
marked once every key of the page is bound). The table `browser/testdata/current.json` SHALL pin the
rule. A key the page reads only in `{{ }}` statements (a render key,
capability `url-state`) SHALL be known to the marking of a page the server
rendered as to that of a page a view rendered: the server's signal table holds
it, so on the bare address after a fresh load the link with the key's default
value (`?page=1`, `?step=1`) is current, and the page on screen after a
navigation marks the same links as a fresh load of its address.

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

#### Scenario: The default-value link of a key read in statements
- **WHEN** a page the server rendered holds a render key `page` that no markup reads in its signal table, holds links to `/items?page=1` and `/items?page=2`, and is loaded at the bare `/items`
- **THEN** the link to `?page=1` is current (`browser/test/urlState.tableKeys.test.mjs`: `a render key only the signal table holds is bound before the walk: the default-value link is current on the bare address`)

#### Scenario: The default-value link of a key read in statements (limit)
- **WHEN** `/list` reads `page` and `q`, and `/wizard` reads `step`, only in statements and hold the links `?page=1` and `?step=1`, and the page is shown at the bare address by a navigation in place (arriving again from `/`, a search, back to the search), and the address is then loaded fresh in another tab
- **THEN** the same links are current in both, those of the navigation bar before the page region (`/list?page=1`, `/wizard?step=1`) included: after each step the marks equal those of a fresh load, none of the 113 steps skipped (`browser/e2e/freshload` `TestFreshLoad`: `arrive again` of `list` and `wizard`, `search e` and `back to the search` of `list`, with the layout's links `toListFirst` and `toWizardFirst`)

#### Scenario: A header link before the region
- **WHEN** a layout's header link and a link in the page region point to `/a?page=1`, the page region's key `page` (default 1) is a render key the signal table carries (no marker reads it, or a marker of the region reads it), and `/a` is loaded fresh, or shown by a body swap from `/c`, a region swap from `/b`, or a refresh in place
- **THEN** both links are marked current in each case (`browser/test/navigate.regionKeyMark.test.mjs`: `a render key no marker reads: a fresh load of /a marks the header's and the region's /a?page=1`, `a key a marker of the region reads: ...`, and `a render key no marker reads: a swap (body) from /c to /a marks them as a fresh load`, `... a swap (page) from /b to /a ...`, `... a refresh in place of /a marks them as a fresh load`, and the same three of `a key a marker of the region reads`)
