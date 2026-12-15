package uitest

import (
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// sendEach sends one request of each kind through c, whose handler is s,
// and returns what s saw of each, by kind.
func sendEach(t *testing.T, c *Client, s *spy) map[string]string {
	t.Helper()
	seen := map[string]string{}
	record := func(kind string) { seen[kind] = describe(s.last()) }
	page := c.Get("/")
	record("Get")
	c.Navigate("/")
	record("Navigate")
	c.Call(fixture.Greet, "Ada")
	record("Call")
	c.Submit("/signup", fixture.SignUp, url.Values{"Name": {"linus"}, "Age": {"42"}})
	record("Submit")
	c.Submit("/signup", fixture.SignUp, url.Values{"Name": {"linus"}, "Age": {"42"}}, InPlace())
	record("SubmitInPlace")
	c.Refresh(page.Shard(fixture.Results, 1))
	record("Refresh")
	c.Stream(fixture.Broken)
	record("Stream")
	return seen
}

// describe returns the method, URL, Host, TLS and headers of r, but its
// cookies, one header a line in key order.
func describe(r *http.Request) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s host=%s tls=%t\n", r.Method, r.URL, r.Host, r.TLS != nil)
	for _, key := range slices.Sorted(maps.Keys(r.Header)) {
		if key == "Cookie" {
			continue
		}
		fmt.Fprintf(&b, "%s: %s\n", key, strings.Join(r.Header[key], ", "))
	}
	return b.String()
}

// The headers of the HTTPS client's requests, per kind: NewPlain must not
// change them.
var httpsGolden = map[string]string{
	"Get": "GET https://localhost/ host=localhost tls=true\n" +
		"Sec-Fetch-Site: none\n",
	"Navigate": "GET https://localhost/ host=localhost tls=true\n" +
		"Sec-Fetch-Site: same-origin\nX-Templstack-Navigate: 1\n",
	"Call": "POST https://localhost/_templstack/call/fixture.greet host=localhost tls=true\n" +
		"Content-Type: application/json\nOrigin: https://localhost\nSec-Fetch-Site: same-origin\nX-Templstack-Request: 1\n",
	"Submit": "POST https://localhost/signup?_form=fixture.signUp host=localhost tls=true\n" +
		"Content-Type: application/x-www-form-urlencoded\nOrigin: https://localhost\nSec-Fetch-Site: same-origin\n",
	"SubmitInPlace": "POST https://localhost/signup?_form=fixture.signUp host=localhost tls=true\n" +
		"Content-Type: application/x-www-form-urlencoded\nOrigin: https://localhost\nSec-Fetch-Site: same-origin\nX-Templstack-Request: 1\n",
	"Refresh": "POST https://localhost/_templstack/shard/fixture.results host=localhost tls=true\n" +
		"Content-Type: application/json\nOrigin: https://localhost\nSec-Fetch-Site: same-origin\nX-Templstack-Request: 1\n",
	"Stream": "POST https://localhost/_templstack/stream/fixture.broken host=localhost tls=true\n" +
		"Content-Type: application/json\nOrigin: https://localhost\nSec-Fetch-Site: same-origin\nX-Templstack-Request: 1\n",
}

// TestHTTPSHeadersUnchanged: the HTTPS client sends what it always sent.
func TestHTTPSHeadersUnchanged(t *testing.T) {
	s := newSpy()
	for kind, got := range sendEach(t, New(t, s), s) {
		if want := httpsGolden[kind]; got != want {
			t.Errorf("%s:\n%s\nwant:\n%s", kind, got, want)
		}
	}
}
