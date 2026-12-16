# Proposal

## Why

Every document load revalidated `exprs.js` and `pages.js`: two conditional
requests answered 304 on every page a browser had seen before, while the
runtime's modules beside them came from the cache. Both files change only
with a build, so an address that names their content can be cached for a
year like the modules.

## What Changes

- `ui.Assets()` serves `runtime-HASH/exprs-X.js` and `runtime-HASH/pages-X.js`,
  X the first 24 hexadecimal digits of the SHA-256 of the file the handler
  serves, cached for a year; any other X answers 404 with `no-store`. The
  plain names keep answering, revalidated.
- A page names the two files on the runtime's script element
  (`data-templstack-exprs`, `data-templstack-pages`) and preloads those
  addresses, when the handler that serves the page serves the files; else
  the plain names, as before.
- The runtime imports a name of the exact form through the code import;
  anything else loads the plain file. A 404 reloads the page once, as a
  failed start-up module does.
- The service worker lists the two files under their content names as
  build files.

## Capabilities

### New Capabilities

### Modified Capabilities

- `page-rendering`: the runtime directory, the script element's attributes,
  the preload links.
- `browser-runtime`: loading the two files by their content names.
- `service-worker`: the build module's lists.
- `tree-isolation`: each tree's content names.

## Impact

`ui/assets.go`, `ui/render.go`, `ui/preload.go`, `ui/serviceworker.go`,
`browser/runtime.js`, `browser/bind.js`, `browser/code.js`; docs of the
paths, the worker, deploys, `ui.CodeRequest` and the slash form. Any deploy
that changes templates now changes the names a page asks for: behind a load
balancer, a deploy needs session affinity or a cut-over.
