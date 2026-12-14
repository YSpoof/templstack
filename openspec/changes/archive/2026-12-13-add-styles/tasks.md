# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. No test reaches the network: downloads are tested
against `httptest` servers, the compiler is a fake (the test binary run
again with an environment variable, writing fixed CSS and recording its
arguments), and the pins are replaced through package variables in tests.

Order and parallelism:

- Group 1 is the smallest step useful on its own (Tailwind class names in
  `rx.Class`, with a stylesheet the application builds itself) and is
  independent of everything else.
- Groups 1, 2, 3 and 5 are independent and can be built in parallel; they
  own disjoint files.
- Group 4 needs 2 and 3. Group 6 needs 2 and 4 (`cmd/templstack/run.go`
  usage). Group 7 needs all.
- Hot files, one owner each: `browser/testdata/names.json` (group 1),
  `ui/assets.go` and `docs/reference.md` (group 3),
  `cmd/templstack/run.go` (group 4), `docs/security.md` (group 1, then
  group 7 after it). `go.mod` does not change.

## 1. Widened class-name rule

- [x] 1.1 Replace the class-name cases in `browser/testdata/names.json`: every character of `! # $ & ( ) * + , ; = > ? @ ^ { | } ~` as `a<c>` valid, `1a`, `9lives`, `-1`, `-1a` valid, the eight names `2xl:flex`, `data-[state=open]:block`, `bg-[#fff]`, `w-[calc(100%-1rem)]`, `!p-4`, `*:p-2`, `@md:flex`, `[&>p]:mt-2` valid; `a"`, `a'`, `` a` ``, `a\`, `a<`, empty, space, tab, newline, CR, form feed, NUL, `0x7F`, no-break space, `é` invalid; verify both readers fail on the old rule before 1.2 and 1.3
- [x] 1.2 Change the Go rule to printable ASCII without `" ' ` \ <` and drop `classNameStart` (`internal/render/css.go`), and the rule text in the generator's error (`internal/templgen/reactivity.go`) and the panic of `ClassRef` (`rx/ref/toggle.go`); verify `internal/render/shared_test.go` and `ui/shared_test.go` pass on the new table, and generator cases in `internal/templgen` tests for an accepted `2xl:flex` and a refused `a<`
- [x] 1.3 Change `safeClassName` and its comment to the same two tests (`browser/bind.js`); verify `browser/shared.test.mjs` passes on the new table and a `node --test` case in `browser/runtime.attribute.test.mjs` (or the class-toggle test file) for a marker naming `[&>p]:mt-2`
- [x] 1.4 Round trip: for every valid class name of `names.json`, render `ClassRef` with a toggle, decode the `class` and `data-ts-*` attribute values with `html.UnescapeString`, and check the class list and the marker's name field (`rx/ref/toggle_test.go`); verify it passes for every valid name and that the test lists every added character
- [x] 1.5 End to end: a test template toggling one class per added character and the eight Tailwind names, checked in headless Chrome after a signal change (`browser/classnames_e2e_test.go`, hand-written markers as in `browser/reactive_e2e_test.go`; the generator side is the golden `internal/templgen/testdata/golden/tailwind`); verify `scripts/e2e.sh`
- [x] 1.6 Document the rule (`docs/reactivity.md`, the class-name line of `docs/security.md`); verify every example name in the text is in `names.json`

## 2. Compiler: pins, download, override (`internal/styles`)

