# Tasks

- [x] 1.1 Past the guards each helper (resource, by name, call, form, shard, page data, page, navigation) reaches the function's own check: another viewer 404, the owner 200, the stand-in counts as the chain that ran (`ui/uitest` `TestPastGuards`)
- [x] 1.2 The origin check runs before the stand-in, which never runs for a refused request (`ui/uitest` `TestPastGuardsKeepsTheOriginCheck`)
- [x] 1.3 The copy leaves the original, `With` and `From` of the original unaffected; `With` and `From` of the copy stay past the guards; a nil stand-in fails the test (`ui/uitest` `TestPastGuardsIsACopy`)
- [x] 1.4 No header, cookie or query of a request turns the stand-in on (`ui/uitest` `TestPastGuardsNotFromTheNetwork`)
- [x] 2.1 `Resources()` and `ResourceByName` through a recovery middleware without a panic (`ui/uitest` `TestResourcesThroughRecovery`)
- [x] 3 `docs/testing.md`: testing the check inside the function
