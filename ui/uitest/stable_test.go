package uitest

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data"
	"github.com/yspoof/templstack/ui/uitest/internal/hidden"
)

// nonced serves h with a random nonce per request, named by a
// Content-Security-Policy header, as an application with nonces does.
func nonced(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce := rand.Text()
		w.Header().Set("Content-Security-Policy", "script-src 'nonce-"+nonce+"'")
		h.ServeHTTP(w, r.WithContext(templ.WithNonce(r.Context(), nonce)))
	})
}

// Two answers of the same handler to the same request by the same visitor
// read alike, for every kind of answer, though each render has its own
// token, nonce, session token and flash expiry.
func TestStableAlike(t *testing.T) {
	withPageData(t)
	for name, ask := range map[string]func(c *Client) *Answer{
		"page":         func(c *Client) *Answer { return c.Get("/") },
		"error page":   func(c *Client) *Answer { return c.Get("/nothing/here") },
		"plain error":  func(c *Client) *Answer { return c.Do(httptest.NewRequest(http.MethodGet, "/nothing/here", nil)) },
		"navigation":   func(c *Client) *Answer { return c.Navigate("/steps") },
		"resource":     func(c *Client) *Answer { return c.Resource(data.Posts, 1) },
		"stream":       func(c *Client) *Answer { return c.Stream(fixture.Ticks, 2) },
		"shard":        func(c *Client) *Answer { return c.Refresh(c.Get("/").Shard(fixture.Outer, 1)) },
		"204 redirect": func(c *Client) *Answer { return c.Call(fixture.SignOut) },
		"view": func(c *Client) *Answer {
			return c.ViewNavigate(c.Get("/data/guarded/login"), "/data", Read(data.Posts, 1))
		},
		"page data":     func(c *Client) *Answer { return c.PageData("/data", Read(data.Posts, 1)) },
		"session":       func(*Client) *Answer { return New(t, fixture.App()).Call(fixture.SignIn, "ada", "secret") },
		"flash":         func(*Client) *Answer { return New(t, fixture.App()).Submit("/signup", fixture.SignUp, signUpValues) },
		"nonced page":   func(*Client) *Answer { return New(t, nonced(fixture.App())).Get("/") },
		"nonced errors": func(*Client) *Answer { return New(t, nonced(fixture.App())).Get("/nothing") },
	} {
		c := New(t, fixture.App())
		first, second := ask(c), ask(c)
		if first.Stable() != second.Stable() {
			t.Errorf("%s: two answers differ:\n%s\n----\n%s", name, first.Stable(), second.Stable())
		}
		if first.Header.Get("Date") != "" {
			t.Errorf("%s: the recorder added Date", name)
		}
		if token := link.ReadToken(first.Header, first.Body); token != "" && (!strings.Contains(first.Stable(), "TOKEN") || strings.Contains(first.Stable(), token)) {
			t.Errorf("%s: the token %s is not replaced", name, token)
		}
	}
	signedIn := New(t, fixture.App()).Call(fixture.SignIn, "ada", "secret").Stable()
	flashed := New(t, fixture.App()).Submit("/signup", fixture.SignUp, signUpValues).Stable()
	page := New(t, nonced(fixture.App())).Get("/").Stable()
	for _, want := range []struct{ text, holds string }{
		{signedIn, "Set-Cookie: __Host-session=⟦SESSION⟧; Path=/"},
		{flashed, "Set-Cookie: __Host-flash=success%3ASaved|⟦FLASHSEAL⟧; Path=/"},
		{page, "Content-Security-Policy: script-src 'nonce-⟦NONCE⟧'\n"},
		{page, ` nonce="⟦NONCE⟧" data-templstack-token="⟦TOKEN⟧"`},
	} {
		if !strings.Contains(want.text, want.holds) {
			t.Errorf("lacks %q:\n%.1500s", want.holds, want.text)
		}
	}
}

// signUpValues sign up a new name: a 303 with a flash.
var signUpValues = url.Values{"Name": {"zed"}, "Age": {"42"}}

// Security: a page its guard refuses and a path that names no page answer
// alike, as an error page and as the plain answer.
func TestStableRefusedAsUnknown(t *testing.T) {
	c := New(t, hidden.Handler())
	for _, ask := range []func(path string) *Answer{
		c.Get,
		func(path string) *Answer { return c.Do(httptest.NewRequest(http.MethodGet, path, nil)) },
	} {
		refused, unknown := ask("/admin/posts/123"), ask("/admin/posts/123/x")
		if refused.Status != http.StatusNotFound || refused.Stable() != unknown.Stable() {
			t.Errorf("refused:\n%s\nunknown:\n%s", refused.Stable(), unknown.Stable())
		}
	}
}

