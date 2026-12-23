# Tasks

- [x] 1 `Stable()` reads the nonce sources of both policy headers, page or not (`TestStableNonceWithoutPage`, `TestStableNonceOfPage`, `TestStableNoncePolicies`)
- [x] 2 Only a closed source of a nonce's shape is read; anything else shows (`TestStableNonceSeen`, `TestStableConstantNonceReadsAsARandomOne`, `TestStableRefusedAsUnknownUnderANoncePolicy`)
- [x] 3 An answer built by hand reads as a client's of the same status, headers and body (`TestStableByHand`, `TestStableByHandNoHeader`)
- [x] 4 A hand-built answer's gzip body that does not decode panics; a hook's values stay (`TestStableByHandBadGzip`, `TestStableByHandUploadHook`)
- [x] 5 Documentation: `docs/testing.md` "Comparing two answers" (`TestDocsSnippets`)
- [x] 6 Test only: `Follow` on a derived 307 fails (`TestFollowDerivedAnswer`)
- [x] 7 Test only: a `GET` with view navigation headers follows `Accept` (`TestGetWithViewNavigationHeadersFollowsAccept`)
- [x] 8 Test only: a row's sensitive name without an index is refused; its single select marks nothing; a sensitive hidden input is emptied (`TestRowPasswordSentWithoutIndexIsRefused`, `boundSelect.test.mjs`, `form.field.test.mjs`)
- [x] 9 Test only: binding words and shared snapshots (`browser/test/urlState.shared.test.mjs`)
- [x] 10 Test only: an error page shares a handle with its layout; a computed handle value and handles in two packages are refused (`TestErrorPageSharesAHandleWithItsLayout`, `TestErrors`: `statehandleshapes`, `stateclash`)
