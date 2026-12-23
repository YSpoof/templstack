# Listeners and host names

Two route trees on two listeners, and what a plain HTTP listener needs. What
each handler serves, and how each mistake fails, is in `docs/trees.md`; the
author's rules are in `docs/securitymiddleware.md`, "Route trees and listeners".

## Two handlers, two listeners

Each tree's `Handler()` goes on its own `http.Server`, wrapped with `ui.Hosts`
or `ui.PlainHTTP` when it speaks plain HTTP (`examples/listeners`: the site on
`-addr`, a LAN listener on `-lan`). Use one host name per listener, as below.

## Plain HTTP listeners and host names

Wrap every handler served over plain HTTP with `ui.Hosts(h, "host:port")`
[`ui/hosts.go`], a listener on a loopback address too: a page of another site
under a name of its own that resolves to the listener's address (DNS
rebinding) is same-origin to that name, so the cross-origin protection lets it
call, and a server on `127.0.0.1` that the visitor's own browser reaches, as a
desktop application's local server, is the classic target
(`examples/listeners` wraps both of its listeners). `ui.Hosts` answers 403,
before anything runs and without a cookie, to any `Host` not listed
(`TestHosts`): ASCII case is ignored, the port is compared as sent,
`lan.example.` is not `lan.example`, a request without `Host` is refused, and
`X-Forwarded-Host` is never read. Behind a proxy that rewrites `Host`, check
the host on the proxy. Entries are checked when wrapping, panicking on a
scheme, path, user, query, wildcard, trailing dot, IPv6 zone, an address not
in canonical form, or a name outside ASCII (list the punycode form)
(`TestHostsEntriesChecked`).

When a list cannot say the rule, hosts known only at run time or a rule that
changes after setup, `ui.HostsFunc(h, allow)` and `ui.PlainHTTPFunc(h, allow)`
ask the application's function instead [`ui/hosts.go`]. `allow` gets the
`Host` header as sent, only A to Z lowered: with its port, a trailing dot,
brackets. True lets the request through as `ui.Hosts` does, false answers its
403, and a request without `Host` is refused without a call (`TestHostsFunc`).
It runs on every request, from many goroutines. Compare the whole host, never
a prefix or a part (`strings.HasPrefix(host, "192.168.")` admits
`192.168.1.5.evil.example:8081`); to admit any address, parse it with
`netip.ParseAddrPort`: a rebinding page always has a name
(`TestHostsFuncAddressRule`). A rule that lets any host through:
`docs/securitymiddleware.md`, "Route trees and listeners". Where an outer handler
already checks the host, `func(string) bool { return true }` only tells the
framework that it is checked and silences the plain-HTTP warning; pass the
application's own rule to `HostsFunc` instead, so the host is checked once.

```go
var lanHost atomic.Value // the console's host:port, stored once it is known
lanHandler := ui.HostsFunc(lan.Handler(), func(host string) bool {
	return host == lanHost.Load()
})

// Any address of the network, no name.
anyAddress := func(host string) bool {
	_, err := netip.ParseAddrPort(host)
	return err == nil
}
```

`ui.Hosts` or `ui.PlainHTTP`:

- `ui.Hosts` for a handler the browser reaches over HTTPS (also through a
  proxy that ends TLS) or only on `localhost`: its cookies keep `__Host-` and
  `Secure`.
- `ui.PlainHTTP(h, "host:port")` [`ui/hosts.go`] for a handler served over
  plain HTTP in production on purpose, as a console on a LAN or a VPN. It
  checks hosts as `ui.Hosts` does, and a request without TLS that it lets
  through gets the framework's cookies under their plain names without
  `Secure`, so cookies, sessions and flashes work there
  (`TestPlainHTTPInTheBrowser`). Everything travels in clear: use it only
  on a network you trust (`docs/securitymiddleware.md`). In development mode it is
  `ui.Hosts`. The form is decided where the request first enters the
  framework; stacked directly, the inner wrapper decides.

A browser sends no port for its scheme's default one: `http://lan.example/`
gives `Host: lan.example`, so list it without a port; `lan.example:80` matches
only a browser that sends the port, as for HTTPS on port 80. `ui.Hosts` does
not know the listener's scheme, so it accepts such an entry
(`TestHosts`: "default port written in the entry").

Without it, outside development mode, the first plain HTTP request that DNS
rebinding may have sent logs once `ui: Handler() serves plain HTTP to ADDRESS
for host "HOST" without ui.Hosts; wrap it with ui.Hosts(h, "host:port") against
DNS rebinding`: one from an address that is not a loopback one, or one from a
loopback address whose `Host` is a name other than `localhost` (a name below
`.localhost`, or a loopback address literal), the signature of a foreign name
resolving to `127.0.0.1`. A proxy on the same machine that rewrites `Host` to
`localhost` logs nothing; one that passes the public name on logs once, which
`ui.Hosts(h, "example.com")` with the names it forwards silences
(`TestPlainUnguarded`, `TestPlainHTTPReported`).

Cookies ignore the port: every listener of one host name, also two
`localhost` ports in development mode, receives and may overwrite the others'
cookies and sessions (`TestTreeSessionAcrossPortsInTheBrowser`). A flash
(`ui.Flash`) travels the same way: a flash set by one tree's handler is read
by another tree's handler only through its `flash` cookie, so on another host
name it never arrives, and on the same host name it does, since the trees of
one program share the key that seals it (`docs/sessions.md`, "Flash
messages"; `TestFlashAcrossTreesOnlyThroughTheCookie`). Give each listener its own host
name. The stay answer of a form names in `X-Templstack-Refresh` only shards
its handler serves (`TestStayRefreshNamesOfOtherTreesDropped`), and another
tree's form is refused at its lookup, before the stay, the flash and the
content type (`TestOtherTreesFormBeforeFlashAndStay`). On plain HTTP
outside `localhost` a browser stores no framework cookie behind `ui.Hosts`
(they are `Secure` with `__Host-`), only the plain ones of `ui.PlainHTTP`, and
no service worker registers there (`TestPlainHTTPListener`,
`TestPlainHTTPInTheBrowser`, `browser/test/workerRegister.test.mjs`).

The build value (`docs/navigation.md`) is one value for every handler of the
program and hashes every tree's files with the program's digest. When the
executable cannot be read, the value covers files only, and a visitor of one
tree could confirm a guess of another tree's page list or expressions; a
program of two or more trees then logs a warning once
(`ui/tree_test.go`: `TestTreeWarnUnhashed`). Run where the executable can be
read.
