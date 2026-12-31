package ui

import (
	"context"
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"
)

// hostsKey is the key of the request context set on a request that Hosts
// or PlainHTTP, or a Func form of them, let through. Its presence says the
// host was checked (hostsChecked); its value, a bool, says PlainHTTP or
// PlainHTTPFunc did it (plainDeclared).
type hostsKey struct{}

// Hosts returns next behind an allowlist of hosts: a request whose Host
// header equals an entry, ignoring ASCII case, the port included as the
// browser sends it, reaches next; any other, one without Host too, gets
// 403 before anything runs. A page of another site under a name of its own
// that resolves to the listener's address (DNS rebinding) reaches nothing.
// Wrap every handler served over plain HTTP with it, or with PlainHTTP.
//
// An entry is an ASCII host name (the punycode form of another name, which
// browsers send), an IPv4 address or a bracketed IPv6 address in canonical
// form, each with an optional port: "lan.example", "192.168.1.5:8081",
// "[fe80::1]:8081". A browser sends no port for the scheme's default one,
// so such an entry has none; lan.example. with a trailing dot is another
// name. X-Forwarded-Host is never read: behind a proxy that rewrites Host,
// check the host on the proxy. Hosts panics without an entry or on an
// entry of another form, naming it.
func Hosts(next http.Handler, hosts ...string) http.Handler {
	return allowHosts("ui.Hosts", false, next, hostList("ui.Hosts", hosts))
}

// PlainHTTP is Hosts for a handler the application serves over plain HTTP
// in production, as a console on a LAN or a VPN. Outside development mode
// a request without TLS that it lets through gets plain cookies: no
// __Host- prefix and no Secure, so a browser keeps them on http:// to any
// host. A request with TLS keeps both. A cookie of one form is never read
// as the other.
//
// Over plain HTTP the session's token, every cookie and every page travel
// in clear: anyone on the network path can read or replace them. Without
// __Host-, another port of the same host name, and a sibling host name of
// the same domain, can also plant these cookies. Use it only on a network
// you trust. Behind a proxy that ends TLS, r.TLS is nil: use Hosts there,
// never PlainHTTP, or the cookies lose Secure. A session started over
// plain HTTP has another id than the same token would have in the secure
// form, so a token read from the network is no session of a TLS listener.
//
// The form is decided where the request first enters the framework, so a
// handler behind Hosts that a PlainHTTP handler hands a request on to also
// gets plain cookies; stacked directly, the inner wrapper decides.
// PlainHTTP panics as Hosts does.
func PlainHTTP(next http.Handler, hosts ...string) http.Handler {
	return allowHosts("ui.PlainHTTP", true, next, hostList("ui.PlainHTTP", hosts))
}

// HostsFunc is Hosts with the application's own rule instead of a list,
// for hosts known only at run time or a rule that changes after setup.
// For each request allow gets the Host header as sent, only A to Z
// lowered: with its port, a trailing dot, brackets. true lets the request
// through as Hosts does, false answers its 403. A request without Host
// gets 403 without a call.
//
// allow runs on every request, from many goroutines at once. Compare the
// whole host, never a prefix or a part (strings.HasPrefix(host,
// "192.168.") admits 192.168.1.5.evil.example:8081); to admit any address,
// parse it with netip.ParseAddrPort: a rebinding page always has a name. A
// rule that lets any host through gives up the protection against DNS
// rebinding, and a session does not protect what is served before one
// exists (docs/securitymiddleware.md, "Route trees and listeners").
// HostsFunc panics on a nil allow.
func HostsFunc(next http.Handler, allow func(host string) bool) http.Handler {
	return allowHosts("ui.HostsFunc", false, next, allow)
}

// PlainHTTPFunc is PlainHTTP with the rule of HostsFunc instead of a list,
// and carries the warnings of PlainHTTP and the rule of HostsFunc. It
// panics on a nil allow.
func PlainHTTPFunc(next http.Handler, allow func(host string) bool) http.Handler {
	return allowHosts("ui.PlainHTTPFunc", true, next, allow)
}

