# Proposal

## Why

Trying a change today takes three commands: generate, build, run, and then a
manual reload of the browser. Someone editing a template wants to save the
file and see the change.

## What Changes

- New command `templstack dev [package]`: runs `templstack generate`, builds and
  starts the application, then watches `.templ` and `.go` files through
  templ's file watcher. On a change it generates and builds again, restarts
  the application and the open pages reload.
- The application runs with `TEMPLSTACK_DEV=1`. In that mode the framework serves
  an event stream naming the running build, the page's script element marks
  the page as in development mode, and the browser runtime reloads the page
  when the stream comes back with another build. No proxy, no second port.
- The loop is the framework's own, with its own process runner that stops
  the application as a process group. templ's text fast path is not used, so
  every edit goes through `templstack generate`.
- When generation or the build fails, the errors are printed, the running
  application is kept and no page reloads.
- Arguments after `--` are passed to the application.

Not in this change: hot replacement of code without a restart, templ's text
fast path, reload of pages that do not include the framework's script.

## Capabilities

### New Capabilities

- `dev-command`: the edit, save, reload loop, and the development mode of the
  framework that makes pages reload.

### Modified Capabilities

None.

## Impact

- Depends on the change `use-templ` (`templstack generate` on `.templ` files).
- Code: `internal/dev` (the loop), `cmd/templstack` gains the `dev` command, `ui`
  (development stream, mark on the script element), browser runtime (stream
  client in development mode).
- Files: the built program is kept in `.templstack/` inside the working directory.
- Dependencies: templ's `watcher` package under
  `github.com/a-h/templ/cmd/templ/generatecmd`, from the templ module the
  project already requires.
