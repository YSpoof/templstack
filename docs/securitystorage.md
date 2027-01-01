# Security: what the browser stores

For an application author: what a snapshot, a storage signal and the
service worker keep in the browser, who can read it, and what stays your
job. The rest of the security page is `docs/security.md`.

## Snapshots

A snapshot (`Snapshot`, `docs/reactivity.md`) stores its value in the tab's
session storage until the tab closes, readable by any script of the origin and
by anyone at the computer: never a password, a token or a secret. A restored
value is input like any other: the record is decoded strictly (build, URL,
declared types, the codec's limits) and a part that does not fit is ignored,
but what a procedure or a shard does with the value is checked on the server.

Snapshots belong to one visitor. Every page carries on the framework's script
element `data-templstack-visitor`, a tag of its visitor: the first 16
hexadecimal digits of the SHA-256 of a fixed prefix and the session's id
(itself the SHA-256 of the session's token), absent without a session. It is
not a secret and neither the token nor the id can be derived from it; it
changes with `StartSession`, `RenewSession` and `EndSession`. Each record carries the tag of
the visitor the page that stored it was of by then (a sign-in that stays, or a
renewal, changes it: `docs/visitorcheck.md`) and is restored only into a page of the same tag; a
page of another tag, shown in place or loaded as a document, drops every
record at once, so a draft typed before a sign-out never reaches the next
visitor of the tab. The tag does not mark the session read: a page answers
`Cache-Control: private, no-cache` as before. A page a shared cache may keep
(a `Cache-Control` the application set before the page's handler, holding
neither `private` nor `no-store`) carries the unknown tag `?` whatever the
session: no visitor's tag is served to others, and on that page the runtime
stores and restores nothing and keeps the records. A `Cache-Control` changed
after the render (a wrapper that rewrites the header as it is written) is not
seen: set it before the page's handler, and never render with a session
cookie a page a shared cache may keep.

An application that keeps its sessions by a cookie of its own gets no tag from
the framework: its visitors share one. Call `ui.SnapshotVisitor(ctx, id)` in
the tree's middleware (`//templstack:middleware`) with the session's id
(only a digest reaches the page; in a plain wrapper around `Handler()` it
panics, "ui.SnapshotVisitor: the context belongs to no request the framework
serves"), or keep
no per-visitor text in a `Snapshot`. The digest is unsalted and readable by
every script of the page, so the id must be bound to the session and not
guessable: a random session id that changes at each sign-in, never a user id
or an email, which a table of digests reverses.

```go
id := sessionIDFromMyCookie(r) // random, new at each sign-in
ui.SnapshotVisitor(r.Context(), id)
```

In development mode a page that declares a `Snapshot` for a request with
cookies but no session of `ui.StartSession` and no call of
`ui.SnapshotVisitor` is reported once in the log, naming `ui.SnapshotVisitor`.

The tag follows the session's cookie, not the application's store: a session
ended only in the store (it expired, "sign out everywhere") leaves the cookie
and so the tag as they were. A guard that finds the session's id unknown calls
`ui.EndSession(ctx)`, which deletes the cookie and changes the tag, or
`ui.SnapshotVisitor(ctx, "")` for a cookie of the application's own.

The tag also decides whether a page may still act: a procedure, a form in place
or an upload of a page whose tag is not the signed-in visitor's is refused
(`docs/visitorcheck.md`). An application that renews its sessions therefore gives
`ui.SnapshotVisitor` a random value made at sign-in and kept across the renewal,
not the session's id.

Never bind a password field to a snapshot: the generator does not refuse it,
and the value would sit in the tab's storage.

A restored value is set as any change: an effect that saves a draft
(autosave) sends it again after a restore, under the account of the page it
was restored into, which the tag makes the same visitor's.

## Storage signals

A storage signal (`LocalStorage`, `SessionStorage`, `docs/storedstate.md`) keeps
its value in the browser's storage, readable and writable by any script of the
origin, an injected one included, and by anyone at the computer: never a
password, a token or a secret, and personal data only where it may stay on the
computer (`SessionStorage` ends with the tab; scripts read it all the same). The
visitor controls the value: wherever the server receives it (a shard or
procedure argument) it is input, decoded into the declared type within the
codec's limits, and the application checks the rest (known ids, counts, never a
price). Storage belongs to the browser profile, not to the account: clear at
sign-out what should not stay.

A `Broadcast` signal is in no storage, but it is no more private: any script of
the origin, in any tab, reads what the tabs send each other and can send a
value of its own. Never put a secret in one. A value received from another tab
is checked against the signal's type, as a stored one is, and is dropped when it
does not fit; what it says is still input. A forged message can also pin a
value, so that later sets have no effect, until the open tabs close. Tabs open
under two accounts share it: the origin decides, not the session. Signing out
does not clear it: while a tab that holds it stays open, the next account in this
browser gets the value. Set it back to its initial value in the handler that
signs out; a sign-out by a plain link or form cannot. A `Memory` signal stays in
its own tab, but there it too outlives a sign-out shown in place, until the
document loads again: clear it the same way.

A `Leader` signal is a convenience, not a guard: any script of the origin can
take the lock it rests on, or steal it, and where the browser has no Web Locks
(plain HTTP outside `localhost`) every tab leads. Never let it decide what a
visitor may do or that something happens once: the server checks that.

## Service worker

`docs/serviceworker.md` [`ui/serviceworker.go`, `browser/workerCache.js`,
`browser/workerRemove.js`, `browser/workerRegister.js`].

- Off unless the application wraps its handler with the tree's `ServiceWorker`
  (`ui.ServiceWorker` without route trees).
- Nothing private in a cache by default: the built-in worker caches only the
  framework's files of the build and the paths of `PublicFiles`, fetches
  those without cookies and past the HTTP cache (`no-store`: a revalidation
  could hand over a body stored with cookies), and refuses a listed path answered as a page, a
  redirect, `no-store`, `private` or `Vary` naming `Cookie` or
  `Authorization`. Pages, `POST` answers, the runtime's requests (calls,
  shard renders, streams, page fetches and prefetches), range requests and
  other origins never meet its cache. A worker of your own decides for
  itself: caching pages keeps a signed-in visitor's pages in the browser.
- The framework's files go into the cache with their Subresource Integrity
  value, and the runtime's modules are served from it only to pages of the
  worker's build, so a deploy never mixes builds in one page.
- A worker controls every path of the host (scheme, name and port), other
  applications behind the same domain included, until it is replaced. It is
  served only by the framework, at the one path
  `/_templstack/serviceWorker.js`, with `Service-Worker-Allowed: /`, so
  content cannot plant one. Removing the wrapper and deploying replaces it
  with a worker that deletes the site's caches and unregisters, at each
  visitor's next page load; `Clear-Site-Data: "cache", "storage"` is the last
  resort. The removing worker deletes all of the origin's Cache Storage:
  also caches of page scripts, other workers or other applications on the
  same host, and in development those of other projects on the same
  `localhost` port; not IndexedDB, local or session storage, or cookies.
- Content security policy: registration is checked against `worker-src`,
  which falls back to `script-src`. Under the policy of `examples/csp/`
  (`script-src 'nonce-N' 'strict-dynamic'`, `default-src 'none'`, also sent
  with the worker) headless Chrome registers and runs the worker: a
  registration is a script request no parser made, which `'strict-dynamic'`
  admits; `worker-src 'none'` blocks it, and the runtime reports it once in
  the console (`TestServiceWorkerUnderNoncePolicy`,
  `browser/e2e/serviceworker_e2e_test.go`). Firefox and Safari were not tested:
  add `worker-src 'self'` to say it explicitly. A policy sent with the
  worker's answer applies inside it; its fetches need `connect-src 'self'`.
