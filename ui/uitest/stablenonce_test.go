package uitest

import (
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data"
	"github.com/yspoof/templstack/ui/uitest/internal/hidden"
)

// The headers a policy's nonce is read from.
const (
	policyHeader     = "Content-Security-Policy"
	reportOnlyHeader = "Content-Security-Policy-Report-Only"
)

// An application that names a fresh nonce in the policy of every answer
// gets equal texts for equal answers without a page too.
func TestStableNonceWithoutPage(t *testing.T) {
	do := func(method, path string) *Answer {
		return New(t, nonced(fixture.App())).Do(httptest.NewRequest(method, path, nil))
	}
	for name, ask := range map[string]func() *Answer{
		"plain 404": func() *Answer { return do(http.MethodGet, "/nothing/here") },
		"HEAD":      func() *Answer { return do(http.MethodHead, "/nothing/here") },
		"redirect": func() *Answer {
			return New(t, nonced(fixture.App())).Submit("/signup", fixture.SignUp, signUpValues)
		},
		"JSON": func() *Answer { return New(t, nonced(fixture.App())).Resource(data.Posts, 1) },
	} {
		first, second := ask(), ask()
		if strings.Contains(first.Body, "<script") || first.Header.Get(policyHeader) == second.Header.Get(policyHeader) {
			t.Fatalf("%s: a page, or one nonce for both", name)
		}
		if first.Stable() != second.Stable() || !strings.Contains(first.Stable(), policyHeader+": script-src 'nonce-⟦NONCE⟧'\n") {
			t.Errorf("%s: two answers differ:\n%s\n----\n%s", name, first.Stable(), second.Stable())
		}
	}
}

// The nonce a policy and the script element share is one value.
func TestStableNonceOfPage(t *testing.T) {
	a := New(t, nonced(fixture.App())).Get("/")
	got := a.Stable()
	for _, want := range []string{policyHeader + ": script-src 'nonce-⟦NONCE⟧'\n", ` nonce="⟦NONCE⟧" data-templstack-token="⟦TOKEN⟧"`} {
		if !strings.Contains(got, want) {
			t.Errorf("lacks %q:\n%.1500s", want, got)
		}
	}
	if strings.Contains(got, "⟦NONCE1⟧") {
		t.Error("one nonce numbered")
	}
}

// Every nonce source of a policy is read as a browser reads it: in either
// header, any directive, any case of the keyword, between ASCII whitespace.
func TestStableNoncePolicies(t *testing.T) {
	x, y := rand.Text(), rand.Text()
	for name, c := range map[string]struct{ header, policy, want string }{
		"report only":      {reportOnlyHeader, "script-src 'nonce-" + x + "'", "script-src 'nonce-⟦NONCE⟧'"},
		"two nonces":       {policyHeader, "style-src 'nonce-" + y + "'; script-src 'self' 'nonce-" + x + "'", "style-src 'nonce-⟦NONCE1⟧'; script-src 'self' 'nonce-⟦NONCE2⟧'"},
		"one nonce twice":  {policyHeader, "style-src 'nonce-" + x + "';script-src 'nonce-" + x + "'", "style-src 'nonce-⟦NONCE⟧';script-src 'nonce-⟦NONCE⟧'"},
		"upper case":       {policyHeader, "script-src 'NONCE-" + x + "'", "script-src 'NONCE-⟦NONCE⟧'"},
		"tabs":             {policyHeader, "\tscript-src\t'nonce-" + x + "'\t;", "\tscript-src\t'nonce-⟦NONCE⟧'\t;"},
		"a policy list":    {policyHeader, "default-src 'self', script-src 'nonce-" + x + "', img-src *", "default-src 'self', script-src 'nonce-⟦NONCE⟧', img-src *"},
		"beside the short": {policyHeader, "script-src 'nonce-abc' 'nonce-" + x + "'", "script-src 'nonce-abc' 'nonce-⟦NONCE⟧'"},
	} {
		a := built(t, "<style nonce=\""+x+"\">", c.header, c.policy)
		if got := a.Stable(); !strings.HasPrefix(got, "200\n"+c.header+": "+c.want+"\n\n") || strings.Contains(got, x) {
			t.Errorf("%s: %q", name, got)
		}
	}
	both := func(nonce string) string {
		h := http.Header{policyHeader: {"img-src *", "script-src 'nonce-" + nonce + "'"}, reportOnlyHeader: {"script-src 'nonce-" + nonce + "'"}}
		return (&Answer{Status: http.StatusOK, Header: h, t: t}).Stable()
	}
	if both(x) != both(y) || strings.Count(both(x), "⟦NONCE⟧") != 2 {
		t.Errorf("both headers, a second value: %q", both(x))
	}
}

