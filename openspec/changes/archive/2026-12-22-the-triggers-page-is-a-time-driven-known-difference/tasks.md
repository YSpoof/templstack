# Tasks

## 1. The triggers page in the list of known differences

- [x] 1.1 `triggers /{$}` is a time-driven entry beside `streams /{$}`, `runtime_events /{$}` and `shard_options /{$}`, and no other entry is (`internal/differ` `TestKnownTimeDrivenEntries`)
- [x] 1.2 The entry reads the count of the `ticks` span alone: runs that differ in it are equal, a difference in the `seen` span stays (`internal/differ` `TestKnownTriggersReadsTheTicks`)
- [x] 1.3 The row passes when the two runs are equal, as a time-driven entry's does (`examples/triggers` `TestDifferTriggers`, build tag `e2e`)
