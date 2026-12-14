package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// A middleware that parses a multipart body and then answers itself (a
// token of its own that does not match, a visitor not signed in) leaves
// nothing in the temporary directory: the request it parsed is a copy the
// framework made, which net/http does not clean up. Through a real server,
// so that what net/http removes itself is removed.
func TestUploadRefusedByMiddlewareAfterItsParse(t *testing.T) {
	captureCallLog(t)
	listed := ownTemp(t)
	type key struct{}
	parse := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseMultipartForm(0); err != nil {
				t.Error(err)
			}
			if len(listed()) == 0 {
				t.Error("the parse stored nothing on disk")
			}
			next.ServeHTTP(w, r)
		})
	}
	refuse := func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "403 bad token", http.StatusForbidden)
		})
	}
	// A middleware that hands on a copy of its own, as one that puts a
	// value in the context does.
	copied := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), key{}, true)))
		})
	}
	for name, chain := range map[string][]func(http.Handler) http.Handler{
		"parses and refuses":           {func(http.Handler) http.Handler { return parse(refuse(nil)) }},
		"parses, the next one refuses": {parse, refuse},
		"parses a copy and refuses":    {copied, parse, refuse},
	} {
		srv := httptest.NewServer(formPost(behind(&link.Middleware{Own: chain}, uploadPage)))
		body, contentType := multipartBody(t, field("Title", "ok"), attach("Avatar", "big.bin", 4<<20))
		req, err := http.NewRequest(http.MethodPost, srv.URL+"/forms/upload?_form=formsUpload", body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("X-Templstack-Request", "1")
		res, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		srv.Close() // every handler has returned
		if res.StatusCode != http.StatusForbidden {
			t.Errorf("%s: status %d", name, res.StatusCode)
		}
		if names := listed(); len(names) > 0 {
			t.Errorf("%s: left %v", name, names)
		}
	}
}