// allowHosts returns next behind the rule allow, as HostsFunc describes,
// marking the requests it lets through with plain. caller names the
// function in its panic.
func allowHosts(caller string, plain bool, next http.Handler, allow func(host string) bool) http.Handler {
	if allow == nil {
		panic(caller + ": allow is nil: pass the function that says which hosts the handler serves")
	}
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.Host == "" || !allow(string(asciiLower([]byte(r.Host)))) {
			answerError(rw, r, "403 forbidden: unknown host", http.StatusForbidden)
			return
		}
		next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), hostsKey{}, plain)))
	})
}

// hostList returns the rule of the allowlist hosts, as Hosts describes.
// caller names the function in its panics.
func hostList(caller string, hosts []string) func(host string) bool {
	if len(hosts) == 0 {
		panic(caller + ": no host given: list the hosts the handler serves, as " + caller + "(h, \"192.168.1.5:8081\")")
	}
	allowed := make([]string, len(hosts))
	for i, h := range hosts {
		if reason := badHost(h); reason != "" {
			panic(fmt.Sprintf("%s: entry %q: %s", caller, h, reason))
		}
		allowed[i] = strings.ToLower(h)
	}
	return func(host string) bool { return slices.Contains(allowed, host) }
}

// hostsChecked reports whether Hosts, PlainHTTP or a Func form of them let
// the request of ctx through.
func hostsChecked(ctx context.Context) bool {
	_, on := ctx.Value(hostsKey{}).(bool)
	return on
}

// plainDeclared reports whether PlainHTTP or PlainHTTPFunc let the request
// of ctx through.
func plainDeclared(ctx context.Context) bool {
	plain, _ := ctx.Value(hostsKey{}).(bool)
	return plain
}

// badHost returns why h cannot be an entry of Hosts, or "".
func badHost(h string) string {
	host, port := h, ""
	if i := strings.LastIndexByte(h, ':'); i >= 0 && !strings.HasSuffix(h, "]") {
		host, port = h[:i], h[i+1:]
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port {
			return "not a host with an optional port, as lan.example:8081: no scheme, path or user"
		}
	}
	if inner, ok := strings.CutPrefix(host, "["); ok {
		inner, ok = strings.CutSuffix(inner, "]")
		addr, err := netip.ParseAddr(inner)
		switch {
		case !ok || err != nil || !addr.Is6() || addr.Is4In6():
			return "not a bracketed IPv6 address"
		case addr.Zone() != "":
			return "an IPv6 address with a zone, which browsers never send"
		case addr.String() != inner:
			return "not in canonical form; write [" + addr.String() + "]" + withPort(port)
		}
		return ""
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		if !addr.Is4() || addr.String() != host {
			return "not an IPv4 address in canonical form, or an IPv6 address without brackets"
		}
		return ""
	}
	return badHostName(host)
}

// withPort returns ":port", or "" without a port.
func withPort(port string) string {
	if port == "" {
		return ""
	}
	return ":" + port
}

// badHostName returns why name cannot be the host name of an entry, or "".
func badHostName(name string) string {
	switch {
	case name == "":
		return "empty host"
	case strings.HasSuffix(name, "."):
		return "a trailing dot, which a browser keeps in Host: list the name without it"
	}
	labels := strings.Split(name, ".")
	for _, label := range labels {
		if label == "" || len(label) > 63 {
			return "not a host name"
		}
		for _, c := range label {
			switch {
			case c > 0x7f:
				return "not ASCII: list the punycode form (xn--...), which browsers send"
			case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_':
			default:
				return "not a host name: letters, digits, - and _ between dots only, without scheme, path, user, query or wildcard"
			}
		}
	}
	if last := labels[len(labels)-1]; strings.Trim(last, "0123456789") == "" || strings.HasPrefix(strings.ToLower(last), "0x") {
		// A browser reads such a name as an IPv4 address (WHATWG URL).
		return "not an IPv4 address in canonical form"
	}
	return ""
}
