package differ

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// A tree whose Visitor fails has no handler: the error names the visitor
// and wraps its error.
func TestDifferVisitorFails(t *testing.T) {
	cause := errors.New("no session")
	_, err := Tree{
		Handler: func() http.Handler { return http.NotFoundHandler() },
		Visitor: func(http.Handler) (string, error) { return "", cause },
	}.handler()
	if err == nil || err.Error() != "the tree's visitor: no session" || !errors.Is(err, cause) {
		t.Errorf("error %v", err)
	}
}

// A Start that answers 404 is refused with its status, and no location.
func TestDifferStartNotFound(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	_, err := newScout(server.URL, "/gone", nil)
	want := "the scout's start /gone answers 404: give the tree's list a Start that answers 200, or a Visitor it answers 200 to (differ.Tree)"
	if err == nil || err.Error() != want {
		t.Errorf("error %v\nwant %s", err, want)
	}
}
