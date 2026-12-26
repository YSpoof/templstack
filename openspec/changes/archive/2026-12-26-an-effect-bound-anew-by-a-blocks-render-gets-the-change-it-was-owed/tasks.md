## 1. An effect bound anew gets the change it was owed

Node cases of `browser/test/runtime.rowEffect.test.mjs`, each run for rows
"bound from the server's markup" and "bound from the block's render".

- [x] 1.1 A change of the row's data alone calls nothing and the row's `State` stays ("a change of the row's data alone calls nothing, and its State stays")
- [x] 1.2 A signal changed with the row's data calls the function once with the new row, and later changes go on as usual ("a signal the Effect reads, changed with the row's data, calls it once with the new row")
- [x] 1.3 A change the old row's value does not show reaches the new row ("a change the old row's value does not show reaches the new row")
- [x] 1.4 A change the new row's value does not show calls nothing ("a change that the new row's value does not show calls nothing")
- [x] 1.5 A function that changes its signal and its row is slowed ("an Effect that keeps changing its signal and its row is slowed")
- [x] 1.6 A signal changed alone calls each row's function once ("a signal the Effect reads, changed alone, calls it once")
- [x] 1.7 A row removed in the same update runs nothing, and nothing is owed to the row added back ("a row removed as the signal changes calls nothing and leaves nothing")
- [x] 1.8 A kept row runs once as another row changes ("a kept row's Effect runs once as another row changes")
- [x] 1.9 A state or derived state read through an object's `pending()`, changed with the row's data, calls once ("a state read through an object, changed with the row's data, calls it once with the new row", and the same for "a derived state")
- [x] 1.10 A value that stays nil calls nothing ("a value that stays nil calls nothing")
- [x] 1.11 A signal only peeked at calls nothing ("a signal only peeked at, changed with the row's data, calls nothing")
- [x] 1.12 The next call waits for the one under way, also across a binding for the row's data alone ("a row changed with its signal during an awaited call waits for that call", "a row changed before its signal during an awaited call waits for that call")
- [x] 1.13 Two effects of one row are told apart ("two Effects in a row are told apart")

## 2. Docs

- [x] 2.1 `docs/reactivity.md` ("Effects") and `docs/structure.md`: no test, read against the code
