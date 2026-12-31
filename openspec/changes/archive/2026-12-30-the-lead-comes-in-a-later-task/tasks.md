# Tasks

- [x] 1.1 Without a lock the lead is told once, in a later task (`browser/test/tabLock.test.mjs`: `locks absent: the lead is told once, in a later task`, and `refused`)
- [x] 1.2 A tab that gave the lead up, or its wait, is not told; one shown again is told once (`tabLock.test.mjs`: `locks absent: a tab released or hidden before it is told never leads`, `locks absent: a tab cached and shown again before it is told is told once`, and `refused`; with locks `a tab released as its lock is granted never leads and holds nothing`)
- [x] 2.1 An `Effect` runs once when the lead comes (`browser/test/tabState.leader.test.mjs`: `locks works: the page binds with false, and an Effect runs once when the lead comes`, and `absent`, `refused`)
- [x] 2.2 A page in place starts from the lead the tab has (`tabState.leader.test.mjs`: `locks works: an Effect of the next page in place starts from the lead the tab has, and does not run for it`, and `absent`, `refused`)
- [x] 2.3 A view renders and binds with false (`browser/test/tabState.view.test.mjs`: `locks works: a view renders and binds with false, and shows the lead after`, and `absent`)
