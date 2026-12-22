package uitest

import (
	"crypto/rand"
	"encoding/json/v2"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture/data"
)

// built returns an answer of no request with status 200, the header's
// pairs and body.
func built(t *testing.T, body string, pairs ...string) *Answer {
	h := http.Header{}
	for i := 0; i < len(pairs); i += 2 {
		h.Add(pairs[i], pairs[i+1])
	}
	return &Answer{Status: http.StatusOK, Header: h, Body: body, t: t}
}

// shortNonce serves the fixture with the nonce nonce.
func shortNonce(nonce string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fixture.App().ServeHTTP(w, r.WithContext(templ.WithNonce(r.Context(), nonce)))
	})
}

// A value of the application's that has not the framework's shape is left
// as sent, so a difference in it shows: a raw session or flash cookie, a
// token header, a short nonce. Framework-shaped ones are replaced.
func TestStableApplicationValues(t *testing.T) {
	for name, pair := range map[string][2]*Answer{
		"a raw session cookie": {
			built(t, "count 1", "Set-Cookie", "session=1; Path=/"),
			built(t, "count 2", "Set-Cookie", "session=2; Path=/"),
		},
		"a raw flash cookie": {
			built(t, "count 11|22", "Set-Cookie", "flash=a|11|22; Path=/"),
			built(t, "count 33|44", "Set-Cookie", "flash=a|33|44; Path=/"),
		},
		"a token header": {
			built(t, "<p>7</p>", "X-Templstack-Token", "7"),
			built(t, "<p>8</p>", "X-Templstack-Token", "8"),
		},
		"a short nonce": {New(t, shortNonce("zq")).Get("/"), New(t, shortNonce("zw")).Get("/")},
	} {
		if pair[0].Stable() == pair[1].Stable() {
			t.Errorf("%s: alike:\n%.300s", name, pair[0].Stable())
		}
	}
	x, y := rand.Text(), rand.Text()
	if a, b := built(t, "<p>"+x+"</p>", "X-Templstack-Token", x), built(t, "<p>"+y+"</p>", "X-Templstack-Token", y); a.Stable() != b.Stable() || !strings.Contains(a.Stable(), "<p>⟦TOKEN⟧</p>") {
		t.Errorf("a framework token: %q %q", a.Stable(), b.Stable())
	}
	long := strings.Repeat("n", 16)
	if a, b := New(t, shortNonce(long+"a")).Get("/"), New(t, shortNonce(long+"b")).Get("/"); a.Stable() != b.Stable() || !strings.Contains(a.Stable(), `nonce="⟦NONCE⟧"`) {
		t.Errorf("a nonce of 17 characters:\n%.2000s", a.Stable())
	}
}

// Two answers give the same text only when they are equal but for the
// replaced values: a line break in a header value, a colon in a header
// name, a placeholder's word or bracket in an answer.
func TestStableOneToOne(t *testing.T) {
	token := rand.Text()
	for name, pair := range map[string][2]*Answer{
		"a line break in a value": {built(t, "", "X", "a\nY: b"), built(t, "", "X", "a", "Y", "b")},
		"a colon in a name":       {built(t, "", "A: b", "c"), built(t, "", "A", "b: c")},
		"a backslash":             {built(t, "", "X", `a\nY: b`), built(t, "", "X", "a\nY: b")},
		"a placeholder's word": {
			built(t, token+" x", "X-Templstack-Token", token),
			built(t, "TOKEN x", "X-Templstack-Token", rand.Text()),
		},
		"a placeholder's bracket": {
			built(t, token, "X-Templstack-Token", token),
			built(t, "⟦TOKEN⟧", "X-Templstack-Token", rand.Text()),
		},
	} {
		if pair[0].Stable() == pair[1].Stable() {
			t.Errorf("%s: alike: %q", name, pair[0].Stable())
		}
	}
}

