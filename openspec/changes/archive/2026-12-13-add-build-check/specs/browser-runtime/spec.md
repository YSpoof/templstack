## ADDED Requirements

### Requirement: Runtime requests carry the page's build
Every request the runtime makes with `X-Templstack-Request: 1` SHALL carry
`X-Templstack-Page` with the build the page announces on its script element;
a page that announces none SHALL send none. Other requests SHALL NOT get it.

#### Scenario: Procedure call
- **WHEN** a page of build `b1` calls a procedure
- **THEN** the request carries `X-Templstack-Page: b1`

#### Scenario: Poll
- **WHEN** a polled shard of that page renders again through the fetch of loads
- **THEN** the request carries `X-Templstack-Page: b1` too

### Requirement: A stale page reloads once
When a runtime request is answered with status 412 and an `X-Templstack-Page`
other than the page's build, the runtime SHALL reload the document and leave
the request unsettled: the waiting handler SHALL NOT continue, `Failed()`
SHALL NOT change, `Pending()` SHALL stay true until the page goes.

#### Scenario: Deploy while the page is open
- **WHEN** the server was deployed as build `b2` and a handler of a `b1` page calls a procedure
- **THEN** the document reloads once and the code after the call does not run

#### Scenario: Requests answered together
- **WHEN** a call and a shard request of a `b1` page are both answered 412 with `b2`, and a third request is sent while the reload begins
- **THEN** the page reloads once and all three stay pending; if the visitor keeps the page, all three fail

### Requirement: No reload loop
When the tab reloaded twice for stale pages within the last 60 seconds,
whatever the builds, or when `sessionStorage` is unavailable, the runtime
SHALL NOT reload: it SHALL report once and let the request fail as a stale
page (`Failed()` reads `stale page`).

#### Scenario: Rolling deploy
- **WHEN** each reloaded page meets a server of the other build, by turns
- **THEN** the tab reloads twice, and the third stale answer fails the request

#### Scenario: Old page served again
- **WHEN** after that reload the page is again of build `b1` and its next call is answered 412 with `b2`
- **THEN** no reload happens, the console reports it, and the call fails: its `Failed()` reads `stale page`

### Requirement: The leave guard before a stale reload
The reload SHALL go through the navigation's document load, so a true leave
guard asks once and the browser does not ask again. When the visitor keeps
the page, the request SHALL fail, every later request of that page SHALL fail
without asking again, and `x.Failed()` SHALL read `stale page`.

#### Scenario: Unsaved draft
- **WHEN** a guard holds for an unsaved draft and a call of the stale page is answered 412 with another build
- **THEN** the guard's question is asked once; kept, the page stays, and the call's `Failed()` reads `stale page`
