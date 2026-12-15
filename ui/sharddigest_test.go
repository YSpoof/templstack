package ui

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/internal/link"
)

// The shards of the tests of the digest: the rows the list shows, a
// script with the request's nonce, and a redirect when redirectRows is set.
var (
	digestRows  atomic.Value // string
	digestRedir atomic.Bool
	digestRuns  atomic.Int64
	digestList  = NewShard0("uiDigestTest.list", func() templ.Component {
		digestRuns.Add(1)
		if digestRedir.Load() {
			return Redirect("/elsewhere")
		}
		rows, _ := digestRows.Load().(string)
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, err := io.WriteString(w, `<ul data-ts-x="`+render.From(ctx).Token()+` list">`+rows+`</ul>`)
			return err
		})
	}, Every(5*time.Second))
	digestScript = NewShard0("uiDigestTest.script", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			nonce := templ.GetNonce(ctx)
			_, err := io.WriteString(w, `<p>script</p><script nonce="`+nonce+`">go()</script>`)
			return err
		})
	})
)

// withRows makes uiDigestTest.list show rows for the rest of the test.
func withRows(t *testing.T, rows string) {
	t.Helper()
	old, _ := digestRows.Load().(string)
	digestRows.Store(rows)
	t.Cleanup(func() { digestRows.Store(old) })
}

// withChain serves shard name behind middleware for the rest of the test.
func withChain(t *testing.T, name string, middleware ...func(http.Handler) http.Handler) {
	t.Helper()
	guards.Lock()
	defer guards.Unlock()
	it := item{shardEndpoint.key, name}
	old := guards.items[it]
	guards.items[it] = &origin{chain: &link.Middleware{Package: "test " + name, Own: middleware}}
	t.Cleanup(func() {
		guards.Lock()
		defer guards.Unlock()
		guards.items[it] = old
	})
}

// withDigest sets the request's digest.
func withDigest(digest string) func(r *http.Request) {
	return func(r *http.Request) { r.Header.Set(digestHeader, digest) }
}

// withNonce sets the request's nonce, as a CSP middleware does.
func withNonce(nonce string) func(r *http.Request) {
	return func(r *http.Request) { *r = *r.WithContext(templ.WithNonce(r.Context(), nonce)) }
}

var digestForm = regexp.MustCompile(`^[A-Za-z0-9_-]{22}$`)

// Scenario "Same rows, new token": two renders with their own tokens have
// one digest, of the 22-character form.
func TestDigestSameRowsNewToken(t *testing.T) {
	withRows(t, "<li>a</li>")
	one := postShard("uiDigestTest.list", emptyShardBody, nil)
	two := postShard("uiDigestTest.list", emptyShardBody, nil)
	if one.Code != http.StatusOK || two.Code != http.StatusOK {
		t.Fatalf("%d %d", one.Code, two.Code)
	}
	if a, b := one.Header().Get(tokenHeader), two.Header().Get(tokenHeader); a == "" || a == b {
		t.Fatalf("tokens %q %q", a, b)
	}
	d := one.Header().Get(digestHeader)
	if !digestForm.MatchString(d) || two.Header().Get(digestHeader) != d {
		t.Errorf("digests %q %q", d, two.Header().Get(digestHeader))
	}
}

// Scenario "Script with a per-request nonce", and a one-character nonce that
// also stands in the text: the attribute is replaced, never the text.
func TestDigestNonce(t *testing.T) {
	one := postShard("uiDigestTest.script", emptyShardBody, withNonce("nonceOne"))
	two := postShard("uiDigestTest.script", emptyShardBody, withNonce("nonceTwo"))
	if d := one.Header().Get(digestHeader); d == "" || two.Header().Get(digestHeader) != d {
		t.Errorf("per-request nonce: digests %q %q", d, two.Header().Get(digestHeader))
	}
	const token = "TOKENTOKENTOKENTOKENTOKEN2"
	a := answerDigest([]byte(`<p>a</p><script nonce="a">go()</script>`), token, "a")
	b := answerDigest([]byte(`<p></p><script nonce="a">go()</script>`), token, "a")
	if a == b {
		t.Error("a one-character nonce made two contents equal")
	}
	if answerDigest([]byte(`<p>x</p><script nonce="&lt;">`), "", "<") != answerDigest([]byte(`<p>x</p><script nonce="">`), "", "") {
		t.Error("an escaped nonce is not normalized")
	}
}

