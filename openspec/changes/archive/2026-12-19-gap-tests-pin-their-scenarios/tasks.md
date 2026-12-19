# Tasks

- [x] 1.1 Every bad shape of a key panics in each constructor with its own name, and the good ones do not (`rx` `TestStoredConstructorKeyShapes`)
- [x] 1.2 `Use` twice for one handle in one render declares two signals of one key, whose entries differ in the id alone (`rx` `TestStoredUseTwice`)
- [x] 1.3 A handle's declaration is read in the two shapes the generator knows, and every other shape stops the page (`internal/templgen` `TestStoredHandleReads`)
- [x] 1.4 `Use` twice in one template writes two declarations, byte for byte what the direct call writes (`internal/templgen` `TestStoredUsedTwice`)
- [x] 1.5 Struct literals of equal values agree whatever their spelling (`internal/templgen` `TestStoredAgreementComparesValues`)
- [x] 1.6 A handle across route trees is one declaration; a direct call that disagrees is an error in either generation order (`internal/templgen` `TestStoredHandleAcrossRouteTrees`, `TestStoredHandleDisagreesAcrossRouteTrees`)
- [x] 1.7 A handle of another module stops the page (`internal/templgen` `TestStoredHandleOtherModule`)
- [x] 2.1 The runtime's headers make a prefetch and a navigation, no view navigation and no data request (`ui` `TestIsPrefetchRuntimeHeaders`)
- [x] 2.2 Every shape of `Sec-Purpose`, method and runtime header value (`ui` `TestIsPrefetchHeaderShapes`)
- [x] 3.1 Answers that carry no file have no policy; a 416 carries it (`ui` `TestFilesNoScriptOtherAnswers`)
- [x] 3.2 Names that only look like documents are typed by their last extension, and carry the policy only when SVG or XML (`ui` `TestFilesDocumentLookalikes`)
