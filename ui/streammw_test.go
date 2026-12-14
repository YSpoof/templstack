package ui_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// stream posts to the stream name through the browser files.
func stream(name, user string) (*httptest.ResponseRecorder, string) {
	rw := post(assets, "/_templstack/stream/"+name, "[]", user, nil)
	return rw, rw.Body.String()
}

// A stream behind the middleware of its package: the chain decides before
// the first frame, so a refusal is a failed request, a redirect the 204
// answer the browser follows, and a request handed on gets the frames with
// the middleware's values.
func TestStreamBehindMiddleware(t *testing.T) {
	rw, _ := stream("mw.admin.feed", "")
	wantRedirectAnswer(t, "stream signed out", rw, "/signin")
	if rw, body := stream("mw.admin.feed", "forbidden"); rw.Code != http.StatusForbidden || strings.Contains(body, `["`) {
		t.Errorf("forbidden: %d %q", rw.Code, body)
	}
	want := "[\"value\",\"t\",\"ana\"]\n[\"value\",\"t\",\"ana\"]\n[\"end\"]\n"
	if rw, body := stream("mw.admin.feed", "ana"); rw.Code != http.StatusOK || body != want || !rw.Flushed {
		t.Errorf("signed in: %d %q, flushed %v", rw.Code, body, rw.Flushed)
	}
	// The checks come first: the middleware never sees a forged request.
	before := middlewareRuns.Load()
	if rw := post(assets, "/_templstack/stream/mw.admin.feed", "[]", "", func(r *http.Request) { r.Header.Del("X-Templstack-Request") }); rw.Code != http.StatusForbidden {
		t.Errorf("forged: %d", rw.Code)
	}
	if middlewareRuns.Load() != before {
		t.Error("the middleware ran for a forged stream request")
	}
}

// Cookies of a stream: set before the first frame, they go with its header;
// after it, the header is written, so SetCookie panics and the stream
// fails, logged. The frames are flushed through the cookie writer.
var (
	_ = ui.NewStream0("uiStreamTest.cookieBefore", func(cx *ui.Cx, send func(int) error) error {
		ui.SetCookie(cx, "seen", "1", time.Hour)
		return send(1)
	})
	_ = ui.NewStream0("uiStreamTest.cookieAfter", func(cx *ui.Cx, send func(int) error) error {
		if err := send(1); err != nil {
			return err
		}
		ui.SetCookie(cx, "seen", "1", time.Hour)
		return nil
	})
)

func TestStreamCookies(t *testing.T) {
	rw, body := stream("uiStreamTest.cookieBefore", "")
	if !strings.Contains(rw.Header().Get("Set-Cookie"), "seen=1") || body != "[\"value\",\"i\",\"1\"]\n[\"end\"]\n" || !rw.Flushed {
		t.Errorf("before: %v %q", rw.Header(), body)
	}
	log := captureLog(t)
	rw, body = stream("uiStreamTest.cookieAfter", "")
	if rw.Header().Get("Set-Cookie") != "" || !strings.HasSuffix(body, "[\"fail\"]\n") || !strings.Contains(log.String(), "already written") {
		t.Errorf("after: %v %q, log %s", rw.Header(), body, log)
	}
}
