package differ

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// After a first view navigation to a route, the requests of a step hold the
// GET of the development check, which the run waits for; without one to
// wait for they are those seen at once.
func TestDifferRequestsAwaitTheCheck(t *testing.T) {
	child := httptest.NewServer(recorded(http.NotFoundHandler()))
	defer child.Close()
	srv := &server{url: child.URL}
	get := func(path string) {
		response, err := http.Get(child.URL + path)
		if err != nil {
			t.Error(err)
			return
		}
		response.Body.Close()
	}
	get("/b?x=1")
	if got := srv.requestsWith(""); got != "GET /b?x=1" {
		t.Errorf("nothing to wait for: %q", got)
	}
	get("/b")
	done := make(chan struct{})
	go func() {
		defer close(done)
		time.Sleep(100 * time.Millisecond)
		get("/a")
	}()
	if got := srv.requestsWith("/a"); got != "GET /b, GET /a" {
		t.Errorf("the check's GET: %q", got)
	}
	<-done
}
