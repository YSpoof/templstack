# Deploying

A page remembers the build that rendered it, and every request its runtime
makes carries that build: a server of another build answers 412, and the page
reloads once (`docs/shards.md`, `docs/security.md`). The build is a hash of
the browser's files and of the executable, so:

- Every server behind one address runs the byte-identical executable. Two
  binaries built separately from the same source differ (paths without
  `-trimpath`, VCS stamps, another Go version): pages of one server would be
  refused by the other. Build once, copy the binary.
- Give every server the same `ui.Secret`, or a flash set before a redirect
  is lost when the destination lands on another server (`docs/sessions.md`,
  "Several instances"), and no other program the same secret.
- During a rollout, use session affinity, or cut over at once. With servers of
  two builds taking turns, a page meets the other build on its next request;
  a tab reloads at most twice within a minute, then its requests fail as
  `stale page` until the visitor reloads.
- A server that cannot read its executable logs a warning once; its build then
  covers the browser's files only.

Serve with an `http.Server` that has timeouts, as every example's `main.go`
does: `http.ListenAndServe` has none, so a client that sends its header a byte
at a time, or keeps idle connections open, holds a connection and a goroutine
as long as it likes.

```go
server := &http.Server{Addr: *addr, Handler: ui.Hosts(Handler(), *addr), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
log.Fatal(server.ListenAndServe())
```

`ui.Hosts` is needed when the server speaks plain HTTP, on any address, a
loopback one included: it answers 403 to a `Host` it does not list, so a page
of another site under a name that resolves to the listener's address (DNS
rebinding) reaches nothing. List the host name browsers use, with the port as
they send it. Behind a proxy that passes `Host` on, list the public name.
Behind a proxy that rewrites `Host` (to `localhost`, to an internal name),
`ui.Hosts` sees only the rewritten value: check the host on the proxy instead
(`docs/listeners.md`, Plain HTTP listeners and host names). A server that
terminates TLS itself needs no `ui.Hosts`. A handler served over plain HTTP in
production on purpose, as a LAN console, takes `ui.PlainHTTP` instead, so
its cookies work there (`docs/listeners.md`, `docs/securitymiddleware.md`).

`ReadHeaderTimeout` bounds the wait for a request's header; `IdleTimeout` how
long a kept-alive connection waits for its next request. Leave `ReadTimeout`
and `WriteTimeout` unset: they cover the whole body and the whole answer, so
they would cut a slow upload, and a handler that reads a body bounds it with
`http.MaxBytesReader` or a deadline of its own (`http.ResponseController`).
A stream has its own limits. Its body is read before its function runs, so
`ReadTimeout` does not cut it, however long it stays open
(`ui/streamtimeout_test.go`); a stream clears `WriteTimeout` when it starts
and bounds each frame's write instead, over HTTP/1.1 and HTTP/2
(`ui/streamh2_test.go`), so `WriteTimeout` cuts a stream only behind a
writer that hides deadlines (`docs/server.md`, Streams; `docs/streams.md`).

A form with a file field (`docs/formuploads.md`) reads a body of up to its
`ui.UploadLimit`, 8 MiB by default, and stores what is above 1 MiB of file
content in temporary files while its function runs. A reverse proxy in front
has its own body limit (nginx: `client_max_body_size`, 1 MiB by default) and
timeouts: raise them for the forms that take files, or the proxy answers
413 or cuts a slow upload before the application sees it. The answers the
server writes before it reads a body (403, 404, 412, 415) reach the browser
during an upload: Go closes the connection about half a second after such an
answer, which on a link with a round trip above that can reach the browser
before the answer, so the runtime shows `network` instead of reloading a
stale page or showing `status 413`.

## A small machine

What the server keeps for an open page is little, and bounded:

- A page without live content (no live shard or resource, no server event, no
  restarting stream) costs the server its requests only: it opens no
  connection (`browser/live.js`).
- A page with live content holds one connection while it is visible, closed
  while hidden (`docs/liveshards.md`, Visible pages only): its request's
  goroutine, a timer and a ticker, the names it kept and at most 64 queued
  event frames (`ui/liveserve.go`, `ui/livehub.go`). A program holds at most
  1000; one more gets `503` with `Retry-After: 60`, which pages retry slowly.
- A polled shard (`ui.Every`) holds no connection: each poll is one request,
  and none goes out while the document is hidden (`docs/shardoptions.md`).
- A session is a token in its cookie; its data lives in the application's
  store under the session's id, not in the framework (`docs/sessions.md`).

On a machine with little memory, Go's own `GOMEMLIMIT` environment variable
sets a soft limit the garbage collector works to stay under. The
`http.Server` timeouts above free the connections of slow or idle clients.
