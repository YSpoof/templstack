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
- both listeners are plain HTTP, so `main.go` wraps the site with
  `ui.Hosts` and the LAN listener with `ui.PlainHTTP`: a request for any
  other `Host` gets 403, also on `127.0.0.1`, which a page of another site
  can reach through the visitor's browser under a name that resolves there
  (DNS rebinding). Give the names or addresses browsers use with
  `-site-host` and `-lan-host`.
- `ui.PlainHTTP` declares the LAN listener plain HTTP in production: bind
  the machine's LAN address, as `-lan 192.168.1.5:8081 -lan-host
  192.168.1.5:8081`, open the LAN page from another machine, press "Start a
  session" and reload: it says "A session is here.", read by the resource
  `lan.sessionState`, so the browser renders that line as the server does.
  Its cookie is `session`
  without `Secure`; behind `ui.Hosts` it would be `__Host-session` with
  `Secure`, which a browser drops on `http://` to a LAN address. Use it only
  on a network you trust (`docs/securitymiddleware.md`).
- cookies ignore the port: with `TEMPLSTACK_DEV=1`, start a session on the
  site, then open the LAN page on the same host name (`localhost` for
  both): it says "A session is here.". Use one host name per listener
  (`docs/listeners.md`, "Plain HTTP listeners and host names").

Guides: `docs/trees.md` ("Attaching packages outside the tree", "What a
handler serves"), `docs/listeners.md`, `docs/securitymiddleware.md`.

After editing, regenerate: `go run ./cmd/templstack generate
examples/listeners/web examples/listeners/lan`.
