package handlertest_test

import (
	"net/http/httptest"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/basic"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/linked"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/linked/links"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/rootparam"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/tails"
)

// TestInvalidUTF8NamesNoPage: a string, optional or rest path value that is
// not valid UTF-8 names no page, as one that is . or .., or holds a slash, a
// backslash or a NUL byte: no string of a page holds bytes that the browser,
// whose strings are text, cannot hold. Valid text beyond ASCII is a value.
func TestInvalidUTF8NamesNoPage(t *testing.T) {
	for _, bad := range []string{
		"%FF",
		"%C0%AF",    // an overlong slash
		"%ED%A0%80", // a surrogate half
		"%E2%82",    // a cut sequence
		"a%C3",
	} {
		const oops = "app.Layout{app.Oops 404}"
		serve(t, tails.Handler(), []exchange{
			{"GET", "/docs/" + bad, 404, oops}, // optional string
			{"GET", "/files/" + bad, 404, oops},
			{"GET", "/files/a/" + bad + "/b", 404, oops},
			{"GET", "/files/a/" + bad, 404, oops},
		})
		serve(t, basic.Handler(), []exchange{
			{"GET", "/users/" + bad + "/settings", 404, "basic.Layout{basic.Missing 404}"}, // a directory's
		})
		serve(t, rootparam.Handler(), []exchange{{"GET", "/" + bad, 404, ""}}) // a page's
	}
	serve(t, tails.Handler(), []exchange{
		{"GET", "/docs/caf%C3%A9", 200, "app.Layout{app.Docs café}"},
		{"GET", "/files/%C3%A9/b", 200, "app.Layout{app.Files 2 [é|b]}"},
		{"GET", "/docs/%EF%BF%BD", 200, "app.Layout{app.Docs \uFFFD}"}, // the replacement character itself is text
	})
	serve(t, rootparam.Handler(), []exchange{{"GET", "/%C3%A9", 200, "rootparam.Post é"}})
}

// TestLinkOfInvalidUTF8: a link escapes the application's own value byte by
// byte, valid UTF-8 or not; the address of one that is not names no page.
func TestLinkOfInvalidUTF8(t *testing.T) {
	bad := "\xff"
	link := string(links.Docs(&bad))
	if link != "/docs/%FF" {
		t.Errorf("link %q, want /docs/%%FF", link)
	}
	rec := httptest.NewRecorder()
	linked.Handler().ServeHTTP(rec, httptest.NewRequest("GET", link, nil))
	if rec.Code != 404 {
		t.Errorf("GET %s: %d, want 404", link, rec.Code)
	}
}
