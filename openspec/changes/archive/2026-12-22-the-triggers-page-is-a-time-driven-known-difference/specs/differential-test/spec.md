## MODIFIED Requirements

### Requirement: The known differences
The test SHALL hold a list of pages that differ today, by `TREE PATTERN`, each
with its reading of the cause (`known.go`). An entry SHALL give `why` and excuse
what it names and nothing else: either `reads`, what changes from one render to the
next for the entry's reason (the time, the count of renders, the count used as a
key), each a pattern replaced in the regions' markup before the two runs are
compared again and which must then be equal, or `render`, that the browser run was
rendered by the server, which excuses no markup. A page of the list SHALL pass
while it differs in what its entry reads alone, and the difference SHALL be
logged with its reason; a page of the list that is equal SHALL fail the test, with
`is equal now: remove its entry`, unless its entry is time-driven (below); a page of the list that differs in anything else
(a difference beside what the entry reads, a render the entry does not excuse), or
whose run failed, SHALL fail with the difference. An entry MAY say its difference
is driven by time (`sometimes`: a clock, a ticker, the second a render falls
in), so that how long each run took decides it and the two runs may coincide:
a page of such an entry that is equal SHALL pass, the report SHALL list its row
as `equal (time-driven known entry)` and keep the entry's reason, and the test
SHALL log that the page was equal in this run; a page of it that differs SHALL
be excused by what the entry reads and fail beyond it as for any entry. An
entry without `sometimes` is strict, for its difference is by design, the same
in every run, and its equal page fails. `streams /{$}`, `runtime_events /{$}`,
`shard_options /{$}` and `triggers /{$}` SHALL be time-driven, and no other entry. A page that differs and is not on
the list SHALL fail with the difference, the requests of both runs and the errors
each reported. The list SHALL hold pages whose output changes from one render to
the next, which two runs cannot make equal: `streams /{$}` (the time of its
render), `refs /{$}` (a count of renders its loader shard writes, which the browser
run's development check raises by one), `runtime_events /{$}`, `keep /{$}` and
`shard_options /{$}` (an island that counts its server renders: the browser-rendered
navigation loads the island with one more request, by design; `shard_options` also
has a time-driven island), `live_layout /plain` and `live_layout /plain/more` (the
layout's frame digest changes with every render, so the server answers the view
navigation with the full page, and only the render is excused), `triggers /{$}` (the seconds its interval
trigger counts: the entry reads the count in its `ticks` span and nothing else,
so one run that settles after the first second and one before it are equal).
All eight pages SHALL be equal beyond their entries.

#### Scenario: A listed page that differs
- **WHEN** `streams /{$}` is navigated in both runs and the regions differ in the time
- **THEN** the test passes and logs the difference with its reason

#### Scenario: A difference only in the count
- **WHEN** the runs of a page whose entry reads `Rendered N times.` differ in the count alone, then in the count and in another text, then with the browser run failed, then with the browser run rendered by the server
- **THEN** the first is equal as the entry reads it, the second fails with a `markup: ` difference, the third with `browser run failed`, and the fourth with `render: ` (`internal/differ` `TestKnownExcusesOnlyWhatItReads`)

#### Scenario: An entry of the render
- **WHEN** the entry says only that the server answers the full page, and the runs are rendered by the server and differ in the markup
- **THEN** the render is excused and the markup is not (`internal/differ` `TestKnownExcusesOnlyWhatItReads`)

#### Scenario: A time-driven entry
- **WHEN** a page whose entry is marked `sometimes` is equal, differs in what the entry reads, and differs beyond it; and a page of a strict entry is equal; and the report rows of an equal time-driven entry and of an equal strict entry are written
- **THEN** the first two pass, the third fails with `differs beyond its entry "tree /b" of knownDifferences (a cause)`, the strict one fails with `remove its entry "tree /b" from knownDifferences`, and the rows end in `equal (time-driven known entry)` and `EQUAL: remove its known entry` (`internal/differ` `TestDifferTimeDrivenEntry`)

#### Scenario: Which entries are time-driven
- **WHEN** the entries of the list are read
- **THEN** exactly `streams /{$}`, `runtime_events /{$}`, `shard_options /{$}` and `triggers /{$}` are marked `sometimes` (`internal/differ` `TestKnownTimeDrivenEntries`)

#### Scenario: The triggers entry reads the seconds alone
- **WHEN** two runs of `triggers /{$}` differ in the count of its `ticks` span alone, of one digit and of two, and then in that count and in the count of its `seen` span
- **THEN** the first two are equal as the entry reads them and the third fails with a `markup: ` difference (`internal/differ` `TestKnownTriggersReadsTheTicks`)

#### Scenario: Every entry is narrow
- **WHEN** the entries of the list are read
- **THEN** each gives `why`, and either what it reads or `render`, not both and not neither (`internal/differ` `TestKnownEntriesAreNarrow`)
