# Tasks

- [x] 1.1 A password input's field is never in member `o` of a 422 page, `ui.Sensitive` or not (`ui` `TestAud3OutcomeEchoesAnUnmarkedPassword`)
- [x] 1.2 The outcome's member leaves registered and noted passwords out, a row's field in every row, and the outcome's input is not changed (`internal/render` `TestOutcomeMemberLeavesPasswordsOut`)
- [x] 1.3 A field registered by input type is sensitive in every form of that input, created before or after, in `f.Values` and the descriptor (`ui` `TestRegisteredPasswordsAreSensitive`)
- [x] 1.4 The generator registers the password paths of each file by input type, through helpers, and stops a view for a path it cannot follow (`internal/templgen` `TestPasswordInputsRegistered`)
- [x] 1.5 The runtime empties a password input after a 422 in place without `ui.Sensitive`, in any case of its type, and not a text input (`browser` `form.field.test.mjs`: `a password input is emptied after a 422 in place without ui.Sensitive`)
- [x] 1.6 A password input writes what kind `""` writes (`browser` `formRender.test.mjs`)
- [x] 1.7 End to end, a password of a refused submission is given back nowhere (`browser/e2e` `TestPasswordNeverGivenBack`)
- [x] 2.1 A view's form is described only when placed for the request, in the document and in the fallback of a refused view navigation (`ui` `TestViewFormDescriptorNeedsPlacement`)
- [x] 2.2 A page's first load describes no unplaced form; a placed one keeps its descriptor (`ui` `TestPageCarriesNoDescriptorOfAnUnplacedForm`)
- [x] 2.3 An error page's table carries nothing of its route's view (`ui` `TestErrorPageCarriesNothingOfTheRoutesView`)
- [x] 3.1 `formField` and `errorFor` of the browser throw for a path outside the grammar (`browser` `formRender.test.mjs`: `a path that is no field path fails the render, as the server's panics`)
