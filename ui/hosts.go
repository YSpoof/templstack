package ui

import (
	"context"
	"fmt"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
)

// hostsKey is the key of the request context that marks a request that
// Hosts let through.
type hostsKey struct{}

// Hosts returns next behind an allowlist of hosts: a request whose Host
// header equals an entry, ignoring ASCII case, the port included as the
// browser sends it, reaches next; any other, one without Host too, gets
// 403 before anything runs. A page of another site under a name of its own
// that resolves to the listener's address (DNS rebinding) reaches nothing.
// Wrap every handler served over plain HTTP with it.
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
	if len(hosts) == 0 {
		panic("ui.Hosts: no host given: list the hosts the handler serves, as ui.Hosts(h, \"192.168.1.5:8081\")")
	}
	allowed := make([]string, len(hosts))
	for i, h := range hosts {
		if reason := badHost(h); reason != "" {
			panic(fmt.Sprintf("ui.Hosts: entry %q: %s", h, reason))
		}
		allowed[i] = strings.ToLower(h)
	}
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		host := strings.ToLower(r.Host)
		for _, h := range allowed {
			if host == h {
				next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), hostsKey{}, true)))
				return
			}
		}
		http.Error(rw, "403 forbidden: unknown host", http.StatusForbidden)
	})
}

// hostsChecked reports whether Hosts let the request of ctx through.
func hostsChecked(ctx context.Context) bool {
	on, _ := ctx.Value(hostsKey{}).(bool)
	return on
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
