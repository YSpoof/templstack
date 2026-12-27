package render

import (
	"net/url"
	"strings"
	"testing"
)

// Security: the action of a form holds the request's query, once per form
// instance of the page, and the query is the visitor's, as long as the HTTP
// server admits (http.Server.MaxHeaderBytes, 1 MiB by default). An action
// stays within MaxDestination bytes and the pairs that name the instance, so
// a page of N forms never answers an address of L bytes with N*L bytes.
func TestFormActionOfALongAddressIsBounded(t *testing.T) {
	u, err := url.ParseRequestURI("/list?q=" + strings.Repeat("a", 1<<20))
	if err != nil {
		t.Fatal(err)
	}
	const forms = 200 // a list with a form per row
	total := 0
	for range forms {
		total += len(FormAction(u, "rowDelete", "k"))
	}
	if limit := forms * (MaxDestination + len("?_long=1&_form=rowDelete&_key=k")); total > limit {
		t.Errorf("%d forms on an address of %d bytes write %d bytes of actions, want at most %d", forms, len(u.RequestURI()), total, limit)
	}
}