// Scenario "Render without a token": the digest is of the content as sent.
func TestDigestWithoutToken(t *testing.T) {
	withTokens(t, false)
	withRows(t, "<li>a</li>")
	rw := postShard("uiDigestTest.list", emptyShardBody, nil)
	sum := sha256.Sum256(rw.Body.Bytes())
	if want := base64.RawURLEncoding.EncodeToString(sum[:16]); rw.Header().Get(digestHeader) != want {
		t.Errorf("digest %q, want %q of %s", rw.Header().Get(digestHeader), want, rw.Body)
	}
}

// The digests of browser/testdata/shards.json: the server's function gives
// each, of the form the runtime accepts.
func TestDigestSharedTable(t *testing.T) {
	data, err := os.ReadFile("../browser/testdata/shards.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Digests []struct {
			HTML   string `json:"html"`
			Token  string `json:"token"`
			Nonce  string `json:"nonce"`
			Digest string `json:"digest"`
		} `json:"digests"`
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	if len(table.Digests) < 3 {
		t.Fatalf("%d digests", len(table.Digests))
	}
	for _, row := range table.Digests {
		if got := answerDigest([]byte(row.HTML), row.Token, row.Nonce); got != row.Digest || !digestForm.MatchString(got) {
			t.Errorf("%s: %s, want %s", row.HTML, got, row.Digest)
		}
	}
}

// Scenarios "Poll of an idle list" and "Changed rows", with the middleware
// and the render run for the 204.
func TestUnchangedAnswer(t *testing.T) {
	var mwRuns atomic.Int64
	withChain(t, "uiDigestTest.list", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			mwRuns.Add(1)
			next.ServeHTTP(rw, r)
		})
	})
	withRows(t, "<li>a</li>")
	first := postShard("uiDigestTest.list", emptyShardBody, nil)
	digest := first.Header().Get(digestHeader)
	mw, runs := mwRuns.Load(), digestRuns.Load()
	idle := postShard("uiDigestTest.list", emptyShardBody, withDigest(digest))
	if idle.Code != http.StatusNoContent || idle.Body.Len() != 0 {
		t.Fatalf("idle: %d %q", idle.Code, idle.Body)
	}
	h := idle.Header()
	if h.Get(digestHeader) != digest || h.Get("Cache-Control") != "no-store" || h.Get(tokenHeader) != "" || h.Get("Content-Type") != "" {
		t.Errorf("idle header %v", h)
	}
	if mwRuns.Load() != mw+1 || digestRuns.Load() != runs+1 {
		t.Errorf("middleware ran %d, render %d times for the 204", mwRuns.Load()-mw, digestRuns.Load()-runs)
	}
	withRows(t, "<li>a</li><li>b</li>")
	changed := postShard("uiDigestTest.list", emptyShardBody, withDigest(digest))
	if changed.Code != http.StatusOK || !strings.Contains(changed.Body.String(), "<li>b</li>") {
		t.Fatalf("changed: %d %s", changed.Code, changed.Body)
	}
	if d := changed.Header().Get(digestHeader); d == digest || !digestForm.MatchString(d) {
		t.Errorf("changed digest %q", d)
	}
}

// A digest of another form, or another digest, gets the full answer.
func TestUnchangedOtherForm(t *testing.T) {
	withRows(t, "<li>a</li>")
	digest := postShard("uiDigestTest.list", emptyShardBody, nil).Header().Get(digestHeader)
	for _, sent := range []string{digest + "=", digest[:21], " " + digest, strings.ToUpper(digest[:1]) + strings.ToLower(digest[1:]) + "x", "", "AAAAAAAAAAAAAAAAAAAAAA"} {
		rw := postShard("uiDigestTest.list", emptyShardBody, withDigest(sent))
		if rw.Code != http.StatusOK || rw.Body.Len() == 0 {
			t.Errorf("digest %q: %d", sent, rw.Code)
		}
	}
}

// Scenario "Redirect wins".
func TestUnchangedRedirectWins(t *testing.T) {
	withRows(t, "<li>a</li>")
	digest := postShard("uiDigestTest.list", emptyShardBody, nil).Header().Get(digestHeader)
	digestRedir.Store(true)
	t.Cleanup(func() { digestRedir.Store(false) })
	rw := postShard("uiDigestTest.list", emptyShardBody, withDigest(digest))
	if rw.Code != http.StatusNoContent || rw.Header().Get(redirectHeader) != "/elsewhere" || rw.Header().Get(digestHeader) != "" {
		t.Errorf("%d %v", rw.Code, rw.Header())
	}
}

