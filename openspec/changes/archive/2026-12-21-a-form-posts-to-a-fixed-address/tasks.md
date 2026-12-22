# Tasks

## 1. The option and its checks

- [x] 1.1 Every refusal of `ui.Action` panics at `ui.NewForm`, naming the form, and a canonical path is accepted beside `Sensitive` and `TimeLimit` (`ui` `TestActionRefused`)
- [x] 1.2 `ui.Action` given twice panics (`ui` `TestActionRefused`)

## 2. What the form writes

- [x] 2.1 The action is the same on a page, a not-found path, a shard rendered again, outside HTTP and for an instance, and the marker ends with the action (`rx/ref` `TestFormRefFixedAction`)
- [x] 2.2 The not-found page writes the form with its action (`ui` `TestActionOnTheNotFoundPage`)
- [x] 2.3 The browser's render writes the server's bytes whatever the address (`browser/test/formRender.test.mjs`: `a fixed action is written whatever the address`; `ui` `TestFormRenderTable` with `browser/testdata/formrender.json`)
- [x] 2.4 The server's `FixedFormAction` and the browser's `fixedAction` agree on the shared table (`internal/render` `TestFormActionTable`; `browser/test/formAction.test.mjs`: `a fixed action is the server's for each fixed case of formaction.json`)
- [x] 2.5 `uitest` posts where the browser does (`ui` `TestActionFormTarget`)

## 3. The marker and the descriptor

- [x] 3.1 The marker and the descriptor have nine members with an action, byte for byte as before without one; the server accepts and refuses the descriptors listed, the time limit at most 2^31-1 (`internal/render` `TestFormDescriptorAction`)
- [x] 3.2 The browser's table refuses a descriptor whose action is of another origin, or none after a limit of 0 (`browser/test/formRender.test.mjs`: `a descriptor's action is a same-origin path`)
- [x] 3.3 The browser's marker check accepts nine members with a same-origin action and refuses the others (`browser/test/formAction.test.mjs`: `a marker of nine members carries a same-origin action`)
- [x] 3.4 A render in the browser writes the marker entry of nine members (`browser/test/formRender.test.mjs`: `a fixed action is written whatever the address`)

## 4. Serving

- [x] 4.1 A submission at another path answers as an unknown name, its function not run, in place and without JavaScript; the action's query is not compared; the destinations and the 422 are at the action (`ui` `TestActionOneAddress`)
- [x] 4.2 An upload hook is served at the action alone (`ui` `TestActionUploadHooks`)
- [x] 4.3 A guarded form whose action is outside its guard answers as an unknown name; a refused visitor at the action gets what an unknown name gets; an admitted one is served (`ui` `TestActionOfAGuardedForm`)
- [x] 4.4 An action beside the tree's final slash answers 404 and development logs it once per form, also where the tree redirects the post, and nothing in production (`ui` `TestActionBesideTheTreesSlash`, `TestActionSlashRedirectWarns`)
- [x] 4.5 An action that names no page answers 404 and development logs it once per form, nothing in production (`ui` `TestActionNamesNoPage`, `TestActionNamesNoPageQuietInProduction`)
- [x] 4.6 Another spelling of the action's path gets the tree's redirect to the canonical one (`ui` `TestActionOtherSpelling`)
- [x] 4.7 A known form posted at a path that names no page answers as an unknown name (`ui` `TestKnownFormAtAPathThatNamesNoPage`)

## 5. The runtime

- [x] 5.1 The runtime posts to the action from any page, shows a 422's errors, and stays (`browser/test/form.stay.test.mjs`: `a form with an action posts there from any page, shows its errors and stays`)
- [x] 5.2 An instance posts with its key, and a forged action binds nothing (`browser/test/form.stay.test.mjs`: `an instance's action carries its key; a forged action binds nothing`)
- [x] 5.3 The hooks and the submission go to the action (`browser/test/form.direct.test.mjs`: `the hooks and the submission of a form with an action go to the action`)
- [x] 5.4 A marker whose action is not its descriptor's is skipped (`browser/test/formAction.test.mjs`: `a marker's action must be its descriptor's`)

## 6. Not run, no test cited

- [x] 6.1 The Chrome case `TestFormActionFromAnyPage` (`browser/e2e/formaction_e2e_test.go`) was NOT RUN and is cited in no scenario
- [x] 6.2 `docs/forms.md` ("One address on every page: `ui.Action`") says the same: no test, read against the code
