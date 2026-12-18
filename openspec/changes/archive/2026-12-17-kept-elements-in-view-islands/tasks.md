# Tasks

- [x] 1.1 A kept element in a `Component` island's first answer is the page left's node, with its value, its state and its scroll offsets (`browser/test/navigate.viewKeep.test.mjs`, "a kept element in a Component island's first answer is the page left's node, with its value, state and offsets")
- [x] 1.2 Of two `Component` islands, the one that loads later takes the kept element (`navigate.viewKeep.test.mjs`, "of two Component islands, the one that loads later takes the kept element")
- [x] 2.1 An island whose load fails releases what it held, and what no island took is dropped once every island settled (`navigate.viewKeep.test.mjs`, "an island whose load fails releases what it held")
- [x] 2.2 A later refresh is no navigation and takes nothing of the page left (`navigate.viewKeep.test.mjs`, "a later refresh is no navigation")
- [x] 3.1 `Defer` and `Lazy` islands hold nothing, and their answers' kept elements are the answers' own (`navigate.viewKeep.test.mjs`, "Defer and Lazy islands hold nothing")
