# Tasks

- [x] 0 Measure: `/many` change kinds, cost per step, profile; gate passed
- [x] 1.1 Server anchors `RowsOpen`/`RowsClose` and `ts%r` among the marker kinds
- [x] 1.2 Generator: row lists marked with `b.list`/`b.row`/`b.rowEnd`/`b.listEnd`, anchors around the range statement
- [x] 1.3 Runtime: row-relative live lists, skeleton, rows bound under their own owners, first-run record
- [x] 1.4 Coherence cases for row lists
- [x] 2.1 Runtime: unchanged rows skipped, changed and added rows bound alone, fallbacks
- [x] 2.2 Node tests with counts at N = 10, 100, 1000
- [x] 3.1 `/many` cost test per kind before and after; docs/structure.md
- [x] 3.2 Chrome: each change kind leaves handlers acting on their own row
