# Two route trees on two listeners

One program serves two route trees: the site (`web`) on `-addr`, and a LAN
listener (`lan`) on `-lan` that serves one page, `/p/{token}`, and the
procedure it calls. Each tree's `Handler()` serves only its own tree: the
site's page, procedure, page list and expressions answer 404 on the LAN
listener, and the other way round.

```sh
scripts/capped.sh go run ./examples/listeners
```

Open <http://127.0.0.1:8080> and <http://127.0.0.1:8081/p/demo>. Try:

- the LAN page's button calls `share.open`, a procedure of `features/share`,
  outside both trees: `lan/attach.go` attaches the package with
  `//templstack:attach`, so it belongs to `lan`. Delete the directive and
  generate again: the call answers 404 and the program logs the name at the
  first request.
- the site's link to `/p/demo` loads as a document and gets the site's 404.
- both listeners are plain HTTP, so `main.go` wraps each with `ui.Hosts`: a
  request for any other `Host` gets 403, also on `127.0.0.1`, which a page
  of another site can reach through the visitor's browser under a name that
  resolves there (DNS rebinding). Give the names or addresses browsers use
  with `-site-host` and `-lan-host`.
- cookies ignore the port: start a session on the site, then open the LAN
  page on the same host name (`localhost` for both): it says "A session is
  here.". Use one host name per listener (`docs/listeners.md`, "Plain HTTP
  listeners and host names").

Guides: `docs/trees.md` ("Attaching packages outside the tree", "What a
handler serves"), `docs/listeners.md`, `docs/security.md`.