// flip returns s with the byte at i changed.
func flip(s string, i int) string {
	b := []byte(s)
	b[i] ^= 1
	return string(b)
}

// Every difference between two answers but the framework's own values is
// seen: a byte of a marker comment or of a data-ts- value beside the token,
// a marker of another token, a header, its values' order, the status, the
// body's length, an application's cookie.
func TestStableSeesDifferences(t *testing.T) {
	c := New(t, fixture.App())
	page := c.Get("/")
	token := link.ReadToken(page.Header, page.Body)
	marker := strings.Index(page.Body, "<!--ts# "+token+" ") + len("<!--ts# "+token+" ")
	attribute := strings.Index(page.Body, `="`+token+` `) + len(`="`+token+` `)
	if marker < 50 || attribute < 50 {
		t.Fatalf("no marker or attribute with the token: %d %d", marker, attribute)
	}
	with := func(change func(a *Answer)) *Answer {
		a := *page
		a.Header = page.Header.Clone()
		change(&a)
		return &a
	}
	vary := func(values ...string) *Answer { return with(func(a *Answer) { a.Header["Vary"] = values }) }
	cookie := func(value string) *Answer {
		return with(func(a *Answer) { a.Header.Add("Set-Cookie", "user="+value+"; Path=/") })
	}
	for name, pair := range map[string][2]*Answer{
		"a byte of a marker comment":     {page, with(func(a *Answer) { a.Body = flip(a.Body, marker) })},
		"a byte of a data-ts- value":     {page, with(func(a *Answer) { a.Body = flip(a.Body, attribute) })},
		"a marker of another token":      {page, with(func(a *Answer) { a.Body = flip(a.Body, marker-2) })},
		"a byte of a header":             {page, with(func(a *Answer) { a.Header.Set("X-Templstack-Page", flip(a.Header.Get("X-Templstack-Page"), 0)) })},
		"a header more":                  {page, with(func(a *Answer) { a.Header.Set("X-Other", "1") })},
		"the order of a header's values": {vary("Accept", "X-Templstack-Navigate"), vary("X-Templstack-Navigate", "Accept")},
		"the status":                     {page, with(func(a *Answer) { a.Status = http.StatusNotFound })},
		"the body's length":              {page, with(func(a *Answer) { a.Body += " " })},
		"an application's cookie":        {cookie("a"), cookie("b")},
	} {
		if pair[0].Stable() == pair[1].Stable() {
			t.Errorf("%s: not seen", name)
		}
	}
}

// The flash cookie's expiry and tag read as FLASHSEAL; its kind and text
// stay.
func TestStableFlash(t *testing.T) {
	a := New(t, fixture.App()).Submit("/signup", fixture.SignUp, signUpValues)
	line := a.Header.Get("Set-Cookie")
	with := func(from, to string) *Answer {
		b := *a
		b.Header = a.Header.Clone()
		b.Header.Set("Set-Cookie", strings.Replace(line, from, to, 1))
		return &b
	}
	if later := with("|1", "|2"); later.Stable() != a.Stable() {
		t.Errorf("another expiry:\n%s\n%s", later.Stable(), a.Stable())
	}
	if other := with("Saved", "Saves"); other.Stable() == a.Stable() {
		t.Error("another text: not seen")
	}
}

// A token-shaped string in visitor data stays: in an answer without a
// token and in a page beside its token, a marker of it too.
func TestStableVisitorToken(t *testing.T) {
	c := New(t, fixture.App())
	visitor := rand.Text()
	if got := c.Call(fixture.Greet, visitor).Stable(); !strings.Contains(got, visitor) || strings.Contains(got, "TOKEN") {
		t.Errorf("a call's answer: %s", got)
	}
	page := c.Get("/")
	page.Body = strings.Replace(page.Body, "<body>", "<body><!--ts# "+visitor+" fixture.list 0.9 []-->"+visitor, 1)
	if got := page.Stable(); strings.Count(got, visitor) != 2 || !strings.Contains(got, "TOKEN") {
		t.Errorf("a page: %.400s", got)
	}
}

