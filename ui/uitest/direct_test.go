package uitest

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// testStore is a fake object store: PUT /NAME/N keeps part N of the upload
// NAME and answers its MD5 as the ETag; the parts of an upload are joined
// in order by assemble.
type testStore struct {
	mu      sync.Mutex
	parts   map[string]map[int][]byte
	headers []http.Header
	*httptest.Server
}

func newTestStore(t *testing.T) *testStore {
	s := &testStore{parts: map[string]map[int][]byte{}}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name, part, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
		n, err := strconv.Atoi(part)
		if r.Method != http.MethodPut || err != nil {
			http.Error(w, "no", http.StatusMethodNotAllowed)
			return
		}
		body, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.parts[name] == nil {
			s.parts[name] = map[int][]byte{}
		}
		s.parts[name][n] = body
		s.headers = append(s.headers, r.Header.Clone())
		sum := md5.Sum(body)
		w.Header().Set("ETag", `"`+hex.EncodeToString(sum[:])+`"`)
	}))
	t.Cleanup(s.Close)
	return s
}

// assemble returns the parts of the upload name, in order.
func (s *testStore) assemble(name string) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []byte
	for n := 1; n <= len(s.parts[name]); n++ {
		out = append(out, s.parts[name][n]...)
	}
	return out
}

// startDirect resets what the forms saw and gives them a store.
func startDirect(t *testing.T) *testStore {
	store := newTestStore(t)
	fixture.ResetDirect(store.URL)
	return store
}

// Requirement "Direct uploads in a submission", scenario "Upload to a
// fake store": in parts, signed, collected, then the form.
func TestDirect(t *testing.T) {
	store := startDirect(t)
	c := New(t, fixture.App())
	cover := []byte("0123456789")
	a := c.Submit("/signup", fixture.Direct, url.Values{"Title": {"Hi"}}, InPlace(), Direct("Cover", "a.png", cover), Direct("Files", "b.txt", []byte("xy")), Direct("Files", "c.txt", []byte("12345")))
	if a.Status != http.StatusNoContent {
		t.Fatalf("submit: %d %s", a.Status, a.Body)
	}
	if !bytes.Equal(store.assemble("a.png"), cover) || string(store.assemble("c.txt")) != "12345" {
		t.Errorf("the store holds %q and %q", store.assemble("a.png"), store.assemble("c.txt"))
	}
	want := fixture.DirectPost{Title: "Hi", Cover: ui.StoredFile{Ref: "up-a.png", Name: "a.png", Type: "image/png", Size: 10}, Files: []ui.StoredFile{
		{Ref: "up-b.txt", Name: "b.txt", Type: "text/plain; charset=utf-8", Size: 2}, {Ref: "up-c.txt", Name: "c.txt", Type: "text/plain; charset=utf-8", Size: 5},
	}}
	if fixture.DirectSeen.Runs != 1 || fmt.Sprint(fixture.DirectSeen.Got) != fmt.Sprint(want) {
		t.Errorf("the function got %+v\nwant %+v", fixture.DirectSeen.Got, want)
	}
	if !slices.EqualFunc(fixture.DirectSeen.Signed, [][]int{{2, 3}, {2}}, slices.Equal) {
		t.Errorf("Sign got %v", fixture.DirectSeen.Signed)
	}
	if len(fixture.DirectSeen.Tags) != 3 || len(fixture.DirectSeen.Tags[0]) != 3 || !strings.HasPrefix(fixture.DirectSeen.Tags[0][0], `"`) {
		t.Errorf("Complete got the tags %v", fixture.DirectSeen.Tags)
	}
	for _, h := range store.headers {
		if h.Get("Origin") != "https://localhost" || h.Get("Cookie") != "" {
			t.Errorf("a PUT's headers: %v", h)
		}
	}
}

// A single presigned PUT with a header, nothing collected; a document
// submission.
func TestDirectSinglePut(t *testing.T) {
	store := startDirect(t)
	c := New(t, fixture.App())
	a := c.Submit("/signup", fixture.DirectSingle, nil, Direct("Cover", "a.png", []byte("0123456789")))
	if a.Status != http.StatusSeeOther || fixture.DirectSeen.Got.Cover.Ref != "one-a.png" {
		t.Fatalf("submit: %d %+v", a.Status, fixture.DirectSeen.Got)
	}
	if string(store.assemble("a.png")) != "0123456789" || store.headers[0].Get("Content-Type") != "image/png" {
		t.Errorf("the store got %q, %v", store.assemble("a.png"), store.headers)
	}
	if len(fixture.DirectSeen.Tags) != 1 || fixture.DirectSeen.Tags[0] != nil {
		t.Errorf("Complete got the tags %v", fixture.DirectSeen.Tags)
	}
	if a := c.Submit("/signup", fixture.DirectSingle, nil); a.Status != http.StatusSeeOther || fixture.DirectSeen.Got.Cover != (ui.StoredFile{}) {
		t.Errorf("no file: %d %+v", a.Status, fixture.DirectSeen.Got)
	}
}

// Scenario "Begin refuses": its answer, no submission.
func TestDirectRefused(t *testing.T) {
	startDirect(t)
	c := New(t, fixture.App())
	a := c.Submit("/signup", fixture.Direct, nil, InPlace(), Direct("Cover", "refuse.txt", []byte("x")))
	if errs := a.FormErrors(); a.Status != http.StatusUnprocessableEntity || errs["Cover"] != "must be an image" || fixture.DirectSeen.Runs != 0 {
		t.Errorf("refused: %d %v, %d runs", a.Status, errs, fixture.DirectSeen.Runs)
	}
	mustFail(t, func(ft testing.TB) {
		New(ft, fixture.App()).Submit("/signup", fixture.Direct, nil, Direct("Title", "a.png", []byte("x")))
	}, "uitest.Direct: begin: status 400")
}

// Requirement "Stored files in a submission", scenario "The function
// alone".
func TestStored(t *testing.T) {
	startDirect(t)
	c := New(t, fixture.App())
	a := c.Submit("/signup", fixture.Direct, nil, InPlace(), Stored("Cover", "asset-1", "a.png", "image/png", 3), Stored("Files", "asset-2", "b.png", "image/png", 4))
	want := fixture.DirectPost{Cover: ui.StoredFile{Ref: "asset-1", Name: "a.png", Type: "image/png", Size: 3}, Files: []ui.StoredFile{{Ref: "asset-2", Name: "b.png", Type: "image/png", Size: 4}}}
	if a.Status != http.StatusNoContent || fmt.Sprint(fixture.DirectSeen.Got) != fmt.Sprint(want) || len(fixture.DirectSeen.Complete) != 0 {
		t.Errorf("stored: %d %+v", a.Status, fixture.DirectSeen.Got)
	}
	// An instance's token: sealed for its key.
	if a := c.Submit("/signup", fixture.Direct.At("7"), nil, InPlace(), Stored("Cover", "asset-3", "c.png", "image/png", 1)); a.Status != http.StatusNoContent || fixture.DirectSeen.Got.Cover.Ref != "asset-3" {
		t.Errorf("an instance: %d %s", a.Status, a.Body)
	}
	mustFail(t, func(ft testing.TB) {
		New(ft, fixture.App()).Submit("/signup", fixture.Direct, nil, Stored("Title", "a", "a.png", "image/png", 3))
	}, "uitest.Stored", `"Title" is no stored file field of form fixture.direct`)
}
