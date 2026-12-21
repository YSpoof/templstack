# Tasks

## 1. The build names only the probe

- [x] 1.1 The reserved probe name answers 404 with `no-store` and the build; no other unknown name, another runtime's directory, escaped spelling, missing file or `ui.Files` miss carries the build, for GET and HEAD (`ui` `TestOnlyTheBuildProbeNamesTheBuild`)
- [x] 1.2 The probe answers every method alike, with no `Allow` (`ui` `TestBuildProbeAnswersEveryMethodAlike`)
- [x] 1.3 The runtime asks for the reserved name (`ui` `TestBuildProbeNameIsTheRuntimes`)
- [x] 1.4 The runtime's decision against the server's own answers: the probe with the page's build then the module's status; the probe without the build reloads (`browser/test/code.test.mjs`: `refusedCode: the probe names the page's build, the guard refuses`, `refusedCode: the probe names no build`)
- [x] 1.5 The probes' behaviour is unchanged (`browser/test/runtime.gone.test.mjs`: `a code module that fails at start-up: the build probe gets no answer`, `...: the build probe names another build`, `...: the build probe names no build`, `...: the module answers 401`, `...: the module answers 403`, `...: the module answers 404`, `...: the module's address redirects`)

## 2. An unknown name answers as a refused one

- [x] 2.1 A code module, a view module and a view module in development mode refused with `ui.ErrorPage(w, r, 404)` answer as a name no module has, for every method, with revalidation and gzip, with no build, `ETag`, `Vary` or `Content-Encoding` (`ui` `TestAlikePairsCarryTheBuildHeaderAlike`)
- [x] 2.2 A method other than GET and HEAD gets that 404 before the lookup and the chain, also for a module the guard hands on, with no `Allow` (`ui` `TestAlikePairsCarryTheBuildHeaderAlike`; `ui/internal/codetest` `TestModuleAnswer`; `ui` `TestViewServing`, `TestViewServedForNavigation`)
- [x] 2.3 A guard's bare `http.NotFound` lacks `Cache-Control: no-store` (`ui` `TestCodeRefusedWithHTTPNotFoundLacksNoStore`)
- [x] 2.4 A code name no module has, in the runtime directory, is 404 `no-store` (`ui/internal/codetest` `TestUnknownModule`)
- [x] 2.5 A view name is 404 `no-store` in production and with the default after views were on (`ui` `TestViewServing`, `TestViewServedForNavigation`)

## 3. Archive

- [x] 3.1 The change is archived and every spec validates (`openspec validate --all`)
