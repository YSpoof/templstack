## 1. Values

- [x] 1.1 A string that is not valid UTF-8 is refused by the codec, the error naming the place: `internal/render` `TestInvalidTextIsNoValue`, `TestInvalidTextOfASignal`; `rx` `TestInvalidUTF8`, `TestInvalidUTF8Payload`
- [x] 1.2 A held signal the table cannot write fails the render: `internal/render` `TestTableErrorOfHeldState`
- [x] 1.3 A consumer read of such a result is refused; a view's read the browser does not follow is shown in development, with a warning, and member `v` left out: `internal/render` `TestInvalidTextOfAResource`; `ui` `TestInvalidTextOfAnUnfollowedReadInDevelopment`
- [x] 1.4 A field error and the input of `ui.Again`: `internal/render` `TestInvalidTextOfAFormOutcome`

## 2. Answers

- [x] 2.1 The page: `ui` `TestInvalidTextFailsThePage`, `TestInvalidTextThatDoesNotTravelIsShown`
- [x] 2.2 Procedure, shard, resource set, riding read, stream and attached stream: `ui` `TestInvalidTextFailsTheEndpoint`
- [x] 2.3 View navigation: `ui` `TestInvalidTextOfAViewNavigation`
- [x] 2.4 Form and `ui.ProblemText`: `ui` `TestInvalidTextOfAForm`, `TestInvalidTextOfProblemText`; a direct-upload hook's message: `TestDirectBegin`
- [x] 2.5 `ui.ValidText`: `ui` `TestValidText`, `ExampleValidText`

## 3. Links

- [x] 3.1 A link panics on such a path value, `…OK` returns false: `internal/routes/handlertest` `TestLinkOfInvalidUTF8`
- [x] 3.2 The browser panics on a lone surrogate alike: `internal/transpile` `TestLinksRunNotUTF8`, `TestLinkCopiesCurrent`
- [x] 3.3 A link checks its value in time linear in it: `internal/routes/handlertest` `TestLinkOfLongText`; `internal/transpile` `TestLinksRunLong`

## 4. Docs

- [x] 4.1 `docs/values.md`, "Strings", and the guides that name it
