## MODIFIED Requirements

### Requirement: One tab leads for a name
In the browser a `Leader` signal SHALL be `true` while its tab holds the lock
`templstack:lead.NAME` of the origin (`browser-tabs`), so in at most one tab of
the origin for each name, and `false` before the grant. It SHALL be `false`
while the page that first declares the name in a window is bound, and SHALL
turn `true` only in a later task, so that an `Effect` on it runs when the lead
comes. A page shown in place while the tab already leads SHALL start from
`true`, without a run of its Effects for it. When the leading tab
closes, the tab that has waited longest SHALL lead. A tab SHALL hold the lock,
or its place in the queue, while the layout or the page region on screen
declares the name, and a window SHALL make one request per name for all
declarations. When a navigation in place leaves none, the tab SHALL release the
lock, or give its place up, in a microtask after the swap's task, and the signal
of the page left SHALL read `false`; two pages that both declare the name SHALL
keep the lead without a gap, and a return SHALL ask again at the back of the
queue. A shard's declaration counts for its whole page, also after new content
of the shard drops it. The runtime SHALL NOT take a lock from a tab that holds
it. A tab whose lock another script steals SHALL turn `false` and ask again,
behind the tabs that wait. Whether a tab is visible SHALL NOT matter: a hidden
tab may lead.

#### Scenario: One after another
- **WHEN** three tabs declare one name, and the first closes, then the second is cached and shown again, then the third closes
- **THEN** one is `true` at a time, in the order they asked, the second asking again behind the third (`browser/test/tabState.leader.test.mjs`: `one of three tabs leads; the next one after it closes, or is cached`)

#### Scenario: Navigation in place to a page with the name
- **WHEN** the leading tab declares the names `poll` and `mail` and navigates in place to a page that declares `poll`
- **THEN** the page shows `true` at the bind and after it, the other tab stays `false`, and the window holds the lock of `poll` alone (`browser/test/tabState.leader.test.mjs`: `the declarations of a name in a window share one request, across a navigation in place too`)

#### Scenario: Navigation in place to a page without the name
- **WHEN** the leading tab shows a page without the name, is cached and restored, and later declares it again
- **THEN** the other tab leads, the signal left reads `false`, the restore asks for nothing, and the return waits behind until the other closes (`tabState.leader.test.mjs`: `a page without the name gives the lead up: another tab takes over, and the return waits behind it`)

#### Scenario: A waiting tab leaves the page
- **WHEN** the second of three tabs shows a page without the name and the first closes
- **THEN** the third leads (`tabState.leader.test.mjs`: `a tab that leaves the page while it waits gives its place up`)

#### Scenario: A layout and its pages
- **WHEN** a layout declares `app`, its page `poll` and `app`, and the browser swaps the page region for one without them and back
- **THEN** the lead of `app` stays, that of `poll` goes to the other tab, and the page shown again waits for `poll` (`browser/test/tabState.region.test.mjs`: `the layout's lead stays, the page's goes with the page and is asked for again on the return`)

#### Scenario: In a browser
- **WHEN** Chrome tabs of one page are opened, the leading one is closed, then the next leader goes to the back-forward cache and comes back
- **THEN** exactly one leads at each step, and the restored tab waits (`examples/stored` `TestLeaderInTheBrowser`, built with `e2e`)

#### Scenario: An Effect runs when the lead comes
- **WHEN** a page declares a leader signal and an `Effect` on it, with `navigator.locks`, without it, or where it refuses
- **THEN** the page is bound with `false` and the `Effect`'s function has not run, then the signal turns `true` and the function runs once, with `true` (`browser/test/tabState.leader.test.mjs`: `locks works: the page binds with false, and an Effect runs once when the lead comes`, and the same for `absent` and `refused`)

#### Scenario: The next page in place
- **WHEN** the leading tab navigates in place to a page with the name and an `Effect` on it, and is then cached and restored
- **THEN** the page starts from `true` and the `Effect`'s function does not run, then runs when the lead is had again (`tabState.leader.test.mjs`: `locks works: an Effect of the next page in place starts from the lead the tab has, and does not run for it`, and the same for `absent` and `refused`)

#### Scenario: A view
- **WHEN** the browser renders a view that declares a leader signal, with or without `navigator.locks`
- **THEN** it renders and binds `false`, and shows the lead after (`browser/test/tabState.view.test.mjs`: `locks works: a view renders and binds with false, and shows the lead after`, and the same for `absent`)

### Requirement: A leader without Web Locks
Where the browser has no lock manager, as on plain HTTP outside localhost, or
refuses a lock, every tab SHALL lead, turning `true` in a later task as with a
granted lock ("One tab leads for a name"), and development mode SHALL say so
once per tab with the cause.

#### Scenario: No locks
- **WHEN** `navigator.locks` is absent or a request is refused, with three tabs
- **THEN** all three are `true` and each reports once in development (`browser/test/tabState.leader.test.mjs`: `without locks every tab leads, said once per tab in development`; in Chrome with `navigator.locks` removed, `examples/stored` `TestLeaderWithoutLocks`)
