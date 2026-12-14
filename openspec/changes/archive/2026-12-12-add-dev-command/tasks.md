# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. Requires the change `use-templ`.

What exists: the loop in `internal/dev`, the command in `cmd/templstack/dev.go`,
the development stream in `ui/dev.go` and the reload in `browser/dev.js`,
with their tests. The documentation is in `docs/dev.md`.

## 1. Loop

- [x] 1.1 Filter templ's watcher events to `*.templ`, `*.go` except `*_templ.go` and `routes_templstack.go`, and `go.mod`, skip ignored directories, and collect a batch until 100 ms pass without an event; verify with unit tests on a temporary tree inside the repository
- [x] 1.2 Implement the loop behind an interface for its effects; verify with fake-driven tests for: first start, one rebuild for several changes, failed generation keeps the process, failed build keeps the process, application exit is reported, interrupt stops the application
- [x] 1.3 Remove templ's proxy from `internal/dev`, start the application with `TEMPLSTACK_DEV=1` and without `TEMPL_DEV_MODE`; verify with a unit test of the application's environment and that `internal/dev` imports no proxy
- [x] 1.4 Ignore file names starting with `.`, `_` or `#`, `_test.go` files and directories named `vendor`, and refuse to start in a directory named `vendor` or `node_modules` or starting with `.` or `_`; verify with unit tests for `#page.templ#`, `.page.templ.swp`, `page_test.go` and a project directory named `_site`
- [x] 1.5 Stop the application as a process group in the own runner (interrupt, kill after 3 seconds) on every platform the runner supports; verify with a test whose application starts a child process and leaves none behind after an interrupt

## 2. Development mode in the framework

- [x] 2.1 Serve the development stream from `ui.Assets()` under `TEMPLSTACK_DEV=1` only at `/_templstack/dev/events` (random build value per start, `retry: 300` then the build as the first message on every connection, held open, closed cleanly when the client leaves), and mark the script element of `ui.Scripts()` with `data-templstack-dev` holding the build identity; verify with `httptest` tests: stream names the build, two starts differ, page marked, and 404 and no mark without `TEMPLSTACK_DEV`
- [x] 2.2 Open the stream in the browser runtime only when the script element carries `data-templstack-dev`, and reload once when the stream names another build than the page's own; verify with `node --test` cases using a fake `EventSource`: no stream without the mark, no reload for the same build, one reload for a new build

## 3. Command and documentation

- [x] 3.1 Wire `templstack dev [package] [-- args]` to `internal/dev`; verify with one test that starts a tiny templ program from testdata inside the repository, opens its development stream, makes a text-only edit of its `.templ` file, sees the stream name a new build and the new text served, then makes a broken edit and sees the build unchanged
- [x] 3.2 Document `templstack dev` and development mode in `README.md` and `docs/dev.md` (every edit restarts, pages reload only with `ui.Scripts()`, `TEMPLSTACK_DEV` is for development only); verify the documented command works: `cmd/templstack/devloop_test.go` runs the real `templstack dev` loop on a tiny templ program (not on `examples/hello`)

- [x] 3.3 Add tests for the clauses that have none (being added now): the package argument and the binary location, a template outside the built package, a `.css` file changing nothing, refused directories through the command, the build identity across starts, the interrupt as a signal, and HTTP answers during an error; verify with tests for each (`cmd/templstack/walkgaps_test.go`, `internal/dev/loop_test.go`, `ui/build_test.go`, `ui/dev_test.go`; the build identity differing between starts is proven only indirectly: the random source is tested, not two starts)

## 4. Integration

- [x] 4.1 Walk the spec scenario by scenario and confirm each maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines and `openspec validate add-dev-command --strict` passes (scenario walk done; what remains is under task 3.3)
