# Service worker

The built-in service worker, with no JavaScript written: the tree's generated
`ServiceWorker` around the generated handler serves a worker that keeps the framework's
files of this build and the files the application lists in a cache, and the
runtime registers it. Pages and every other answer still come from the
server.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/service_worker
```

Try: open the developer tools, Application, Service workers: one worker,
scope `/`. Under Cache storage, `templstack-BUILD` holds `/icon`,
`/manifest` and the files below `/_templstack/`. Reload with the network tab
open: those files come from the service worker, the page from the server.
Stop the program, change the text in `app.templ`, regenerate and run it
again: the next load installs a new worker and the old cache is gone.
Remove `ServiceWorker` from `worker.go` and run it again: the next load
removes the worker and its cache.

- `worker.go`: `app`, the generated `Handler()` inside the generated `ServiceWorker`,
  with `/icon` and `/manifest` in `PublicFiles`; `main.go` serves it.
- `app.templ`: the page, with `<link rel="manifest">` in its head.
- `icon.go`, `manifest.go`: the two endpoints the worker precaches.
- `service_worker_test.go`: the page announces the worker, the worker's
  headers, the build module's lists, the listed files.

The worker under `templstack dev` is not registered (`docs/serviceworker.md`,
Development). Read `docs/serviceworker.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/service_worker`.
