# Tasks

- [x] 1 `Answer.Stable()` lays an answer out as one text with the escapes and the doubled `⟦`; two answers of one handler read alike for every kind of answer (`TestStableAlike`, `TestStableOneToOne`, `TestExportedNames`)
- [x] 2 The framework's values are replaced as placeholders: render token, nonce, session token, flash seal (`TestStableAlike`, `TestStableFlash`, `TestStableSeveralTokens`)
- [x] 3 Only values of the framework's exact shape are replaced (`render.IsToken`, `link.Shaped`); anything else stays (`TestStableApplicationValues`, `TestStableVisitorToken`)
- [x] 4 A direct upload's hook answer: `⟦UPLOAD⟧` and `⟦EXPIRES⟧` (`TestStableUploadHooks`)
- [x] 5 Every other difference shows (`TestStableSeesDifferences`, `TestStableOneToOne`)
- [x] 6 A refused name and an unknown one compare alike (`TestStableRefusedAsUnknown`, `TestRefusedAnswersAsUnknown`)
- [x] 7 A gzip body is compared decoded; a body that does not decode fails; another encoding stays bytes (`TestStableGzip`)
- [x] 8 Derived answers: `Item`, `Carried` without `Content-Length`, `Rendered` with its shard's headers (`TestStableDerived`, `TestStableDerivedLength`)
- [x] 9 Only a `GET` or `HEAD` that names HTML and a view-navigation-shaped request get the error page; any other request gets the plain answer (`TestOtherMethodsGetThePlainAnswer`)
- [x] 10 Documentation: `docs/testing.md` "Comparing two answers", `docs/packages.md`, `docs/errorpage.md`, `docs/securityanswers.md` (`TestDocsSnippets`)
