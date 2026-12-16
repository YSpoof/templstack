# Own service worker

An application's own service worker, for what the built-in one does not do:
`serviceWorker.js` is embedded and given to the tree's generated `ServiceWorker` as `Source`.
It imports the build module the framework serves beside it,
`./serviceWorkerBuild.js`, with `version`, `buildFiles` and `publicFiles`,
the names of `vite-plugin-typed-sw`; this worker is that plugin's README
worker with the import path changed and navigation preload turned off in
`activate` (a setting of the registration the built-in worker turns on). The
runtime registers it.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/own_worker
```

Try: open the developer tools, Application: the worker, scope `/`, and the
cache `myapp-BUILD` with `/icon`. Open
<http://127.0.0.1:8080/_templstack/serviceWorker.js>: the file with a first
line naming the build, so every deploy installs it again.

- `serviceWorker.js`: the worker, the one JavaScript file of the
  application. `templstack dev` rebuilds when it changes.
- `worker.go`: embeds it and wraps the generated `Handler()` with
  the generated `ServiceWorker`, `/icon` in `PublicFiles`; `main.go` serves it.
- `app.templ`: the page; `icon.go`: the precached icon.
- `own_worker_test.go`: the served worker and its first line, the build
  module's names, the page announcing the worker.

Before caching pages or the framework's modules in a worker of your own,
read `docs/serviceworker.md` (Your own worker): a cached page can hold a
signed-in visitor's data and survive a deploy. After editing, regenerate:
`go run ./cmd/templstack generate examples/own_worker`.
