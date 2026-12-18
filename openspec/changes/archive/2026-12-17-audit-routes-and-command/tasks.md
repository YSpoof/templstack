# Tasks

- [x] 1.1 An unknown path is served by one directory for error page and middleware, the literal before the parameter, else the deeper first (`internal/routes/handlertest` `TestGuardBeside`, golden tree `guardbeside`)
- [x] 1.2 A package is below a directory, and guarded by its middleware, by whole path segments (`internal/routes` `TestUnderBySegments`, `TestCodeGuardBySegments`)
- [x] 1.3 Directories with one URL and other middleware are an error; one middleware above both is none (`internal/routes` `TestSharedURLOtherMiddleware`)
- [x] 1.4 The whole name of a page's or an endpoint's file is checked, with or without a URL segment (`internal/routes` `TestFileNamesWithoutSegment`)
- [x] 1.5 A directory parameter's type is the expression parsed (`internal/routes` `TestDirectoryParameterTypeAsParsed`)
- [x] 2.1 `generate -json` without `-explain=all` is usage, exit 2, nothing generated (`cmd/templstack` `TestJSONUsage`)
- [x] 2.2 A linked `app.templ` is an error, exit 1, for `generate`, `generate DIR`, `-explain` and `-mark` (`cmd/templstack` `TestLinkedRootFileRefused`)
- [x] 2.3 Control characters of a reason are printed as text; `-json` carries the reason as it is (`cmd/templstack` `TestReasonControlCharactersAsText`)
- [x] 2.4 Control characters and bytes that are not UTF-8 of a name are printed as text, the line feed too (`cmd/templstack` `TestNameControlCharactersAsText`, `TestVisible`)
- [x] 2.5 The write phase reads no pipe at a generated file's name (`cmd/templstack` `TestWritePhaseReadsNoPipe`)
- [x] 2.6 The generator reads no pipe at a generated file's name and replaces it (`cmd/templstack` `TestGeneratedNameTakenByPipe`)
