# Tasks

- [x] 1.1 The check evaluates a derived value the first render does not show, so a resource only it reads is read on both sides, with no request (`browser` `blockPage.test.mjs`: `a read of a derived value the first render does not show is the view's`, fixture `viewDerived.mjs`)
- [x] 1.2 A read of a derived value that the server did not make is reported once, with no request (`browser` `blockPage.test.mjs`: `a read of a derived value the server did not make is reported`)
- [x] 1.3 The reads of an `Effect`'s value and a leave guard's condition are the view's (`browser` `blockPage.test.mjs`: `the reads of an Effect's value and a leave guard's condition are the view's`, fixture `viewDeferred.mjs`)
- [x] 1.4 A read of an `Effect`'s value that the server did not make is reported (`browser` `blockPage.test.mjs`: `a read of an Effect's value the server did not make is reported`)
- [x] 2.1 The generator lists the reads of a derived value at page level, in a component rendered at page level, over two resources, with an argument from state, shown or not; of an `Effect`'s value, with an argument from state; and of a guard's condition, and none of these pages stops or navigates through the server (`internal/templgen` `TestDerivedReadsListed`: `testdata/derivedreads/reads.js.golden`)
- [x] 2.2 `-explain=all` marks every page of the tree `SSR+CSR` (`cmd/templstack` `TestExplainAllDerivedReads`: `testdata/explainall_derived.golden`)
- [x] 3.1 A derived value only a closed block shows reads its resource from the table's results when the block opens on a first load (`internal/coherence/pages` `TestDerivedOpensOnFirstLoad`)
- [x] 3.2 The same after a navigation the browser renders (`internal/coherence/pages` `TestDerivedOpensOnNavigation`)
- [x] 3.3 The view of `/derivedhidden`, shown or hidden, and of `/effectsreads` writes the server's region with the same reads (`internal/coherence/pages` `TestPagesCoherence`: pages `/derivedhidden`, `/derivedhidden?shown=true`, `/effectsreads`)
