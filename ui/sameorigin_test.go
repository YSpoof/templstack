package ui

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// sameOriginCases are the headers of a browser's request from each kind of
// origin, set as given ("" sets the header present but empty; a name left
// out sends none), with whether SameOrigin admits it. The request's Host is
// example.com, plain HTTP.
var sameOriginCases = []struct {
	name    string
	headers map[string]string
	want    bool
}{
	{"no headers, as a program that is no browser", nil, true},
	{"same origin", map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "http://example.com"}, true},
	{"same origin, an old browser", map[string]string{"Origin": "http://example.com"}, true},
	{"same host, another scheme, an old browser", map[string]string{"Origin": "https://example.com"}, true},
	{"typed by the visitor", map[string]string{"Sec-Fetch-Site": "none"}, true},
	{"cross-site", map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"}, false},
	{"same-site", map[string]string{"Sec-Fetch-Site": "same-site", "Origin": "http://sub.example.com"}, false},
	{"foreign origin, an old browser", map[string]string{"Origin": "https://evil.example"}, false},
	{"null origin", map[string]string{"Origin": "null"}, false},
	{"empty fetch site, foreign origin", map[string]string{"Sec-Fetch-Site": "", "Origin": "https://evil.example"}, false},
	{"empty fetch site, same origin", map[string]string{"Sec-Fetch-Site": "", "Origin": "http://example.com"}, true},
	{"trusted origin, cross-site", map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": sameOriginTrusted}, true},
	{"trusted origin, an old browser", map[string]string{"Origin": sameOriginTrusted}, true},
}

// sameOriginTrusted is the origin TestSameOrigin trusts.
const sameOriginTrusted = "https://partner.sameorigin.example"

// sameOriginRequest returns a request with method and headers, a WebSocket
// upgrade when the method is GET.
func sameOriginRequest(method string, headers map[string]string) *http.Request {
	r := httptest.NewRequest(method, "/terminal", nil)
	if method == http.MethodGet {
		r.Header.Set("Upgrade", "websocket")
		r.Header.Set("Connection", "Upgrade")
	}
	for name, value := range headers {
		r.Header[name] = []string{value}
	}
	return r
}

// Security: SameOrigin admits a WebSocket upgrade, a GET, from this origin
// or a trusted one, by Sec-Fetch-Site and Origin, and a client sending
// neither; it refuses another site's, a foreign or null Origin's. For every
// row it answers as the cross-origin check of an endpoint answers a POST
// with the same headers (refuseCrossOrigin), and alike for both methods.
func TestSameOrigin(t *testing.T) {
	if err := TrustOrigin(sameOriginTrusted); err != nil {
		t.Fatal(err)
	}
	for _, c := range sameOriginCases {
		upgrade, post := sameOriginRequest(http.MethodGet, c.headers), sameOriginRequest(http.MethodPost, c.headers)
		if got := SameOrigin(upgrade); got != c.want {
			t.Errorf("%s: upgrade %t, want %t", c.name, got, c.want)
		}
		if got := SameOrigin(post); got != c.want {
			t.Errorf("%s: POST %t, want %t", c.name, got, c.want)
		}
		if admitted := !refuseCrossOrigin(httptest.NewRecorder(), post, true); admitted != c.want {
			t.Errorf("%s: an endpoint's check of the POST admits %t, SameOrigin %t", c.name, admitted, c.want)
		}
		if upgrade.Method != http.MethodGet {
			t.Errorf("%s: the request's method became %s", c.name, upgrade.Method)
		}
	}
}
