# Tasks

- [x] 1.1 A block that calls a component of another package rendering the state it is given names its scopes: the second sibling keeps its state (`browser` `blockRender.frames.test.mjs`; `internal/coherence/blocks` steps SiblingFrames, SiblingWrapped, SiblingParts)
- [x] 1.2 Rows without a key keep the state they are given by index; a row that declares state without a key still stops (`internal/templgen` `TestRowStateByIndex`)
- [x] 2.1 A method component's password inputs are registered (`internal/templgen/pagetest` `TestMethodPasswordsRegistered`)
- [x] 2.2 Password inputs are registered by the input type itself: a function's local type of the same name is not marked (`ui` `TestRegisteredPasswordsLocalType`)
- [x] 2.3 A registration once `ui.Assets` ran panics (`ui` `TestRegisterPasswordsAfterStart`)
- [x] 2.4 A password input shown as text is emptied after a 422 in place or a stay that keeps the values (`browser` `form.field.test.mjs`: `a password input shown as text is emptied after …`)
- [x] 3.1 Every failure of a view navigation's reads is told once, also one the fallback render does not repeat (`ui` `TestViewNavigationTellsEveryHeldFailure`, `TestViewNavigationTellsAsTheGETDoes`)
- [x] 4.1 A guarded package's markup reaches no public view or block through a wrapper of an unguarded package (`internal/templgen` `TestForeignWrapGuarded`)
- [x] 4.2 The generator reads only regular files it walks or names (`internal/templgen` `TestNamedPipesNotRead`)