// Only a whole nonce source of a policy header, of a nonce's shape, is
// read; anything else, and any other difference, shows.
func TestStableNonceSeen(t *testing.T) {
	x, y := rand.Text(), rand.Text()
	policy := func(p string) *Answer { return built(t, "", policyHeader, p) }
	for name, pair := range map[string][2]*Answer{
		"a short nonce":            {policy("script-src 'nonce-abc'"), policy("script-src 'nonce-abd'")},
		"15 characters":            {policy("script-src 'nonce-" + x[:15] + "'"), policy("script-src 'nonce-" + y[:15] + "'")},
		"another alphabet":         {policy("script-src 'nonce-" + x + ".'"), policy("script-src 'nonce-" + y + ".'")},
		"another header":           {built(t, "", "X-Other", "'nonce-"+x+"'"), built(t, "", "X-Other", "'nonce-"+y+"'")},
		"unterminated":             {policy("script-src 'nonce-" + x), policy("script-src 'nonce-" + y)},
		"unterminated at ;":        {policy("script-src 'nonce-" + x + "; img-src '"), policy("script-src 'nonce-" + y + "; img-src '")},
		"no opening quote":         {policy("script-src nonce-" + x + "'"), policy("script-src nonce-" + y + "'")},
		"inside another source":    {policy("script-src a'nonce-" + x + "'"), policy("script-src a'nonce-" + y + "'")},
		"a hash":                   {policy("script-src 'sha256-" + x + "'"), policy("script-src 'sha256-" + y + "'")},
		"a directive's name":       {policy("'nonce-" + x + "' a"), policy("'nonce-" + y + "' a")},
		"a space that is no ASCII": {policy("script-src\u00a0'nonce-" + x + "'"), policy("script-src\u00a0'nonce-" + y + "'")},
		"another directive":        {policy("script-src 'nonce-" + x + "'; img-src a"), policy("script-src 'nonce-" + y + "'; img-src b")},
		"another nonce in the body": {
			built(t, x, policyHeader, "script-src 'nonce-"+x+"'"),
			built(t, x, policyHeader, "script-src 'nonce-"+y+"'"),
		},
		"the roles of two nonces": {
			built(t, x, policyHeader, "script-src 'nonce-"+x+"'; style-src 'nonce-"+y+"'"),
			built(t, y, policyHeader, "script-src 'nonce-"+x+"'; style-src 'nonce-"+y+"'"),
		},
	} {
		if pair[0].Stable() == pair[1].Stable() {
			t.Errorf("%s: alike: %q", name, pair[0].Stable())
		}
	}
	if got := built(t, "", policyHeader, "script-src 'nonce-"+x+"'", "X-Other", "'nonce-"+y+"'").Stable(); !strings.Contains(got, "X-Other: 'nonce-"+y+"'\n") {
		t.Errorf("another header's word beside a policy: %q", got)
	}
}

// Security: under a policy with a nonce of its own per answer, a page its
// guard refuses and a path that names no page still answer alike, as an
// error page and as the plain answer.
func TestStableRefusedAsUnknownUnderANoncePolicy(t *testing.T) {
	c := New(t, nonced(hidden.Handler()))
	for _, ask := range []func(path string) *Answer{
		c.Get,
		func(path string) *Answer { return c.Do(httptest.NewRequest(http.MethodGet, path, nil)) },
	} {
		refused, unknown := ask("/admin/posts/123"), ask("/admin/posts/123/x")
		if refused.Status != http.StatusNotFound || refused.Stable() != unknown.Stable() || !strings.Contains(refused.Stable(), "'nonce-⟦NONCE⟧'") {
			t.Errorf("refused:\n%s\nunknown:\n%s", refused.Stable(), unknown.Stable())
		}
	}
}

// A difference in the nonce's own value never shows: a nonce that is a
// constant per route reads as a random one does (docs/testing.md says to
// make it random per answer).
func TestStableConstantNonceReadsAsARandomOne(t *testing.T) {
	policy := func(nonce string) string {
		return (&Answer{Status: http.StatusNotFound, Header: http.Header{"Content-Security-Policy": {"script-src 'nonce-" + nonce + "'"}}, Body: "not found\n"}).Stable()
	}
	if policy("routeAroute0123456789") != policy("routeBroute0123456789") {
		t.Error("two constant nonces: not alike")
	}
	if policy("routeA") == policy("routeB") {
		t.Error("two short nonces: alike")
	}
}