// Each render of a call's answer that carries several has its own token:
// TOKEN1, TOKEN2 in order of first appearance.
func TestStableSeveralTokens(t *testing.T) {
	c := New(t, fixture.App())
	one := c.Showing(c.Get("/").Shard(fixture.List, 1)).Call(fixture.Add, "milk")
	if got := one.Stable(); !strings.Contains(got, `"token":"⟦TOKEN⟧"`) || strings.Contains(got, link.ReadToken(one.Rendered(c.Get("/").Shard(fixture.List, 1)).Header, "")) {
		t.Errorf("one render: %s", got)
	}
	a, b := rand.Text(), rand.Text()
	entry := func(token string) string {
		return `{"name":"x","instance":"0.1","html":"<!--ts# ` + token + ` x 0.1 []--><!--/ts# ` + token + `-->","token":"` + token + `","digest":"d"}`
	}
	two := &Answer{Status: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: `{"shards":[` + entry(b) + `,` + entry(a) + `]}`, t: t}
	want := "200\nContent-Type: application/json\n\n" + `{"shards":[` + entry("⟦TOKEN1⟧") + `,` + entry("⟦TOKEN2⟧") + `]}`
	if got := two.Stable(); got != want {
		t.Errorf("two renders:\n%s\nwant\n%s", got, want)
	}
}

// gzipped compresses every answer of h, as an application's middleware
// does, with its compressed length.
func gzipped(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		var buf bytes.Buffer
		z := gzip.NewWriter(&buf)
		_, _ = z.Write(rec.Body.Bytes())
		_ = z.Close()
		for name, values := range rec.Header() {
			w.Header()[name] = values
		}
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
		w.WriteHeader(rec.Code)
		_, _ = w.Write(buf.Bytes())
	})
}

// A gzip body is compared decoded, its Content-Length the decoded length;
// one that does not decode fails the test; another encoding stays bytes.
func TestStableGzip(t *testing.T) {
	raw := New(t, fixture.App()).Get("/")
	plain := raw.Stable()
	c := New(t, gzipped(fixture.App()))
	first, second := c.Get("/"), c.Get("/")
	if first.Stable() != second.Stable() {
		t.Errorf("two answers differ")
	}
	lines := "Content-Encoding: gzip\nContent-Length: " + strconv.Itoa(len(raw.Body)) + "\n"
	if got := strings.Replace(first.Stable(), lines, "", 1); got != plain {
		t.Errorf("decoded:\n%.600s\nwant\n%.600s", got, plain)
	}
	if other := c.Get("/steps"); other.Stable() == first.Stable() {
		t.Error("another page alike")
	}
	mustFail(t, func(ft testing.TB) {
		(&Answer{Status: 200, Header: http.Header{"Content-Encoding": {"gzip"}}, Body: "not gzip", t: ft, method: http.MethodGet}).Stable()
	}, "uitest.Stable", "does not decode")
	br := &Answer{Status: 200, Header: http.Header{"Content-Encoding": {"br"}}, Body: "\x8b\x00", t: t, method: http.MethodGet}
	if got := br.Stable(); got != "200\nContent-Encoding: br\n\n\x8b\x00" {
		t.Errorf("br: %q", got)
	}
}

// A derived answer reads as its own: Item and Carried with the headers of
// the answer they come from and their item's JSON, Rendered with a shard's
// own headers.
func TestStableDerived(t *testing.T) {
	withPageData(t)
	c := New(t, fixture.App())
	if x, y := c.PageData("/data", Read(data.Posts, 1)).Item(0), c.PageData("/data", Read(data.Posts, 1)).Item(0); x.Stable() != y.Stable() || !strings.HasPrefix(x.Stable(), "200\nCache-Control: ") || strings.HasSuffix(x.Stable(), "\n\n") {
		t.Errorf("Item:\n%s\n%s", x.Stable(), y.Stable())
	}
	ride := func() *Answer {
		return c.ShowingResources(Shown(fixture.Posts, 2)).Call(fixture.Ride, "posts").Carried(fixture.Posts, 2)
	}
	if x, y := ride(), ride(); x.Stable() != y.Stable() || strings.HasSuffix(x.Stable(), "\n\n") {
		t.Errorf("Carried:\n%s\n%s", x.Stable(), y.Stable())
	}
	list := c.Get("/").Shard(fixture.List, 1)
	r := c.Showing(list).Call(fixture.Add, "tea").Rendered(list)
	if got := r.Stable(); !strings.Contains(got, "\nX-Templstack-Token: ⟦TOKEN⟧\n") || !strings.Contains(got, "<li>tea</li>") {
		t.Errorf("Rendered: %s", got)
	}
}
