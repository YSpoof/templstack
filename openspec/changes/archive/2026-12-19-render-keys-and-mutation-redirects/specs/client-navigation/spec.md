## MODIFIED Requirements

### Requirement: Back and forward fetch again
Going back or forward to an entry of another page SHALL fetch the page
again, so state in the page starts fresh. An entry of the page on screen
that differs only in the page's URL-state keys, none of them a render key
(capability `url-state`), SHALL NOT be fetched: its URL state is set from the
entry's URL. An entry that differs in a render key SHALL be fetched.

#### Scenario: State after back
- **WHEN** a visitor raises a counter, follows a link and goes back
- **THEN** the counter shows the value the server rendered

#### Scenario: Back within URL state
- **WHEN** a visitor on `/posts?page=2`, reached by a link from `/posts` that declares `page`, goes back
- **THEN** nothing is fetched and `page` is 1

#### Scenario: Back over a render key
- **WHEN** a visitor on `/a?page=2`, reached by a link from `/a`, where `page` is a render key, goes back
- **THEN** `/a` is fetched and shown (`browser/test/navigate.renderKeys.test.mjs`: `history: back over a render key change shows the earlier page again`, and `api: ...`)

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
rule.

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

### Requirement: The application's attributes are left alone
The runtime SHALL NOT set, change or remove `aria-current` or
`data-templstack-pending` on an element that carried the attribute before the
runtime set it, and SHALL remove only marks it set itself while they still
hold the value it wrote. An `aria-current` the template writes, of any value
(`false` too), SHALL be the application's on a page the server rendered and on
one the browser rendered, whenever a shard renders again on the server or a
block in the browser: the render's own attribute stays whatever the link
points at; a render that writes none gives the link back to the runtime, which
marks it when it is current and clears the application's old mark; and a mark
the runtime set SHALL NOT be taken for the application's. A reactive
`aria-current` binding SHALL make the attribute the application's from its
first run, also when it gives the value of the runtime's mark already on the
link, so a later marking pass, a change of URL state alone for one, never
clears it; once the binding drops the attribute the runtime's rule SHALL apply
to the link again at its next pass.

#### Scenario: Server-rendered aria-current
- **WHEN** the application renders `<a href="/" aria-current="step">` on `/`
- **THEN** the attribute stays `step`

#### Scenario: Application's pending attribute
- **WHEN** the application renders `data-templstack-pending` on a link and the visitor follows another link in place
- **THEN** the first link keeps its attribute after the navigation ends

#### Scenario: Value changed by the application
- **WHEN** the application sets `aria-current="false"` on a link the runtime marked, and the link stops being current
- **THEN** the attribute stays `false`

#### Scenario: A shard renders the link again
- **WHEN** a shard on the page `/a` renders one link, in turn, as: to `/a` with `aria-current="false"`; to `/a` with none; to `/a` with `false`; to `/a` with none; to `/b` with `page`; to `/b` with none; to `/a` with none; to `/b` with none
- **THEN** after each render the attribute is, in turn: `false`, `page`, `false`, `page`, `page`, none, `page`, none (`browser/test/current.test.mjs`: `the author's aria-current wins across a shard's renders on the server`)

#### Scenario: A block renders the link again in the browser
- **WHEN** a block rendered by the browser on the page `/a` writes the same eight links, with the same `aria-current` or none
- **THEN** after each render the attribute is the same eight values (`browser/test/current.test.mjs`: `the author's aria-current wins across a block's renders in the browser`)

#### Scenario: A bound aria-current across changes of URL state
- **WHEN** the page `/a` declares `page` (an int, 1 at first) and holds a link to `/a?page=1` with an `aria-current` binding, which drops the attribute at first, and the binding then gives `page` while the visitor follows the link to `/a?page=2`, `false` while the visitor follows the link to `/a?page=1`, drops the attribute while the visitor follows `/a?page=2`, and keeps it dropped while the visitor follows `/a?page=1`, under the History driver and under the Navigation API driver
- **THEN** the attribute on that link is, after the five steps (the page as loaded, then the four links), `page` (the runtime's mark, the binding dropping it), `page` (the binding's, though the link is not current), `false` (the binding's, the link current), none (dropped by the binding, the link not current) and `page` (the runtime's rule, the link current) (`browser/test/current.query.test.mjs`: `history: a bound aria-current stays the author's through changes of URL state`, `api: a bound aria-current stays the author's through changes of URL state`)

## ADDED Requirements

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
skips.

#### Scenario: A redirect that differs in URL state only
- **WHEN** a form's submission, and a procedure's call, on `/a?redirect=%2F`, whose `redirect` key is URL state the page follows, are answered with a redirect to `/a`, under the History driver and under the Navigation API driver
- **THEN** the destination `/a` is requested once and shown, and the address is `/a` (`browser/test/navigate.redirectState.test.mjs`: `history, form: a redirect that changes only URL state fetches the destination once and shows it`, and `history, procedure`, `api, form`, `api, procedure`)

#### Scenario: A redirect to the address on screen
- **WHEN** the same form and procedure are answered with a redirect to `/a?redirect=%2F`
- **THEN** that address is requested once and its page shown (`browser/test/navigate.redirectState.test.mjs`: `history, form: a redirect to the address on screen reads the page again`, and `history, procedure`, `api, form`, `api, procedure`)
