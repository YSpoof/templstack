## 1. A radio group a signal writes, in a block that renders again

Cases are named `binding-place-flow` in `browser/e2e`
`TestBoundRadiosOfABlockShowTheSignalInTheBrowser`, with the places `row`,
`each`, `alone`, `around` and `loop`.

- [x] 1.1 The signal moves off the pick as the group's text changes (cases `oneWay-*-changed`, `twoWay-*-changed`)
- [x] 1.2 The group's rows are kept (cases `oneWay-*-kept`, `twoWay-*-kept`, `oneWay-alone-changed`, `twoWay-alone-changed`)
- [x] 1.3 The rows change after the signal did (cases `oneWay-*-later`, `twoWay-*-later`; Node `oneWay, in a row`, `oneWay, outside the rows`, `twoWay, in a row`, `twoWay, outside the rows`)
- [x] 1.4 The data shows the pick, then another answer (cases `oneWay-*-landed`, `oneWay-*-data`)
- [x] 1.5 One radio button of the group bound (cases `partly-*-landed`)
- [x] 1.6 No signal writes the group (cases `-*-unbound`; Node `unbound, in a row`, `unbound, outside the rows`)
- [x] 1.7 The bound rows cases that held before still do: `browser/e2e` `TestLiveStateOfABlocksRowsInTheBrowser` (cases `rowBound`, `rowBoundUntouched`)

- [x] 1.8 The signal ends with no radio button checked (cases `oneWay-*-cleared`, `twoWay-*-cleared`)
- [x] 1.9 A loop that is no list of rows (cases `oneWay-loop-*`, `twoWay-loop-*`)
- [x] 1.10 A loop whose expression reads no state keeps the pick (case `-loop-unbound`)

## 2. Docs

- [x] 2.1 `docs/shardstate.md`: no test, read against the code
