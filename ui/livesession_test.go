package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// The form and procedures of the session change header's tests.
var (
	_ = NewForm("uiLiveTest.signIn", func(cx *Cx, in struct{ Out bool }) error {
		if in.Out {
			EndSession(cx)
		} else {
			StartSession(cx, 0)
		}
		return nil
	})
	_ = NewProc0("uiLiveTest.start", func(cx *Cx) string { StartSession(cx, 0); return "" })
	_ = NewProc0("uiLiveTest.end", func(cx *Cx) string { EndSession(cx); return "" })
	_ = NewShard0("uiLiveTest.startsSession", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			StartSession(ctx, 0)
			return nil
		})
	})
)

// Scenario "Sign-in by a form in place" (the server's side), and each kind
// of answer that can start or end a session: X-Templstack-Live: reconnect
// when the session changed, a start, or the end of a session the request
// carried; never otherwise.
func TestLiveSessionHeader(t *testing.T) {
	setDev(t, false)
	carried := func(r *http.Request) { r.Header.Set("Cookie", "__Host-session="+plantedToken) }
	page := func(body func(ctx context.Context)) func(edit func(r *http.Request)) *httptest.ResponseRecorder {
		return func(edit func(r *http.Request)) *httptest.ResponseRecorder {
			h := sessionPage(func(ctx context.Context) error { body(ctx); return nil })
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if edit != nil {
				edit(r)
			}
			rw := httptest.NewRecorder()
			h.ServeHTTP(rw, r)
			return rw
		}
	}
	form := func(body string) func(edit func(r *http.Request)) *httptest.ResponseRecorder {
		return func(edit func(r *http.Request)) *httptest.ResponseRecorder {
			h := Page(func(*http.Request) templ.Component { return text("page") })
			r := httptest.NewRequest(http.MethodPost, "/x?_form=uiLiveTest.signIn", strings.NewReader(body))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			r.Header.Set("X-Templstack-Request", "1")
			r.Header.Set("Sec-Fetch-Site", "same-origin")
			if edit != nil {
				edit(r)
			}
			rw := httptest.NewRecorder()
			h.ServeHTTP(rw, r)
			return rw
		}
	}
	call := func(name string) func(edit func(r *http.Request)) *httptest.ResponseRecorder {
		return func(edit func(r *http.Request)) *httptest.ResponseRecorder {
			return postCallTo(Assets(), name, "[]", edit)
		}
	}
	for _, tc := range []struct {
		what   string
		answer func(edit func(r *http.Request)) *httptest.ResponseRecorder
		edit   func(r *http.Request)
		want   string
	}{
		{"page starts", page(func(ctx context.Context) { StartSession(ctx, 0) }), nil, "reconnect"},
		{"page ends a carried session", page(func(ctx context.Context) { EndSession(ctx) }), carried, "reconnect"},
		{"page ends no session", page(func(ctx context.Context) { EndSession(ctx) }), nil, ""},
		{"page reads", page(func(ctx context.Context) { Session(ctx) }), carried, ""},
		{"page starts and ends", page(func(ctx context.Context) { StartSession(ctx, 0); EndSession(ctx) }), nil, ""},
		{"form starts", form("Out=false"), nil, "reconnect"},
		{"form ends a carried session", form("Out=true"), carried, "reconnect"},
		{"form ends no session", form("Out=true"), nil, ""},
		{"procedure starts", call("uiLiveTest.start"), nil, "reconnect"},
		{"procedure ends a carried session", call("uiLiveTest.end"), carried, "reconnect"},
		{"procedure ends no session", call("uiLiveTest.end"), nil, ""},
		{"procedure starts and fails", call("uiSessionTest.startAndFail"), nil, ""},
		{"procedure ends and fails", call("uiSessionTest.endAndFail"), carried, "reconnect"},
		{"shard starts", func(edit func(r *http.Request)) *httptest.ResponseRecorder {
			return postShardTo(Assets(), "uiLiveTest.startsSession", emptyShardBody, edit)
		}, nil, "reconnect"},
	} {
		rw := tc.answer(tc.edit)
		if got := rw.Header().Get("X-Templstack-Live"); got != tc.want {
			t.Errorf("%s: %d, X-Templstack-Live %q, want %q (Set-Cookie %q)", tc.what, rw.Code, got, tc.want, setCookies(rw))
		}
	}
}
