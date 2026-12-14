# Design

## Context

Pages are complete HTML documents rendered by `ui.Page`. The runtime's
`start(root, table)` binds a subtree and returns its signal registry. All
expression JavaScript of the program is in one module, so a page reached by
navigation needs no new script.

Decided by the user (reviewed): the Navigation API with the History API as
the fallback (2026-12-12), and decision 1, links followed in place without
an attribute. The other decisions were taken without the user
**(unreviewed)**.

## Goals / Non-Goals

**Goals:** navigation that never breaks a link: every failure path ends in a
normal document load. The modern Navigation API where the browser offers it,
the History API elsewhere, with the same behavior.

**Non-Goals:** keeping signals across pages, morphing, streaming, prefetch by
visibility. Topcoat sends signal values with a navigation and gets frames
back; that belongs with page reruns and shards.

## Decisions

### 1. Every link to a page of the application, as SvelteKit (reviewed)

Decided by the user, replacing an opt-in attribute (`data-templstack-link`, as
Topcoat's `link` component renders `data-topcoat-link`). Like SvelteKit,
links to the application's pages are followed in place with nothing written
on the link.

The browser knows the pages from a list the generator produces. The
generated route handler registers the tree's page patterns with
`ui.RegisterPages`, and the framework serves them as the module
`/_templstack/pages.js`: `export default ["/", "/about", "/posts/{}"]`, literal
segments and `{}` for one parameter segment, or `export default null` when
the program registered none. A same-origin link whose path matches a pattern
is followed in place; any other link is a normal load (downloads, other
handlers on the same host, unknown paths, whose not-found page is reached by
a normal load). A parameter segment matches any non-empty segment, so a path
the server answers with its not-found page, such as a non-numeric value for
an integer parameter, is still swapped in place: it is a page of the
application.

Registration happens at program start, from a package initializer of the
generated route file, so a program that links a route package but never calls
`Handler()` still serves its list.

A program without a list has no in-place navigation; a program without
generated routes calls `ui.RegisterPages` itself. An earlier rule tried every
same-origin link in such a program; a review found that a destination that
is not a page was requested twice (once in place, once as a document), so
the rule was dropped.

Proof of origin: a fetched destination is swapped in place only when the
response proves it was rendered by this application and by the same build.
Every page the framework renders answers with `X-Templstack-Page: BUILD`, the
framework's script element carries `data-templstack-build="BUILD"`, and the
runtime requires equality. A response without the header (another handler,
an uploaded file that copies the head) or with another value (a deploy)
loads as a document. BUILD is 24 hexadecimal characters of a hash over the
runtime modules, the expression module and the page list (each taken by its
content hash); nothing that changes when the same binary restarts goes in. It
follows a late registration. The header is written only when a render
succeeded, whatever the status (200, 404 through `ui.NotFound`, or the error
page's 404 or 500, or a page the application renders itself), on `GET` and
`HEAD`, and nothing but rendered pages carries it; a plain answer never does.

`noscript` regions are removed from a fetched page before it is parsed: a
`noscript` in the head with non-head content would otherwise break parsing
of the head or trigger its requests. `<base target>` counts for links
without their own target. Until the list has loaded, links load as
documents; a failed load is reported once and links keep loading as
documents.

Excluding: `data-templstack-reload` on the link or any ancestor, with any value,
means a normal load. It has no `off` value, so content placed as data cannot
undo an author's exclusion. `data-templstack-preload` keeps the nearest-ancestor
rule below. Always a normal
load: `rel` containing `external`, `target` other than `_self`, `download`,
modifier keys or a non-primary button, another origin or scheme, a change of
fragment only. Navigations not started by a link stay with the browser.

Fetching ahead is off by default. The nearest `data-templstack-preload` decides:
`hover` fetches on hover after a short delay and on touch start; `off` turns
it off below. Only links that would be followed in place are fetched ahead.

### 2. Replace the body, do not morph

The response is parsed with `DOMParser`. The title is copied, the
attributes of `html` are copied (except `data-ts-` attributes and the
runtime's own mark: bindings on `html` are not supported, because the element
stays across navigations), and the current `body` element is replaced by the
new one, so listeners and bindings on the old body go with it. Then the new
body is started under a fresh owner; the old page's owner is released, and
with it every binding of the old page. Elements in the head other than the title are left alone; a
destination whose head differs from the current one triggers a normal load
instead, because the document cannot be made right in place. The server
decides this (decision 5), not the browser. Scripts inside the new body do not run (the browser does not
execute parsed-then-inserted scripts); pages get their behavior from
bindings.

### 3. Two drivers, one core

The user asked for the Navigation API with the History API as the fallback.
The runtime uses the Navigation API when the browser offers interception
(`window.navigation` exists and `NavigateEvent` has `intercept`), and the
History API otherwise. Which driver runs is decided once at start.

Both drivers share one core: the decision which link is handled
(`shouldHandle`), the fetch (`X-Templstack-Navigate: 1`, `credentials:
"same-origin"`, abortable), the head comparison, the page swap of decision 2,
prefetch with its cache, the page list, and the release of the old page's
owner. The link decision of decision 1 is the same under both. Every failure
still ends in a normal document load of the destination.

`browser/navigate.js` keeps `install(document, startPage)` and the pure
helpers; the core and the two drivers are separate modules beside it.

#### Facts about the Navigation API

From MDN (https://developer.mozilla.org/en-US/docs/Web/API/Navigation_API,
page modified 2026-01-14) and its compatibility data, read 2026-12-12:

- Status: Baseline 2026, newly available; standard track, not experimental.
- Support of `Navigation`: Chrome and Edge 102 (May 2022), Firefox 147
  (2026-01-13), Safari and Safari on iOS 26.2 (2025-12-12). `intercept()`,
  `canIntercept` and `scroll()`: Chrome 105 (earlier names `transitionWhile`
  and `canTransition` in 102 to 107), Firefox 147, Safari 26.2.
  `sourceElement`: Chrome 135, Firefox 147, Safari 26.2. `hashChange`,
  `downloadRequest`, `formData`, `signal`, `navigationType`: Chrome 102,
  Firefox 147, Safari 26.2. `NavigationHistoryEntry`: Chrome 102, Firefox
  147, Safari 26.2. The `precommitHandler` option: Chrome 141, Firefox 147,
  not in Safari.
- The `navigate` event fires for every navigation of the window: link
  clicks, form submissions, `location` changes, back and forward. It does not
  fire on the first load of a document.
- `canIntercept` is false where a navigation cannot become same-document,
  for example to another origin; `hashChange` is true for a fragment-only
  navigation; `downloadRequest` is the file name when the navigation is a
  download, otherwise null; `formData` is non-null for a `POST` form
  submission; `signal` aborts when the navigation is superseded or
  cancelled.
- `intercept({handler, focusReset, scroll})` turns the navigation into a
  same-document one. `handler` runs after the current entry and URL changed.
  `scroll: "after-transition"` (default) lets the browser scroll to the
  fragment or restore the position on back and forward after the handler's
  promise settles; `focusReset: "after-transition"` (default) focuses the
  first `autofocus` element or the body. A rejected handler fires
  `navigateerror`.
- Each entry is a `NavigationHistoryEntry` with a `key`, a `url` and state
  (`getState()`); `navigation.currentEntry` is the entry shown.

#### Navigation API driver

One `navigate` listener. It intercepts when `canIntercept` is true,
`hashChange` is false, `downloadRequest` and `formData` are null, and either
the navigation was started by a link that passes `shouldHandle` (decision 1), or it is a
back or forward between entries this document created. Everything else,
reloads included, is left to the browser. The link is the event's
`sourceElement` where the browser provides it (Chrome 135 and later); in
other browsers it is the click the runtime remembered just before the event.

Where `intercept` takes a `precommitHandler` (Chrome 141, Firefox 147), the
fetch runs there, before the address changes; a failure cancels the
navigation and loads the destination as a document. Without it (Safari 26.2)
the fetch runs in `handler`, after the address changed, and a failure
reloads the page, which is then the destination. Traversals (back and
forward) cannot be cancelled in any browser, so a traversal always commits
first and its fetch runs after the address changed.

The fetch uses the event's `signal`, so a superseded navigation is aborted by
the browser. After the swap the browser restores the scroll position, scrolls
to a fragment and resets focus, with the default options of `intercept`. A
navigation to the URL already shown arrives from the browser as a `replace`,
so the runtime does nothing extra for it.

#### History API driver

The existing implementation: listeners delegated on the document (`click`,
`pointerover`, `focusin`) and `popstate` on the window. Every entry carries a
key in its state (`{templstack: {key, scroll}}`); scroll positions are kept by key
and written into the entry while it is the current one. A navigation to the
URL already shown replaces the entry instead of pushing one. `popstate` loads
the entry's URL in place and restores the stored position; within the page on
screen (fragment entries) it only scrolls. An `AbortController` per
navigation lets a newer navigation cancel the older one.

### 4. Tests

Pure helpers and each driver are tested in `node --test`, the Navigation API
driver against a fake `navigation` object that dispatches `navigate` events.
Everything that needs a real document (parsing, history, scroll, focus) is
covered by the browser test in Chrome, run twice: once with the Navigation
API and once with the API hidden from the page, so the History API driver
runs. Both runs check that a value stored on `window` before the click
is still there afterwards: proof that no document load happened.

### 5. The head comparison is the server's (decided after the eighth review)

The browser used to compare the live head with the fetched one. A tag
manager's inserted script or an extension's styles, present before the runtime
starts, made every navigation a document load. The server now computes a
digest of the head it rendered, covering everything in the head except
`title`, `meta`, `link` elements that are not stylesheets, and the per-render
attributes of the framework's script element, and writes it on that element as
`data-templstack-head`. The browser shows a fetched page in place only when its own
page's digest and the fetched page's are both present and equal, and
otherwise loads the document; it never inspects the head, so code and
extensions that change the live head cannot change the outcome.

Redirects are never shown in place: the runtime fetches pages with
`redirect: "manual"`, so a destination that answers with any redirect loads as a
document, with or without a hover first.

A fetched-ahead destination that redirected is remembered as loading as a
document for the lifetime of fetched-ahead pages, so a hover followed by a
click costs one request by the runtime and the document load.

## Risks / Trade-offs

- [Reference to pushState taken early] Under the History driver, an entry
  pushed through a reference to `pushState` taken before the framework loaded
  is unknown to it and loads as a document when reached by back or forward. →
  Known limit.

- [Mounted under a path prefix] An application mounted under a path prefix
  (served at `/app/` by a reverse proxy or `http.StripPrefix`) has no
  in-place navigation: the page list holds the application's own paths, which
  do not match the prefixed links. → Mount at the root, or accept document
  loads.

- [Pages whose own headers matter] A page whose response headers matter, such
  as a different content security policy or a download, is not suited to
  in-place navigation: the swap keeps the current document's headers. →
  Exclude such links with `data-templstack-reload`.
- [Path served by another handler] A path that matches a page pattern but is
  served by another handler is requested twice: once to try it in place,
  then as a document after the missing `X-Templstack-Page`. → Keep such paths
  outside page patterns, or exclude the links.

- [Lost state] Signals reset on navigation. → Same as a normal load.
- [Per-request data in the head] Inline script or style text in the head that
  differs per request makes pages load as documents, since the digest sees
  it. → Put per-request data in the body.
- [Head differences] A page whose head differs, such as one with its own
  stylesheet or inline style, causes a full load. → Correct, only slower.
- [Focus] With the Navigation API the browser resets focus; with the History
  API focus moves to the body. No announcement for screen readers yet. →
  Later.
- [Two drivers] Two code paths for one behavior. → Shared core, and the
  browser test runs the same steps through both drivers.
- [Browsers between versions] Chrome 102 to 104 has `navigation` without
  `intercept`. → Detection checks for `intercept`, so those get the History
  API driver.
