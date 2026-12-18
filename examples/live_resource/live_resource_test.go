package main

import (
	"net/http"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPageCarriesTheCount renders the page: it carries the count its
// reactive text reads; after an increment the endpoint answers the new
// count, as a page that asks again after the frame gets it.
func TestPageCarriesTheCount(t *testing.T) {
	count.Store(0)
	c := uitest.New(t, Handler())
	page := c.Get("/")
	if page.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", page.Status)
	}
	if n, ok := uitest.Embedded[int](page, counter); !ok || n != 0 {
		t.Fatalf("embedded count: %d, %v", n, ok)
	}
	if n := uitest.Value[int](c.Call(increment)); n != 1 {
		t.Errorf("increment answered %d", n)
	}
	if n := uitest.Value[int](c.Resource(counter)); n != 1 {
		t.Errorf("the endpoint answers %d after an increment", n)
	}
}
