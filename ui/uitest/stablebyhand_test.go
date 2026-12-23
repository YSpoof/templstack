package uitest

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// byHand returns a as an application builds an answer, from the exported
// fields alone.
func byHand(a *Answer) *Answer { return &Answer{Status: a.Status, Header: a.Header, Body: a.Body} }

// An answer built by hand reads as the client's of the same status, headers
// and body: whole, with its length, a gzip body decoded.
func TestStableByHand(t *testing.T) {
	for name, h := range map[string]http.Handler{
		"token and nonce": nonced(fixture.App()),
		"length":          lengths(nonced(fixture.App())),
		"gzip":            gzipped(nonced(fixture.App())),
	} {
		c := New(t, h)
		for _, path := range []string{"/", "/nothing"} {
			a, b := c.Get(path), c.Get(path)
			if got := byHand(a).Stable(); got != a.Stable() || got != byHand(b).Stable() || !strings.Contains(got, `nonce="⟦NONCE⟧" data-templstack-token="⟦TOKEN⟧"`) {
				t.Errorf("%s: %s:\n%.900s\n----\n%.900s", name, path, got, a.Stable())
			}
			if name != "token and nonce" && !strings.Contains(byHand(a).Stable(), "\nContent-Length: ") {
				t.Errorf("%s: %s: the length is left out", name, path)
			}
		}
	}
	rec := httptest.NewRecorder()
	fixture.App().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://localhost/nothing/here", nil))
	sent := rec.Result()
	if got := (&Answer{Status: sent.StatusCode, Header: sent.Header, Body: rec.Body.String()}).Stable(); !strings.HasPrefix(got, "404\n") || !strings.HasSuffix(got, "\n\n"+rec.Body.String()) {
		t.Errorf("a recorder's: %q", got)
	}
	one, two := &Answer{Status: 200, Header: http.Header{"Content-Length": {"1"}}}, &Answer{Status: 200, Header: http.Header{"Content-Length": {"2"}}}
	if one.Stable() == two.Stable() {
		t.Error("two lengths: alike")
	}
}

// Without headers there is nothing to list or decode.
func TestStableByHandNoHeader(t *testing.T) {
	if got := (&Answer{Status: 204}).Stable(); got != "204\n\n" {
		t.Errorf("empty: %q", got)
	}
	if got := (&Answer{Status: 200, Body: "a ⟦"}).Stable(); got != "200\n\na ⟦⟦" {
		t.Errorf("a body: %q", got)
	}
}

// Without a test to fail, a gzip body that does not decode panics with the
// failure's message, one cut short too.
func TestStableByHandBadGzip(t *testing.T) {
	var whole bytes.Buffer
	z := gzip.NewWriter(&whole)
	_, _ = z.Write([]byte("body"))
	_ = z.Close()
	for _, body := range []string{"not gzip", whole.String()[:whole.Len()-3]} {
		func() {
			defer func() {
				if got := fmt.Sprint(recover()); !strings.HasPrefix(got, "uitest.Stable: the body is sent with Content-Encoding gzip and does not decode: ") {
					t.Errorf("%q: %s", body, got)
				}
			}()
			_ = (&Answer{Status: 200, Header: http.Header{"Content-Encoding": {"gzip"}}, Body: body}).Stable()
		}()
	}
}

// An answer built by hand names no request, so nothing says that it is an
// upload hook's: its token and expiry stay.
func TestStableByHandUploadHook(t *testing.T) {
	token := "ts1.QUJD." + strings.Repeat("A", 43)
	if !link.Shaped("upload", token) {
		t.Skip("the upload token's shape changed: write one here")
	}
	body := `{"stored":"` + token + `","expires":1700000001}`
	if got := (&Answer{Status: 200, Body: body}).Stable(); got != "200\n\n"+body {
		t.Errorf("%q", got)
	}
}