// The poll header comes with a 204 too.
func TestUnchangedPollHeader(t *testing.T) {
	withAsks(t, 2*time.Second)
	digest := postShard("uiPollTest.jobs", emptyShardBody, nil).Header().Get(digestHeader)
	rw := postShard("uiPollTest.jobs", emptyShardBody, withDigest(digest))
	if rw.Code != http.StatusNoContent || rw.Header().Get(pollHeader) != "2000" {
		t.Errorf("%d %v", rw.Code, rw.Header())
	}
}

// The shard of the test below: a button whose handler captures a scoped
// signal, whose value the markup does not show.
var digestButton = NewShard0("uiDigestTest.button", func() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		n := rx.State(ctx, 0)
		_, _ = io.WriteString(w, `<button`)
		if err := templruntime.RenderAttributes(ctx, w, w, "button", ref.OnRef(ctx, "click", "0000000a.0", func() {}, n)); err != nil {
			return err
		}
		_, err := io.WriteString(w, `>+</button>`)
		return err
	})
})

// Scenario "Changed value only in the table": two answers with equal markup
// whose signal tables differ have different digests.
func TestDigestChangedValueOnlyInTable(t *testing.T) {
	withTokens(t, true)
	answer := func(n string) (markup, digest string) {
		rw := postShard("uiDigestTest.button", `{"instance":"1","args":[],"signals":{"1:0":["i","`+n+`"]}}`, nil)
		body := rw.Body.String()
		token := rw.Header().Get("X-Templstack-Token")
		at := strings.Index(body, "<!--ts= ")
		if rw.Code != http.StatusOK || at < 0 {
			t.Fatalf("%d %s", rw.Code, body)
		}
		return strings.ReplaceAll(body[:at], token, ""), rw.Header().Get(digestHeader)
	}
	zeroMarkup, zero := answer("0")
	fiveMarkup, five := answer("5")
	if zeroMarkup != fiveMarkup {
		t.Fatalf("the markup differs: %s and %s", zeroMarkup, fiveMarkup)
	}
	if zero == five {
		t.Error("equal digests for different tables")
	}
	if _, again := answer("0"); again != zero {
		t.Error("the digest of one answer changed")
	}
}

// An answer that ends with a signal table answers 204 when nothing changed:
// the table's token is removed with the markers', and equal renders give
// equal tables.
func TestDigestUnchangedWithTable(t *testing.T) {
	withTokens(t, true)
	const body = `{"instance":"1","args":[],"signals":{"1:0":["i","3"]}}`
	first := postShard("uiDigestTest.button", body, nil)
	digest := first.Header().Get(digestHeader)
	if first.Code != http.StatusOK || !strings.Contains(first.Body.String(), "<!--ts= ") {
		t.Fatalf("%d %s", first.Code, first.Body)
	}
	if again := postShard("uiDigestTest.button", body, withDigest(digest)); again.Code != http.StatusNoContent || again.Body.Len() != 0 {
		t.Errorf("unchanged: %d %q, want 204", again.Code, again.Body)
	}
}

// digestCounter counts its renders in a signal no marker captures; its
// markup never changes.
var digestCounter = NewShard0("uiDigestTest.counter", func() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		n := rx.State(ctx, 0)
		n.Set(n.Get() + 1)
		_, err := io.WriteString(w, "<p>same</p>")
		return err
	})
})

// Requirement "The digest leaves out held shard state" (fix-shard-state-travels):
// state no marker captures travels in the answer's table, but the digest
// covers the markup and the captured entries only, so an advancing counter
// no marker reads keeps the answer unchanged: a 204, after which the
// browser sends its own value again and the server goes on from it.
func TestDigestLeavesOutHeldState(t *testing.T) {
	withTokens(t, false)
	counter := func(n string, edit func(*http.Request)) *httptest.ResponseRecorder {
		return postShard("uiDigestTest.counter", `{"instance":"1","args":[],"signals":{"1:0":["i","`+n+`"]}}`, edit)
	}
	one, two := counter("1", nil), counter("2", nil)
	if !strings.HasSuffix(one.Body.String(), `["1:0","i","2"]]}-->`) || !strings.HasSuffix(two.Body.String(), `["1:0","i","3"]]}-->`) {
		t.Fatalf("held entries %q %q", one.Body, two.Body)
	}
	digest := one.Header().Get(digestHeader)
	sum := sha256.Sum256([]byte("<p>same</p>"))
	if want := base64.RawURLEncoding.EncodeToString(sum[:16]); digest != want || two.Header().Get(digestHeader) != digest {
		t.Errorf("digests %q %q, want %q of the markup", digest, two.Header().Get(digestHeader), want)
	}
	if idle := counter("7", withDigest(digest)); idle.Code != http.StatusNoContent {
		t.Errorf("unchanged markup: %d", idle.Code)
	}
}
