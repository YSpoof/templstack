# Tasks

## 1. A form's fixed action through a generated tree

- [x] 1.1 A form whose action is its page's address as the tree spells it is served there, in a document (303) and in place (204 with the redirect), and the page renders that action, in the tree without and the tree with the final slash (`ui/uitest` `TestFormActionAtTheTreesAddress`, over `browser/e2e/formslash/plain` and `browser/e2e/formslash/slash`)
- [x] 1.2 A form whose action differs by the final slash alone gets, at the action's path, the tree's 308 to its own spelling with the function not run, in a document and in place (`ui/uitest` `TestFormActionBesideTheTreesSlash`)
- [x] 1.3 At the tree's spelling the same form answers the 404 of an unknown form name, equal in status, headers but `Date` and body, in a document and in place (`TestFormActionBesideTheTreesSlash`)
- [x] 1.4 In development one warning per form names the form, its action and the tree's address; in production none (`TestFormActionBesideTheTreesSlash`)
- [x] 1.5 The page renders the action as declared (`TestFormActionBesideTheTreesSlash`)
- [x] 1.6 The form at the tree's own address logs no warning in development (`TestFormActionAtTheTreesAddress`)
