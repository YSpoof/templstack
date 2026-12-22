## ADDED Requirements

### Requirement: The script element carries a test's time cap
The script element of `ui.Scripts()` SHALL carry the attribute
`data-templstack-timecap="MS"`, MS the cap in whole milliseconds, only while
`uitest.CapTimeLimits` is on in the process, and SHALL carry none otherwise:
with the cap off every page SHALL be what it was without the feature. Every
page SHALL carry it that carries the runtime: an application's error page, and
a page rendered for a navigation in place, as well as a document. It is a
test's option and SHALL NOT be set from outside the process.

#### Scenario: An error page carries the option
- **WHEN** a test calls `CapTimeLimits(t, 2*time.Second)` and a client gets a page the application answers 404 with its own error page
- **THEN** the answer carries `data-templstack-timecap="2000"` on its script element, and after the test's cleanup the same request's answer carries none (`ui/uitest` `TestCapTimeLimitsOnAnErrorPage`)

#### Scenario: A navigation in place carries the option
- **WHEN** a test calls `CapTimeLimits(t, time.Second)` and a client navigates to `/`
- **THEN** the answer's body carries `data-templstack-timecap="1000"` (`ui/uitest` `TestCapTimeLimitsOnANavigation`)

#### Scenario: Without a cap the page has no option
- **WHEN** a client gets a page with no cap on, and again after a capped test's cleanup
- **THEN** neither page contains `data-templstack-timecap`, and the second is the first byte for byte but for its token (`ui/uitest` `TestCapTimeLimitsAnnouncesTheCapOnPages`)