- [x] 2.1 Add `internal/styles/pins.go` with `tailwindVersion`, the seven Tailwind asset sums, `daisyuiVersion` and the two daisyUI sums, filled by 2.6; and `platform.go` choosing the asset from `GOOS`, `GOARCH` and the musl loader (a function variable for tests); verify `internal/styles/platform_test.go` for every pinned platform, both musl cases and an unsupported one naming `TEMPLSTACK_TAILWIND`
- [x] 2.2 Add the verified download (`fetch.go`): request with the run's context, at most a given size, stream into a temporary file in the target directory while hashing, rename on match, remove on mismatch; and the lock (`lock.go`: a lock file created with `O_CREATE|O_EXCL`, touched while held, taken over when stale, a bounded wait; standard library only, `go.mod` unchanged); verify `internal/styles/fetch_test.go` against `httptest`: success, wrong sum (no file left), too large, 404, cancelled context, cached file makes no request, two processes (the test binary re-run) download once, a stale lock taken over, a bounded wait
- [x] 2.3 Add `Tailwind(ctx, stderr)` returning the compiler path: `TEMPLSTACK_TAILWIND` (path or `PATH` name, hashed once per process, accepted on a pinned sum or `TEMPLSTACK_TAILWIND_SHA256`) or the cached or downloaded asset under `os.UserCacheDir()/templstack/tailwindcss-VERSION/`, with the one announcement line (`tailwind.go`); verify `internal/styles/tailwind_test.go`: override accepted, refused with the exact message, vouched by the sum variable, missing file, download path with a temporary cache directory
- [x] 2.4 Add `Build(ctx, compiler, root)` running `tailwindcss -i styles/app.css --minify` in `root`, returning standard output, and on failure an error `styles/app.css: tailwindcss: ` with trimmed standard error (`tailwind.go`); verify cases with the fake compiler: arguments and directory recorded, output returned, failure text, cancellation kills it
- [x] 2.5 Add `Daisyui(ctx, dir)` fetching both files into memory, verifying both, then writing both through a temporary file and a rename, reporting which changed (`daisyui.go`); verify `internal/styles/daisyui_test.go` against `httptest`: first write, equal files untouched, update replaces, one bad sum writes nothing
- [x] 2.6 Add the pin updater `internal/styles/pin/main.go` (`encoding/json/v2`; GitHub release API, download, compare with each asset's `digest`, rewrite `pins.go`), run it once by hand for the latest Tailwind 4.3 and daisyUI 5.8 patches, and commit the reviewed `pins.go`; verify `go vet ./internal/styles/...` and a unit test of the `pins.go` rendering from a fixed release JSON (no network)

## 3. Serving and linking (`ui`)

- [x] 3.1 Add the stylesheet registry and `ui.Styles()` (`ui/styles.go`), `link.RegisterStyles` (`ui/internal/link/link.go`) and `gen.RegisterStyles` (`ui/gen/gen.go`); a second different registration panics; verify `ui/styles_test.go`: link with the fingerprint, stable link with development mode, render error without a stylesheet naming `styles/app.css` and `templstack generate`, double registration
- [x] 3.2 Serve `styles-HASH.css` (immutable) and `styles.css` (`no-cache`) as `text/css; charset=utf-8` with ETag and `nosniff`, 404 for another hash or without a stylesheet (`ui/assets.go`); verify `ui/styles_test.go` cases for every scenario of "Stylesheet served", 304, HEAD, 405 on POST, and that the JavaScript files keep their headers (`ui/assets_test.go` or its existing file)
- [x] 3.3 Check the head digest: two pages with `@ui.Styles()` have equal digests, a page without it differs (`ui/styles_test.go`, `TestStylesHeadDigest`); verify it passes without a change to `ui/head.go`
- [x] 3.4 Document `ui.Styles` and `gen.RegisterStyles` (`docs/reference.md`); verify the names match the code

## 4. Generation (`cmd/templstack`)

- [x] 4.1 After a root package succeeds and its tree has no failure, when `styles/app.css` exists: get the compiler, build, and add `styles_templstack.css` (header and output) and `styles_templstack.go` (header, embed, `init` calling `gen.RegisterStyles`) to the root's files, after `Provide`; a build error fails the tree (`cmd/templstack/run.go`, a new `cmd/templstack/styles.go`); verify `cmd/templstack/styles_test.go` with the fake compiler through `TEMPLSTACK_TAILWIND` and `TEMPLSTACK_TAILWIND_SHA256`: files written, second run rewrites nothing, compiler failure leaves every file of the tree unchanged with exit 1 and the prefix, no entry means the compiler is never started and no request is made (a closed `httptest` server as the download base)
- [x] 4.2 Remove stale styles files by header when the entry is gone, keep files without the header (`cmd/templstack/run.go`); verify cases in `cmd/templstack/styles_test.go`
- [x] 4.3 A fresh clone: delete both generated files, run generate with the fake compiler, then `go build` the tree's module; also a tree with `styles_templstack.go` present and the CSS missing; verify both build (loader and `//go:embed`)
- [x] 4.4 Write the usage line for `templstack daisyui` beside the others (`cmd/templstack/run.go`, `cmd/templstack/main.go` doc); verify the usage line (`cmd/templstack/daisyui_test.go`, `TestDaisyuiUsageLine`; the existing usage tests check by substring and stay)
- [x] 4.5 Document generation of styles, the variables and committing the files (`docs/dev.md` generate section, new `docs/styles.md` with the entry file, detection and what is missed, `@source inline`); verify every command in the documents is the one the tests run

## 5. Development loop (`internal/dev`)

- [x] 5.1 Add `.css` and `.mjs` to `watchPattern` (`internal/dev/watch.go`) and let `ignoreFunc` count them, ignoring the names listed in `Generated` for every extension (`internal/dev/loop.go`); pass `styles_templstack.go` and `styles_templstack.css` in `Generated` (`cmd/templstack/dev.go`); verify `internal/dev/loop_test.go` cases for every scenario of "Restart on change" and "Ignored files and directories" (`.css` counts, `.mjs` counts, `styles_templstack.css` ignored, `go.sum` and `.md` ignored)
- [x] 5.2 Document the CSS rebuild in `docs/dev.md` ("On a change to ..."); verify the listed extensions match `watchPattern`

## 6. Vendoring daisyUI (`templstack daisyui`)

- [x] 6.1 Add `templstack daisyui [directory]`: resolve the tree root, refuse without `app.templ` or `styles/app.css`, call `styles.Daisyui`, print written and updated files, print the `@plugin` block when the entry lacks `"./daisyui.mjs"`, never write the entry (`cmd/templstack/daisyui.go`, the switch in `cmd/templstack/run.go`); verify `cmd/templstack/daisyui_test.go` against `httptest` for every scenario of "Vendoring daisyUI" and "Lines to add printed, entry never edited", the entry's bytes unchanged in each, and exit 2 on two directories
- [x] 6.2 Document daisyUI in `docs/styles.md`: the command, the printed block, `daisyui-theme.mjs` for custom themes, the sentence "`themes: light --default, dark --prefersdark` follows the visitor's system setting; a manual theme switch is the application's own business"; verify the block matches the command's output in the test

## 7. Example, end to end, policy

- [x] 7.1 Opt `examples/hello` in: `styles/app.css` (Tailwind alone), `@ui.Styles()` in `app.templ`, the `<style>` block replaced by Tailwind classes, a toggle with a Tailwind variant; generate once with the real pinned compiler (network, by a maintainer) and commit the two generated files; verify `examples/hello` tests (`hello_test.go`, `head_test.go`) for the link, the served CSS and equal digests across pages, with no compiler on the test machine
- [x] 7.2 End to end in headless Chrome: a page of the example has a computed style from the stylesheet, a navigation keeps it, and in development mode a `.css` edit reloads with the new style (`browser/dev_e2e_test.go`, `examples/hello/e2e_test.go`); verify `scripts/e2e.sh` with the fake compiler for the development case (built as `examples/hello/styled_e2e_test.go`, `TestStyledInTheBrowser`; the development case as `cmd/templstack/stylesdev_test.go`, `TestDevStylesheetEdited`, with the fake compiler, the page reload itself being `browser/dev_e2e_test.go`'s)
- [x] 7.3 Content security policy: `style-src 'self'` covers the stylesheet; `rx.Style`, daisyUI's `radial-progress` and `countdown` need `style-src-attr 'unsafe-inline'` (`docs/security.md`, `docs/styles.md`); verify an e2e or `ui` test that the stylesheet loads under `Content-Security-Policy: style-src 'self'` (`TestStyledUnderPolicy`)

## Workflow follow-up

- Archive the change after review; sync `styles`, `client-reactivity` and `dev-command`.
