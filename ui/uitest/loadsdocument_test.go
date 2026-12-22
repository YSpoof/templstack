package uitest

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The test client's transport is an httptest.ResponseRecorder, which keeps
// the body a handler writes after a 204 (a real connection drops it): so a
// handler that leaks page content into the short answer shows in Body, and
// LoadsDocument, which requires the body empty, is false for it.
func TestLoadsDocumentNeedsEmptyBody(t *testing.T) {
	leak := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("X-Templstack-Page", "b")
		rw.WriteHeader(http.StatusNoContent)
		rw.Write([]byte("<main>secret</main>"))
	})
	rec := httptest.NewRecorder()
	leak.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Body.Len() == 0 {
		t.Fatal("the transport drops a 204's body: the test below would pin nothing")
	}
	a := New(t, leak).Get("/")
	if a.Status != http.StatusNoContent || a.Body == "" {
		t.Fatalf("the client does not record the leaked body: %d %q", a.Status, a.Body)
	}
	if a.LoadsDocument() {
		t.Errorf("a 204 with the build and a body loads as a document: %q", a.Body)
	}
	a.Body = ""
	if !a.LoadsDocument() {
		t.Errorf("the same answer without the body does not load as a document")
	}
}
