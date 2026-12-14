package integration

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

var (
	headerNonce = regexp.MustCompile(`'nonce-([A-Za-z0-9]+)'`)
	scriptNonce = regexp.MustCompile(render.RuntimeScriptPattern + ` nonce="([A-Za-z0-9]+)"`)
)

// TestPolicy: app() sends the content security policy on every answer: a
// page, an error page, a browser file, a procedure call and a shard
// request. A page's script element carries the nonce of its policy, a new
// one on every request, and the head digest does not change with it.
func TestPolicy(t *testing.T) {
	server := httptest.NewServer(app())
	defer server.Close()

	var nonces, digests []string
	for range 2 {
		response, page := fetch(t, server, http.MethodGet, "/")
		policy := response.Header.Get("Content-Security-Policy")
		inHeader, inScript := headerNonce.FindStringSubmatch(policy), scriptNonce.FindStringSubmatch(page)
		if inHeader == nil || inScript == nil || inHeader[1] != inScript[1] {
			t.Fatalf("policy %q, script %v in:\n%s", policy, inScript, page)
		}
		for _, want := range []string{"default-src 'none'", "'strict-dynamic'", "connect-src 'self'", "style-src 'self'", "frame-ancestors 'none'"} {
			if !strings.Contains(policy, want) || strings.Contains(policy, "unsafe") {
				t.Errorf("policy %q: want %s and nothing unsafe", policy, want)
			}
		}
		nonces = append(nonces, inHeader[1])
		digests = append(digests, headDigest.FindStringSubmatch(page)[1])
	}
	if nonces[0] == nonces[1] || len(nonces[0]) < 20 {
		t.Errorf("nonces %q: want a new, unguessable one for each request", nonces)
	}
	if digests[0] != digests[1] {
		t.Errorf("head digests %q: the nonce changed the digest", digests)
	}

	for _, c := range []struct {
		method, path, body string
		status             int
	}{
		{http.MethodGet, "/nothing", "", http.StatusNotFound},
		{http.MethodGet, "/_templstack/runtime.js", "", http.StatusOK},
		{http.MethodPost, "/_templstack/call/integration.addTask", `[""]`, http.StatusOK},
		{http.MethodPost, "/_templstack/shard/integration.results", `{"instance":"1","args":[[0,"t","go"],"2"],"signals":{}}`, http.StatusOK},
	} {
		r := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
		for i := 0; i+1 < len(fromRuntime); i += 2 {
			r.Header.Set(fromRuntime[i], fromRuntime[i+1])
		}
		rec := httptest.NewRecorder()
		app().ServeHTTP(rec, r)
		if rec.Code != c.status || !headerNonce.MatchString(rec.Header().Get("Content-Security-Policy")) {
			t.Errorf("%s %s: %d, policy %q, body %q", c.method, c.path, rec.Code, rec.Header().Get("Content-Security-Policy"), rec.Body)
		}
	}
}
