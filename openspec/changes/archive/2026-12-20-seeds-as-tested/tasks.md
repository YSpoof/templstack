# Tasks

- [x] 1 A key whose name is not a constant is no seed (the generator refuses it); a `State` another `State`'s seed reads starts again (`internal/templgen` `TestStateSeedRules`: `base`, `peekOfState`, `getOfState`, `mixed`)
- [x] 2 Seed rules 1 to 6: a direct read, a package-level function, a `Derived`, two keys, what is unknown, constants (`internal/templgen` `TestStateSeedRules`: rows `1` to `6`); a seed through a package-level function with constant other arguments, and a key given as a parameter, are no longer untested
- [x] 3 The children's render is wrapped in a template that jumps and after a `return`, not without an exit (`internal/templgen` `TestStateAfterReturn`: `Repeated`, `Cut`, `Whole`); the children of `keepRepeat` are unknown on each pass (`internal/coherence/pages` `TestKeepServerEntries`)
