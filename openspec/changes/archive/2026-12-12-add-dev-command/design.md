# Design

## Context

`cmd/templstack` has `run(args, wd, stdout, stderr) int` with the `generate`
command. After `use-templ`, `templstack generate` runs templ's generator in
process and rewrites the marker calls; plain `templ generate` output fails at
run time.

The loop: watch `.templ` and `.go` files, run `templstack generate`, build,
restart, and reload the browser.

The user chose the shape on 2026-12-12: an own loop on templ's file watcher,
an own process runner, and browser reload through the framework itself, with
no proxy and no second port. A review of the first implementation (package
`internal/dev` on branch `feat/dev`, built on templ's proxy) led to dropping
the proxy. Decisions 3 to 7 were taken without the user **(unreviewed)**.

## Goals / Non-Goals

**Goals:** a loop that is correct and small; generation only ever done by
`templstack generate`; browser reload after each successful restart; nothing of
the reload machinery present outside development mode.

**Non-Goals:** speed tricks, hot replacement of code without a restart,
templ's text fast path, reload of pages that do not load the framework's
script.

## Decisions

### 1. Own loop on templ's file watcher

`templstack dev` watches through templ's exported `watcher` package (under
`github.com/a-h/templ/cmd/templ/generatecmd`), which uses native file
events. On a batch of events it runs `templstack generate` in process, builds, and
on success stops the old application and starts the new one. templ's
`Generate.Run` is not used: it cannot take another generate step.

The text fast path is never enabled: `TEMPL_DEV_MODE` stays unset for the
application. That path reads string literals by index from a text file templ
writes; the framework's generation changes the template tree and shifts those
indexes.

### 2. Own process runner

templ's `run` package is not used: it takes the command as one shell string,
ignores the output writers it is given, and cannot report an application that
exits by itself. The own runner starts the built program directly with its
arguments, in its own process group where the platform has them, passes its
output through, reports an exit, and stops the whole group: interrupt, then
kill after 3 seconds. After an interrupt of the command no process is left.

### 3. Reload through the framework: development mode

The command starts the application with `TEMPLSTACK_DEV=1`. In that mode, and only
then:

- the assets handler serves an event stream at `/_templstack/dev/events` that
  names the running build: a value chosen at random when the program starts,
  so it differs for every start. On every connection it first sends a
  `retry: 300` line, so the browser reconnects after 300 ms, then the build
  as the first message, and then stays open;
- `ui.Scripts()` marks its script element with `data-templstack-dev="BUILD"`, the
  identity of the build that rendered the page;
- the browser runtime, seeing the attribute, keeps an `EventSource` on the
  stream. When the stream names another build than the page's own, the page
  reloads once; this also covers a restart that happened while the page was
  loading.

A restart drops the stream; the new process names a new build, so every open
page reloads once. A failed generate or build never touches the running
process, so the stream stays up and nothing reloads. A page that does not
include `ui.Scripts()` never opens the stream and does not reload by itself.
Outside development mode the endpoint answers 404, the script element has no
mark and the runtime opens nothing.

Rejected alternatives:

- **templ's reload proxy** (an own loop around templ's `watcher`, `proxy` and
  `run`, the previous plan): its event stream can panic with "send on closed
  channel" when two reloads land close together or a client disconnects, and
  its transport retries a dead application for about eleven minutes without
  watching the request's context. It also needs a second port that the
  developer must open instead of the application's.
- **Wrap templ's watcher** (`templ generate --watch --proxy=... --cmd=...`):
  in watch mode templ writes its own `_templ.go` and `_templ.txt` files and
  skips the command for text-only edits, so generation would partly bypass
  `templstack generate`; it also brings the proxy above.
- **Own polling loop without reload**: correct, but the developer reloads by
  hand, and polling repeats what templ's watcher does with native events.

### 4. Which events count

`*.templ`, `*.go` except generated files (`*_templ.go`, `routes_templstack.go`),
and `go.mod`. Files whose name starts with `.`, `_` or `#` (editor backups
and lock files) are ignored, and so are directories named `testdata`,
`node_modules` or starting with `.` or `_` below the project directory. The
project directory itself is watched whatever its name, or, where the watcher
cannot, the command stops at start with an error naming it. Events are
collected until 100 ms pass without a new one, so a save of several files is
one rebuild.

### 5. Build with the go command

`go build -o .templstack/dev/app.new <package>` as a child process, renamed to
`.templstack/dev/app` when it starts: the user's tool chain doing what `go build`
always does. The watcher ignores `.templstack/`; the command writes no
`.gitignore` entry, and the documentation tells the user to ignore
`.templstack/`. On every change everything below the working directory is
regenerated; the package argument only selects what is built.

### 6. Swap after success

Generate and build first, then stop the old process and start the new one. A
failed step leaves the old process alone.

### 7. Testable loop

The loop takes an interface for its effects (generate, build, start, stop,
events, clock), so tests drive it with fakes and virtual time. One test uses
the real pieces on a tiny templ program, through the development stream.

## Risks / Trade-offs

- [`TEMPLSTACK_DEV=1` set in production] The stream reveals only a random build
  value and holds one connection per open page. → Documented as a
  development setting; the command is the only place that sets it.
- [Reload of pages without `ui.Scripts()`] They do not reload. → Documented;
  every framework page includes it.
- [Port still in use] The old process is stopped before the new one starts.
  → The new process fails loudly; a retry can be added if it shows up.
- [One connection per open tab] Each open tab holds one event-stream
  connection; over HTTP/1.1 browsers allow about six per host, so many open
  tabs of one application can stall its other requests. → Close tabs, or
  serve over HTTP/2 in development.
- [templ's watcher is not a documented API] → Pinned version; the real-pieces
  test breaks on an incompatible upgrade.
