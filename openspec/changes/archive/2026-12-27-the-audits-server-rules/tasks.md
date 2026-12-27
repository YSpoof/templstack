## 1. Forms

- [x] 1.1 A body the middleware read is decoded as sent (`ui` `TestFormBodyReadByMiddleware`, `TestFormBodyReaderFailsOnce`)
- [x] 1.2 A body read before the page is 400 and logged (`ui` `TestFormBodyReadBeforeThePage`)
- [x] 1.3 A page URL of another origin, or a request line without a path, is 400; any other is served (`ui` `TestFormPageURLNoDestination`, `TestFormPageURLOfAnotherOrigin`, `TestFormPageWithoutAPath`, `TestFormAbsoluteFormWithoutAPath`)
- [x] 1.4 The texts of a pointer field after `ui.Again` are `FieldTexts` (`internal/render` `TestAgainShowsAPointerField`)

## 2. Modules

- [x] 2.1 A chain's own answer is never stored (`ui` `TestModuleRefusalOfTheChainIsNeverStored`, `TestModuleRefusedWithHTTPNotFoundAnswersAsUnknown`)
- [x] 2.2 An `ssr=false` page's view is served beside one of equal text (`ui` `TestViewSameTextOneTreeBrowserPage`)

## 3. Route tree

- [x] 3.1 A package the tree was not given is behind the guard above it (`internal/routes` `TestSkippedDirectoryBelowGuard`, `TestCodeGuardBySegments`)
- [x] 3.2 A mark that would mark nothing is an error (`internal/routes` `TestMiddlewareMarkWithSpace`, `TestErrors`)

## 4. Command

- [x] 4.1 Nothing of the application's at a generated name is overwritten (`cmd/templstack` `TestHandWrittenNotOverwritten`, `TestUnreadableNotOverwritten`, `TestDirectoryAtGeneratedNameRefused`, `TestEmptyFileAtGeneratedNameWritten`, `TestGeneratedWithCRLFWrittenAgain`, `TestLinkedGeneratedFileModeNotKept`)
- [x] 4.2 The compiler cache is private (`internal/styles` `TestCacheDirectoryPrivate`, `TestCacheDirectoryOwner`, `TestCacheDirectoryLinked`, `TestTailwindLinkedVersionDirectory`)
- [x] 4.3 `templstack daisyui` reads regular files only and keeps the right mode (`cmd/templstack` `TestDaisyuiEntryIsAPipe`; `internal/styles` `TestDaisyuiReadsNoPipe`, `TestDaisyuiNewFileMode`, `TestDaisyui`, `TestDaisyuiLinkModeNotKept`)

## 5. Resources

- [x] 5.1 Text that is not UTF-8 is no argument, behind an optional value too (`internal/render` `TestEncodeArgsOptionalTextNotUTF8`, `TestEncodeArgsLeavesOutWhatNeverTravels`; `ui` `TestResourceArgumentNotUTF8`)

## 6. Test helpers

- [x] 6.1 `With` keeps the placements (`ui/uitest` `TestWithKeepsShowing`)
- [x] 6.2 `Follow` reads a `Location` as a browser does (`ui/uitest` `TestFollowReadsLocationAsABrowser`, `TestFollowRefusesWhatTheRuntimeRefuses`, `TestFollowEncodesTheQueryAsABrowser`, `TestFollowOwnSchemeWithoutSlashesIsRelative`)
- [x] 6.3 `From` refuses a sibling under `.localhost` (`ui/uitest` `TestFromRefusesOrigins`)

## 7. Later audits

- [x] 7.1 A form's action on a long address is short and answered 414 (`ui` `TestFormActionOfALongAddressIsRefusedAsTheAddressIs`; `internal/render` `TestFormActionTable`, `TestFormActionOfALongAddressIsBounded`; `rx/ref` `TestFormRefReadsTheQueryOnce`; `ui` `TestActionRefused`; `browser` `formAction.test.mjs`, `navigate.formActionKept.test.mjs`)
- [x] 7.2 A path value that is not UTF-8 names no page (`internal/routes/handlertest` `TestInvalidUTF8NamesNoPage`, `TestLinkOfInvalidUTF8`, `TestMoreBadHandlerValuesAnswerAsUnknown`)
- [x] 7.3 A guard in a left-out file is an error (`internal/templgen` `TestMiddlewareInAFileTheGeneratingBuildLeavesOut`, `TestLeftOutFilesWithoutLostMiddleware`, `TestMiddlewareInACgoFileWithoutCgo`, `TestMiddlewareInALinkedFile`, `TestAttachInAFileTheGeneratingBuildLeavesOut`, `TestMisspelledMiddlewareInALeftOutFile`; `internal/routes` `TestMiddlewareInExcludedFile`)
- [x] 7.4 Every tree above a package guards it, and every attachment is found (`internal/templgen` `TestTreesOfEveryRootAbove`, `TestTreeInSkippedDirectoryBelowGuard`, `TestUnreadableTreeAboveNearestRoot`, `TestAttachPaths`, `TestMisspelledAttachStillAsked`)
- [x] 7.5 The generator refuses misspelled marks (`internal/templgen` `TestMisspelledMarksOutsideATree`, `TestNearSpellingsOfTheGeneratorsMarks`, `TestMarkSpellingAsTheRouteTree`, `TestPageDirectiveSpelling`, `TestServerDirectiveSpelling`, `TestDirectivesAsTheRouteTreeReadsThem`)
- [x] 7.6 Empty and CR LF generated files are the generator's (`internal/templgen` `TestOwnFilesWithCRLFOrEmpty`, `TestEmptyOwnFilesNotRead`, `TestHeaderWithoutLineBreak`; `cmd/templstack` `TestStaleWithCRLFRemoved`)
- [x] 7.7 A 400 quotes little of the body and no reader's error (`ui` `TestRefusalQuotesAtMostFortyCharacters`, `TestRefusalOfUnreadBodyHoldsNoAddress`)
- [x] 7.8 The marks a left-out file loses, near spellings with a reason, and a hand-written file at a generated name (`internal/templgen` `TestMiddlewareInAFileTheGeneratingBuildLeavesOut`, `TestAttachInAFileTheGeneratingBuildLeavesOut`, `TestServerMarkInAFileTheGeneratingBuildLeavesOut`, `TestStaticMarkSpellings`, `TestHandWrittenFileAtTheHandlersName`)
- [x] 7.9 The values sent back (`ui/uitest` `TestInPlaceValuesSendsNoSecretBack`, `TestSentBackNeedsTheValues`, `TestFormErrorsReadsAnAnswerWithValues`; `ui` `TestReadFormErrors`)
- [x] 7.10 What a page announces (`ui/uitest` `TestShownOfSkipsWhatABrowserReadsAsText`, `TestConflictingTokensBindNothing`; `internal/render` `TestRuntimeScripts`, `TestPageTokenOfDisagreeingScripts`)
