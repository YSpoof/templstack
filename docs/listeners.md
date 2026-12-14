# Listeners and host names

Two route trees on two listeners, and what a plain HTTP listener needs. What
each handler serves, and how each mistake fails, is in `docs/trees.md`; the
author's rules are in `docs/security.md`, "Route trees and listeners".

## Two handlers, two listeners

Each tree's `Handler()` goes on its own `http.Server`, wrapped with `ui.Hosts`
when it speaks plain HTTP (`examples/listeners`: the site on `-addr`, a LAN
listener on `-lan`). Use one host name per listener, as below.

## Plain HTTP listeners and host names

Wrap every handler served over plain HTTP with `ui.Hosts(h, "host:port")`
[`ui/hosts.go`], a listener on a loopback address too: a page of another site
under a name of its own that resolves to the listener's address (DNS
rebinding) is same-origin to that name, so the cross-origin protection lets it
call, and a server on `127.0.0.1` that the visitor's own browser reaches, as a
desktop application's local server, is the classic target
(`examples/listeners` wraps both of its listeners). `ui.Hosts` answers 403, before anything
runs and without a cookie, to any `Host` not listed (`TestHosts`): ASCII case
is ignored, the port is compared as sent, `lan.example.` is not
`lan.example`, a request without `Host` is refused, and `X-Forwarded-Host` is
never read. Behind a proxy that rewrites `Host`, check the host on the proxy.
Entries are checked when wrapping, panicking on a scheme, path, user, query,
wildcard, trailing dot, IPv6 zone, an address not in canonical form, or a name
outside ASCII (list the punycode form) (`TestHostsEntriesChecked`).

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
name it never arrives, and on the same host name it does
(`TestFlashAcrossTreesOnlyThroughTheCookie`). Give each listener its own host
name. The stay answer of a form names in `X-Templstack-Refresh` only shards
its handler serves (`TestStayRefreshNamesOfOtherTreesDropped`), and another
tree's form is refused at its lookup, before the stay, the flash and the
content type (`TestOtherTreesFormBeforeFlashAndStay`). On plain HTTP
outside `localhost`, the framework's `Secure` and `__Host-` cookies are not
stored by the browser, and no service worker registers there
(`TestPlainHTTPListener`, `browser/test/workerRegister.test.mjs`).

The build value (`docs/navigation.md`) is one value for every handler of the
program and hashes every tree's files with the program's digest. When the
executable cannot be read, the value covers files only, and a visitor of one
tree could confirm a guess of another tree's page list or expressions; a
program of two or more trees then logs a warning once
(`ui/tree_test.go`: `TestTreeWarnUnhashed`). Run where the executable can be
read.
