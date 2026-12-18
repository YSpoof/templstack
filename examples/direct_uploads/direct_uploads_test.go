package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// withStore serves a fresh store for pages of origin until the test ends,
// and forgets the assets and posts of earlier tests.
func withStore(t *testing.T, origin string) *Store {
	t.Helper()
	assets.Lock()
	assets.byRef, assets.next, assets.saved = nil, 0, nil
	assets.Unlock()
	var s *Store
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { s.ServeHTTP(w, r) }))
	t.Cleanup(srv.Close)
	s = NewStore(srv.URL, origin)
	store = s
	return s
}

// A post with a cover of three parts (two presigned by Begin, one by Sign)
// and two files: the bytes reach the store, the function attaches the
// references, the page lists them with the store's sizes.
func TestPostUploadsStraightToTheStore(t *testing.T) {
	s := withStore(t, "https://localhost")
	c := uitest.New(t, Handler())
	cover := bytes.Repeat([]byte("c"), 2*int(partSize)+512)
	a := c.Submit("/", post, url.Values{"Title": {"Holiday"}}, uitest.InPlace(),
		uitest.Direct("Cover", "beach.png", cover), uitest.Direct("Files", "notes.txt", []byte("sun")), uitest.Direct("Files", "empty.txt", nil))
	if a.Status != http.StatusNoContent || a.Redirect() != "/" {
		t.Fatalf("submit: %d %s", a.Status, a.Body)
	}
	if got, ok := s.Object("uploads/a1-beach.png"); !ok || !bytes.Equal(got, cover) {
		t.Errorf("the store holds %d bytes of the cover", len(got))
	}
	if s.Unfinished() != 0 {
		t.Errorf("%d uploads left unfinished", s.Unfinished())
	}
	page := c.Get("/").Clean()
	for _, want := range []string{"Holiday", "beach.png (2049 KiB)", "notes.txt (1 KiB)", "empty.txt (0 KiB)"} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %q:\n%s", want, page)
		}
	}
}

// Begin refuses a cover that is no image before any byte is sent; the
// function refuses a title, and a reference it attached already.
func TestPostRefused(t *testing.T) {
	s := withStore(t, "https://localhost")
	c := uitest.New(t, Handler())
	a := c.Submit("/", post, url.Values{"Title": {"x"}}, uitest.InPlace(), uitest.Direct("Cover", "notes.txt", []byte("x")))
	if errs := a.FormErrors(); errs["Cover"] != "must be an image" || s.Unfinished() != 0 {
		t.Errorf("not an image: %v, %d unfinished", errs, s.Unfinished())
	}
	a = c.Submit("/", post, url.Values{"Title": {" "}}, uitest.InPlace(), uitest.Direct("Files", "a.txt", []byte("x")))
	if errs := a.FormErrors(); errs["Title"] != "is required, at most 80 characters" {
		t.Errorf("no title: %v", errs)
	}
	// The upload is stored, not attached: the next try may submit it, once.
	ref := "a1"
	for i, want := range []int{http.StatusNoContent, http.StatusUnprocessableEntity} {
		a = c.Submit("/", post, url.Values{"Title": {"Again"}}, uitest.InPlace(), uitest.Stored("Files", ref, "a.txt", "text/plain", 1))
		if a.Status != want {
			t.Errorf("submission %d of %s: %d %s", i+1, ref, a.Status, a.Body)
		}
	}
	if errs := a.FormErrors(); !strings.Contains(errs[""], "already saved") {
		t.Errorf("attached twice: %v", errs)
	}
}

// Without JavaScript a chosen file is its name: refused, the page shown
// again with the error; nothing chosen saves.
func TestPostWithoutJavaScript(t *testing.T) {
	withStore(t, "https://localhost")
	c := uitest.New(t, Handler())
	a := c.Submit("/", post, url.Values{"Title": {"Plain"}, "Cover": {"beach.png"}})
	if a.Status != http.StatusUnprocessableEntity || !strings.Contains(a.Clean(), `id="ts:directuploads.post:Cover">needs JavaScript to upload</span>`) {
		t.Errorf("a chosen file: %d\n%s", a.Status, a.Clean())
	}
	if a := c.Submit("/", post, url.Values{"Title": {"Plain"}, "Cover": {""}}); a.Status != http.StatusSeeOther {
		t.Errorf("nothing chosen: %d", a.Status)
	}
}

// The store answers CORS for the page's origin only, exposes ETag, and
// refuses a URL whose signature was changed.
func TestStoreCORSAndSignature(t *testing.T) {
	s := withStore(t, "https://app.example")
	id := s.Initiate("k")
	u := s.Presign(id, 1)
	preflight := httptest.NewRequest(http.MethodOptions, u, nil)
	preflight.Header.Set("Origin", "https://app.example")
	rw := httptest.NewRecorder()
	s.ServeHTTP(rw, preflight)
	if rw.Code != http.StatusNoContent || rw.Header().Get("Access-Control-Allow-Origin") != "https://app.example" || rw.Header().Get("Access-Control-Allow-Methods") != "PUT" {
		t.Errorf("preflight: %d %v", rw.Code, rw.Header())
	}
	put := httptest.NewRequest(http.MethodPut, u, strings.NewReader("part"))
	put.Header.Set("Origin", "https://evil.example")
	rw = httptest.NewRecorder()
	s.ServeHTTP(rw, put)
	if rw.Code != http.StatusOK || rw.Header().Get("Access-Control-Allow-Origin") != "" || rw.Header().Get("ETag") == "" {
		t.Errorf("PUT from another origin: %d %v", rw.Code, rw.Header())
	}
	rw = httptest.NewRecorder()
	s.ServeHTTP(rw, httptest.NewRequest(http.MethodPut, strings.Replace(u, "partNumber=1", "partNumber=2", 1), strings.NewReader("x")))
	if rw.Code != http.StatusForbidden {
		t.Errorf("a changed URL: %d", rw.Code)
	}
}
