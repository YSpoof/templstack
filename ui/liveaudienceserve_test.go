package ui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// testAccountKey holds the account of a test request, which the account
// shard's middleware puts in the context from the header X-Account.
type testAccountKey struct{}

// testAccountOf is the account shard's audience: the account in ctx;
// "panic" panics and "long" is 257 bytes.
func testAccountOf(ctx context.Context) string {
	account, _ := ctx.Value(testAccountKey{}).(string)
	switch account {
	case "panic":
		panic("the audience broke")
	case "long":
		return strings.Repeat("x", 257)
	}
	return account
}

// The live shard of the audience tests: one per account, reading the
// session when it renders for a request; one reading the session without
// an audience is liveSession.
var liveAccount = NewShard0("uiLiveTest.account", func() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if render.RequestFrom(ctx) != nil {
			Session(ctx)
		}
		_, err := io.WriteString(w, "<p>account</p>")
		return err
	})
}, Live(Audience(testAccountOf)))

// withAccounts makes the account shard's middleware put X-Account in the
// context for the rest of the test.
func withAccounts(t *testing.T) {
	t.Helper()
	withChain(t, "uiLiveTest.account", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), testAccountKey{}, r.Header.Get("X-Account"))))
		})
	})
}

// as sends a request as account.
func as(account string) func(r *http.Request) {
	return func(r *http.Request) { r.Header.Set("X-Account", account) }
}

// accountBody lists the account shard with its generation for account.
func accountBody(account string) string {
	return fmt.Sprintf(`{"shards":{"uiLiveTest.account":%d}}`, hub.generationFor("uiLiveTest.account", account))
}

// Scenarios "Audience at connect" and "Webhook for one account", then
// "Every audience": InvalidateFor reaches one account's connection only,
// Invalidate all three.
func TestLiveAudienceServe(t *testing.T) {
	withAccounts(t)
	server := liveServer(t)
	conns := map[string]*liveConnection{}
	for _, account := range []string{"s1", "s2", ""} {
		c := connect(t, server, accountBody(account), as(account))
		if line := c.next(t, 5*time.Second); line != `["open",["uiLiveTest.account"],[],30000,"ID"]` {
			t.Fatalf("%q: open %s", account, line)
		}
		conns[account] = c
	}
	InvalidateFor(liveAccount, "s1")
	want := fmt.Sprintf(`["refresh","uiLiveTest.account",%d]`, hub.generationFor("uiLiveTest.account", "s1"))
	if line := conns["s1"].next(t, 5*time.Second); line != want {
		t.Errorf("s1: %s, want %s", line, want)
	}
	conns["s2"].nothingWithin(t, 300*time.Millisecond)
	conns[""].nothingWithin(t, 0)
	Invalidate(liveAccount)
	for account, c := range conns {
		if line := c.next(t, 5*time.Second); !strings.HasPrefix(line, `["refresh","uiLiveTest.account",`) {
			t.Errorf("%q after Invalidate: %s", account, line)
		}
	}
}

// Scenario "Hidden during the invalidation" over the wire: a page of s3
// that connects with the generation it saw before an InvalidateFor of s3
// gets a refresh frame; one of s4 gets none.
func TestLiveAudienceServeHidden(t *testing.T) {
	withAccounts(t)
	server := liveServer(t)
	s3, s4 := accountBody("s3"), accountBody("s4")
	InvalidateFor(liveAccount, "s3")
	c := connect(t, server, s3, as("s3"))
	c.next(t, 5*time.Second)
	if line := c.next(t, 5*time.Second); !strings.HasPrefix(line, `["refresh","uiLiveTest.account",`) {
		t.Errorf("s3 shown again: %s", line)
	}
	c = connect(t, server, s4, as("s4"))
	c.next(t, 5*time.Second)
	c.nothingWithin(t, 300*time.Millisecond)
}

// Scenario "Panic at connect", and an audience over 256 bytes: the name is
// left out as a refused one, logged and told; the other name is served.
func TestLiveAudienceServeFailures(t *testing.T) {
	withAccounts(t)
	server := liveServer(t)
	for _, tc := range []struct{ account, logged string }{{"panic", "the audience broke"}, {"long", "256 bytes"}} {
		logged := captureCallLog(t)
		told := recordFailures(t)
		body := fmt.Sprintf(`{"shards":{"uiLiveTest.account":0,"uiLiveTest.public":%d}}`, hub.generation("uiLiveTest.public"))
		c := connect(t, server, body, as(tc.account))
		if line := c.next(t, 5*time.Second); line != `["open",["uiLiveTest.public"],[],30000,"ID"]` {
			t.Errorf("%s: open %s", tc.account, line)
		}
		wantFailures(t, tc.account, told(), Failure{Kind: "shard", Name: "uiLiveTest.account", Status: http.StatusInternalServerError})
		if !strings.Contains(logged.String(), tc.logged) || !strings.Contains(logged.String(), "audience") {
			t.Errorf("%s: log %s", tc.account, logged)
		}
		Invalidate(livePublic)
		if line := c.next(t, 5*time.Second); !strings.HasPrefix(line, `["refresh","uiLiveTest.public",`) {
			t.Errorf("%s: the other name is not served: %s", tc.account, line)
		}
		errorHook.Store(nil)
	}
}

