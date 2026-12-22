## ADDED Requirements

### Requirement: A test caps the time limits of its pages
`uitest.CapTimeLimits(t, d)` SHALL make every page the process serves, for the
rest of the test, tell its runtime to wait at most `d` for the requests whose
lapse the page sees as a `timeout` ("A test's cap shortens the limit timers"
of `browser-runtime`), so that a test of a browser reaches one without waiting
for the default 30 seconds or a declared limit. `d` SHALL be taken in whole
milliseconds, rounded down, and SHALL be from 1 ms to 2^31-1 ms: any other
value SHALL fail the test (`t.Fatalf`, naming `uitest.CapTimeLimits` and the
range) and change nothing. A second call in the same test SHALL replace the
first. The cleanup of the test SHALL restore the cap the call found, so that a
call in a subtest ends with the parent's cap again and the parent's end with
none. The cap SHALL be one value of the process, and nothing outside the
process SHALL be able to set it. The cap is part of the script element
("The script element carries a test's time cap" of `page-rendering`), which
the head digest covers: a navigation in place from a page served under one cap
to a page served under another, or from a page served before the cap was set,
SHALL load the document, and one under a steady cap SHALL stay in place.

#### Scenario: The cap is announced for the length of the test
- **WHEN** a test calls `CapTimeLimits(t, 300*time.Millisecond)` and then `CapTimeLimits(t, 1500*time.Microsecond)` in one subtest, and gets a page after each
- **THEN** the page carries `data-templstack-timecap="300"` after the first call and `"1"` after the second (the last call wins, in whole milliseconds rounded down), and after the subtest ends the page is, but for its token, what it was before the first call (`ui/uitest` `TestCapTimeLimitsAnnouncesTheCapOnPages`)

#### Scenario: The range
- **WHEN** `CapTimeLimits` is called with 0, a negative duration, 999 µs and 2^31 ms plus 1 ms, and with 1 ms and 2^31-1 ms
- **THEN** each of the first four fails the test with a message naming `uitest.CapTimeLimits`, `1ms` and `2147483647ms`, the last two do not fail it, and a failed call turned no cap on (`ui/uitest` `TestCapTimeLimitsRange`)

#### Scenario: A subtest's call restores its parent's cap
- **WHEN** a test calls `CapTimeLimits(t, 300ms)`, its subtest calls `CapTimeLimits(t, time.Second)`, and a page is got inside the subtest, after it and after the test
- **THEN** the pages carry `1000`, `300` and no option, in that order (`ui/uitest` `TestCapTimeLimitsNested`)

#### Scenario: A navigation between pages under different caps loads the document
- **WHEN** a client gets `/signin` before any cap, sets a cap of 300 ms and gets `/signin` again, and then navigates in place to `/welcome` from the page got under the cap, from the page got before it, and, after a cap of one second, from the page got under 300 ms
- **THEN** the first navigation answers 200 and stays in place, the other two load the document (`ui/uitest` `TestCapTimeLimitsAndNavigationInPlace`)

### Requirement: A test lists the declared time limits
`uitest.DeclaredTimeLimits()` SHALL return every procedure, form, resource and
shard of the test binary declared with `ui.TimeLimit` as `{Kind, Name, Limit}`,
`Kind` being `procedure`, `form`, `resource` or `shard`, sorted by kind and
then by name. `Limit` SHALL be `ui.NoLimit` for `ui.TimeLimit(ui.NoLimit)` and
else the declared limit in whole milliseconds, as it travels to the browser. A
declaration without `ui.TimeLimit`, which waits the browser's default, SHALL
not be listed, nor a stream, which takes no limit. The list SHALL hold the
declarations of the whole test binary, the package's own and its
dependencies'.

#### Scenario: Every kind, with and without a limit
- **WHEN** a procedure, a form, a resource and a shard are each declared with a limit, with `ui.NoLimit` and without one, one limit being `2*time.Minute+1500*time.Microsecond`
- **THEN** the list holds, for the names of the test, the form, procedure, resource and shard with their limits in that order, each pair of kind and name sorted, the `ui.NoLimit` ones as `ui.NoLimit`, the shard of `2*time.Minute+1500*time.Microsecond` as 2 minutes and 1 ms, and none of the declarations without a limit (`ui/uitest` `TestDeclaredTimeLimits`)

#### Scenario: The whole list is sorted
- **WHEN** the list is read in a binary that declares more than the test's own
- **THEN** it is sorted by kind, then by name (`ui/uitest` `TestDeclaredTimeLimitsAreSorted`)

### Requirement: A program caps the time limits of its pages
`uitest.CapTimeLimitsForProcess(d)` SHALL set the cap of
`uitest.CapTimeLimits` without a test, for the life of the process: for a
program built for a check of a browser, behind a build tag of its own, that
serves the application to a browser driven from outside. `d` SHALL be taken as
`CapTimeLimits` takes it, and 0 SHALL lift the cap; any other value SHALL
panic, naming the function and the range, and change nothing. A call of one of
the two functions SHALL be the only way a cap is set.

#### Scenario: A program sets and lifts the cap
- **WHEN** `CapTimeLimitsForProcess` is called with 250 ms, then with -1 ms, 1 µs and a millisecond above 2^31-1 ms, then with 0
- **THEN** a page carries `data-templstack-timecap="250"` after the first call and after each refused one, which panics, and after 0 the page is byte for byte what it was before (`ui/uitest` `TestCapTimeLimitsForProcess`; the name is in `TestExportedNames`)
