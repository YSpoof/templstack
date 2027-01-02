//go:build e2e

package e2e_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/browser/e2e/uncaught"
	"github.com/yspoof/templstack/internal/testscale"
)

// uncaughtServer serves a page that throws in a timer, rejects a promise
// nothing handles and names an image that does not exist: at / it then goes
// to /next, a document without a fault, which gives the result; at /stay it
// gives the result itself, since a document load a script starts keeps
// Chrome from dumping the page.
func uncaughtServer() *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	page := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			fmt.Fprint(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Uncaught</title><script src="/e2e/recorder.js"></script></head><body>`+body+`</body></html>`)
		}
	}
	const faults = `<img src="/absent.png" alt=""><script>
setTimeout(() => { throw new Error("thrown in a timer"); });
Promise.reject(new Error("nothing handles"));
</script>`
	mux.HandleFunc("/{$}", page(faults+`<script>addEventListener("load", () => setTimeout(() => location.assign("/next"), 100));</script>`))
	mux.HandleFunc("/stay", page(faults+`<pre id="e2e">{}</pre>`))
	mux.HandleFunc("/next", page(`<script>fetch("/e2e/result", { method: "POST", body: "{}" });</script>`))
	return mux
}

// TestUncaughtErrorsAreSeen: each way a test loads a page tells it of what
// the page did not catch, also in a document left since. Each error expected
// must come (uncaught.Expect), and none but those may.
func TestUncaughtErrorsAreSeen(t *testing.T) {
	expect := func(t *testing.T) {
		uncaught.Expect(t, "thrown in a timer")
		uncaught.Expect(t, "unhandled rejection: Error: nothing handles")
		uncaught.Expect(t, "/absent.png")
	}
	t.Run("real time", func(t *testing.T) {
		expect(t)
		realTimeResult(t, uncaughtServer(), "/")
	})
	t.Run("protocol", func(t *testing.T) {
		expect(t)
		mux := uncaughtServer()
		mux.HandleFunc("/e2e/result", func(http.ResponseWriter, *http.Request) {})
		srv := httptest.NewServer(mux)
		defer srv.Close()
		c, stop := loadPage(t, srv.URL+"/", time.Minute)
		defer stop()
		for start := time.Now(); c.evaluate(`location.pathname`) != `"/next"` && time.Since(start) < testscale.Limit(10*time.Second); {
			time.Sleep(25 * time.Millisecond)
		}
	})
	t.Run("dump", func(t *testing.T) {
		expect(t)
		srv := httptest.NewServer(uncaughtServer())
		defer srv.Close()
		reactiveDump(t, srv.URL+"/stay")
	})
}

// TestUncaughtErrorsOverTheBackForwardCache: a page the back-forward cache
// gives back still has its own globals, and reports what the document left
// in between did not catch too, and before what it does not catch next.
func TestUncaughtErrorsOverTheBackForwardCache(t *testing.T) {
	uncaught.Expect(t, "thrown before")
	uncaught.Expect(t, "thrown on the next page")
	uncaught.Expect(t, "thrown after")
	mux := http.NewServeMux()
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Cached</title><script src="/e2e/recorder.js"></script></head><body></body></html>`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c, stop := loadPage(t, srv.URL+"/first", time.Minute)
	defer stop()
	until := func(what, check string) {
		t.Helper()
		if !navLimitUntil(10*time.Second, func() bool { got, ok := navLimitProbe(c, `String(`+check+`)`); return ok && got == "true" }) {
			t.Fatalf("%s: not within %v", what, testscale.Limit(10*time.Second))
		}
	}
	throw := func(message string) {
		t.Helper()
		c.evaluate(`setTimeout(() => { throw new Error("` + message + `"); }) > 0`)
		until(message, `e2eUncaught.some((e) => e.includes("`+message+`"))`)
	}
	until("the first page", `location.pathname === "/first" && document.readyState === "complete"`)
	c.evaluate(`(globalThis.e2eMarker = "first")`)
	throw("thrown before")
	c.evaluate(`(setTimeout(() => location.assign("/next")), true)`)
	until("the next page", `location.pathname === "/next" && document.readyState === "complete"`)
	throw("thrown on the next page")
	c.evaluate(`(setTimeout(() => history.back()), true)`)
	until("the first page from the back-forward cache", `location.pathname === "/first" && globalThis.e2eMarker === "first"`)
	throw("thrown after")
	got := c.evaluate(`e2eUncaught.map((e) => e.match(/thrown [a-z ]+/)[0].trim())`)
	if want := `["thrown before","thrown on the next page","thrown after"]`; got != want {
		t.Errorf("the page given back has %s, want %s", got, want)
	}
}

// failures is a testing.TB that keeps the errors instead of failing.
type failures struct {
	testing.TB
	seen []string
}

func (f *failures) Errorf(format string, args ...any) {
	f.seen = append(f.seen, fmt.Sprintf(format, args...))
}

// TestUncaughtErrorsFail: an uncaught error the test does not expect fails
// it, as does a dump of a page without the recorder.
func TestUncaughtErrorsFail(t *testing.T) {
	uncaught.Expect(t, "on purpose")
	for _, c := range []struct{ dom, want string }{
		{`<script src="/e2e/recorder.js"></script>`, ""},
		{`<script src="/e2e/recorder.js"></script><pre id="e2eUncaught" hidden="">["thrown on purpose"]</pre>`, ""},
		{`<script src="/e2e/recorder.js"></script><pre id="e2eUncaught" hidden="">["thrown on purpose","a &lt; b"]</pre>`, "a < b"},
		{`<p>plain</p>`, "no recorder"},
	} {
		f := &failures{TB: t}
		uncaught.CheckDump(f, []byte(c.dom))
		if got := strings.Join(f.seen, "\n"); (got == "") != (c.want == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: reported %q, want %q", c.dom, got, c.want)
		}
	}
}