// Scenario "Placement follows the audience": the marker carries the
// generation for the audience of the render's context; an audience over
// 256 bytes fails the render, and a panic is the render's.
func TestLiveAudiencePlacement(t *testing.T) {
	InvalidateFor(liveAccount, "p1")
	placed := func(account string) (string, error) {
		ctx := context.WithValue(NewContext(context.Background()), testAccountKey{}, account)
		var b strings.Builder
		err := liveAccount.Component().Render(ctx, &b)
		return b.String(), err
	}
	for _, account := range []string{"p1", "p2", ""} {
		html, err := placed(account)
		if want := fmt.Sprintf(" live=%d ", hub.generationFor("uiLiveTest.account", account)); err != nil || !strings.Contains(html, want) {
			t.Errorf("%q: %v %s, want %s", account, err, html, want)
		}
	}
	if hub.generationFor("uiLiveTest.account", "p1") == hub.generation("uiLiveTest.account") {
		t.Error("p1 has no generation of its own")
	}
	if _, err := placed("long"); err == nil || !strings.Contains(err.Error(), "256 bytes") || !strings.Contains(err.Error(), "uiLiveTest.account") {
		t.Errorf("an audience over 256 bytes: %v", err)
	}
	mustPanic(t, "audience panics", func() { placed("panic") }, "the audience broke")
}

// Scenarios "Shard without an audience" and the other misuses, in
// development mode and in a test binary.
func TestLiveAudienceMisuse(t *testing.T) {
	setDev(t, true)
	mustPanic(t, "no audience", func() { InvalidateFor(livePublic, "a1") }, "uiLiveTest.public", "ui.Audience")
	mustPanic(t, "not live", func() { InvalidateFor(shardNone, "a1") }, "uiShardTest.none", "ui.Live")
	setDev(t, false)
	mustPanic(t, "empty", func() { InvalidateFor(liveAccount, "") }, "uiLiveTest.account", "empty")
	mustPanic(t, "long", func() { InvalidateFor(liveAccount, strings.Repeat("x", 257)) }, "uiLiveTest.account", "256 bytes")
	InvalidateFor(liveAccount, strings.Repeat("x", 256))
}

// Scenario "Production job goroutine" for InvalidateFor: one error per
// misuse, the hook told once each with kind live and a nil request.
func TestLiveAudienceMisuseProduction(t *testing.T) {
	asProduction(t)
	logged := captureCallLog(t)
	told := recordFailures(t)
	misused.Clear()
	for range 2 {
		InvalidateFor(livePublic, "a1")
		InvalidateFor(liveAccount, "")
	}
	if n := strings.Count(logged.String(), "ui.InvalidateFor"); n != 2 {
		t.Errorf("%d log lines: %s", n, logged)
	}
	wantFailures(t, "hook", told(), Failure{Kind: "live", Name: "uiLiveTest.public"}, Failure{Kind: "live", Name: "uiLiveTest.account"})
}

// Scenario "Audience given twice", and a nil function: ui.Live and
// ui.Audience panic, as for Reconnect, when the program starts.
func TestLiveAudienceOptions(t *testing.T) {
	mustPanic(t, "twice", func() { Live(Audience(testAccountOf), Audience(testAccountOf)) }, "ui.Live", "Audience", "twice")
	mustPanic(t, "nil", func() { Audience(nil) }, "ui.Audience", "nil")
}

// Scenarios "Per-visitor live shard with an audience" and the warning's new
// text for one without.
func TestLiveAudienceSessionWarning(t *testing.T) {
	withAccounts(t)
	logged := captureCallLog(t)
	sessionWarned.Clear()
	setDev(t, true)
	local := func(r *http.Request) { r.Host = "localhost" }
	for _, name := range []string{"uiLiveTest.account", "uiLiveTest.session"} {
		if rw := postShardTo(Assets(), name, emptyShardBody, local); rw.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", name, rw.Code, rw.Body)
		}
	}
	if strings.Contains(logged.String(), "uiLiveTest.account") {
		t.Errorf("a shard with an audience was named: %s", logged)
	}
	if !strings.Contains(logged.String(), "uiLiveTest.session") || !strings.Contains(logged.String(), "give it ui.Audience, or every ui.Invalidate renders it for every visitor") {
		t.Errorf("log: %s", logged)
	}
}