// The upload token and expiry of a direct upload's hook answers read as
// UPLOAD and EXPIRES, a second later too; another member shows.
func TestStableUploadHooks(t *testing.T) {
	fixture.ResetDirect("http://127.0.0.1:1")
	synctest.Test(t, func(t *testing.T) {
		c := New(t, fixture.App())
		file := map[string]any{"field": "Cover", "name": "a.png", "type": "image/png", "size": 3}
		begin := func() *Answer { return c.DirectHook("/signup", fixture.Direct, "begin", file) }
		first := begin()
		time.Sleep(2 * time.Second)
		second := begin()
		if first.Body == second.Body || first.Stable() != second.Stable() || !strings.Contains(first.Stable(), `"token":"⟦UPLOAD⟧"`) {
			t.Errorf("begin:\n%s\n%s", first.Stable(), second.Stable())
		}
		var begun struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal([]byte(first.Body), &begun); err != nil {
			t.Fatal(err)
		}
		done := func() *Answer {
			return c.DirectHook("/signup", fixture.Direct, "complete", map[string]any{"token": begun.Token, "tags": []string{"e1"}})
		}
		one := done()
		time.Sleep(2 * time.Second)
		two := done()
		if one.Status != http.StatusOK || one.Body == two.Body || one.Stable() != two.Stable() || !strings.Contains(one.Stable(), `"expires":⟦EXPIRES⟧`) || !strings.Contains(one.Stable(), `"stored":"⟦UPLOAD⟧"`) {
			t.Errorf("complete:\n%s\n%s", one.Stable(), two.Stable())
		}
		other := *one
		other.Body = strings.Replace(one.Body, `"expires"`, `"expired"`, 1)
		if other.Stable() == one.Stable() {
			t.Error("another member's name: alike")
		}
	})
}

// An application's own JSON keeps its expires member, also at an address
// that names _upload: only a hook's answer, which holds a token of the
// framework's shape, has it replaced; a path that merely contains the
// word is no query; and a number longer than a time in seconds stays.
func TestStableUploadHooksOnly(t *testing.T) {
	answer := func(target, body string) string {
		return (&Answer{Status: http.StatusOK, Header: http.Header{}, Body: body, t: t, method: http.MethodPost, target: target}).Stable()
	}
	for _, target := range []string{"/api/x?_upload=1", "/api/x&_upload=1", "/api/x"} {
		if answer(target, `{"expires":1}`) == answer(target, `{"expires":999}`) {
			t.Errorf("%s: an application's expires: alike", target)
		}
	}
	token := "ts1.QUJD." + strings.Repeat("A", 43)
	if !link.Shaped("upload", token) {
		t.Skip("the upload token's shape changed: write one here")
	}
	hook := func(expires string) string {
		return answer("/signup?_upload=begin", `{"stored":"`+token+`","expires":`+expires+`}`)
	}
	if hook("1700000001") != hook("1700000002") || !strings.Contains(hook("1700000001"), `"expires":⟦EXPIRES⟧`) {
		t.Errorf("a hook's answer: %s", hook("1700000001"))
	}
	if hook("1700000000001") == hook("1700000000002") {
		t.Error("a number of 13 digits: alike")
	}
}

// lengths sets each answer's Content-Length, as a server does.
func lengths(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := newBuffered(w)
		h.ServeHTTP(rec, r)
		rec.flush()
	})
}

// Item and Carried leave out the Content-Length of the answer they come
// from: the length of all its items.
func TestStableDerivedLength(t *testing.T) {
	withPageData(t)
	c := New(t, lengths(fixture.App()))
	one := c.PageData("/data", Read(data.Posts, 1))
	two := c.PageData("/data", Read(data.Posts, 1), Read(data.Posts, 2))
	if one.Header.Get("Content-Length") == "" || one.Item(0).Stable() != two.Item(0).Stable() || strings.Contains(one.Item(0).Stable(), "Content-Length") {
		t.Errorf("Item:\n%s\n%s", one.Item(0).Stable(), two.Item(0).Stable())
	}
}

// buffered holds an answer until flush writes it with its length.
type buffered struct {
	w      http.ResponseWriter
	status int
	body   []byte
}

func newBuffered(w http.ResponseWriter) *buffered { return &buffered{w: w, status: http.StatusOK} }

func (b *buffered) Header() http.Header         { return b.w.Header() }
func (b *buffered) WriteHeader(status int)      { b.status = status }
func (b *buffered) Write(p []byte) (int, error) { b.body = append(b.body, p...); return len(p), nil }

func (b *buffered) flush() {
	b.w.Header().Set("Content-Length", strconv.Itoa(len(b.body)))
	b.w.WriteHeader(b.status)
	_, _ = b.w.Write(b.body)
}
