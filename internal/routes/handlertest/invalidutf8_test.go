package handlertest_test

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/basic"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/linked/links"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/rootparam"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/tails"
	tailslinks "github.com/yspoof/templstack/internal/routes/testdata/golden/tails/links"
	"github.com/yspoof/templstack/internal/routes/testdata/templ"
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

// TestLinkOfInvalidUTF8: a link panics on a string, optional or rest value
// that is not valid UTF-8, which its page refuses, and its companion reports
// it; valid text beyond ASCII, U+FFFD itself too, is linked.
func TestLinkOfInvalidUTF8(t *testing.T) {
	bad, good := "a\xffb", "é\ufffd"
	for _, c := range []struct {
		what, message string
		link          func(v string) string
		ok            func(v string) bool
	}{
		{"string", `UsersUserLikes: parameter user is "a%FFb" (escaped), which names no page: `,
			func(v string) string { return string(links.UsersUserLikes(v)) }, func(v string) bool { _, ok := links.UsersUserLikesOK(v); return ok }},
		{"optional", `Docs: parameter lang is "a%FFb" (escaped), which names no page: `,
			func(v string) string { return string(links.Docs(&v)) }, func(v string) bool { _, ok := links.DocsOK(&v); return ok }},
		{"rest", `Files: parameter path is "a%FFb" (escaped), which names no page: `,
			func(v string) string { return string(links.Files("x", v)) }, func(v string) bool { _, ok := links.FilesOK("x", v); return ok }},
	} {
		func() {
			defer func() {
				want := c.message + "a value may not be empty, . or .., hold /, \\ or a NUL byte, or be text that is not valid UTF-8"
				if got := recover(); got != want {
					t.Errorf("%s: panic %v, want %s", c.what, got, want)
				}
			}()
			t.Errorf("%s: linked as %s", c.what, c.link(bad))
		}()
		if both := good + bad; c.ok(bad) || c.ok(both) || !c.ok(good) {
			t.Errorf("%s: the companion reports %v for bytes, %v for text", c.what, c.ok(bad), c.ok(good))
		}
		if got := c.link(good); !strings.Contains(got, "%C3%A9%EF%BF%BD") {
			t.Errorf("%s: %s", c.what, got)
		}
	}
}

// TestLinkOfLongText: a link reads its value in time linear in it, since a
// value a visitor chose is checked with the companion before it is stored:
// text, text full of U+FFFD, and text whose last byte is not valid UTF-8.
func TestLinkOfLongText(t *testing.T) {
	for what, c := range map[string]struct{ repeated, last string }{
		"text":            {"a", ""},
		"U+FFFD":          {"\ufffd", ""},
		"a bad last byte": {"a", "\xff"},
	} {
		linear(t, what, 1<<12, func(n int) func() {
			v := strings.Repeat(c.repeated, n) + c.last
			return func() {
				if _, ok := links.UsersUserLikesOK(v); ok != utf8.ValidString(v) {
					t.Errorf("%s: the companion reports %v", what, ok)
				}
			}
		})
	}
}

// TestLinkOfManySegments: a rest value is linked in time linear in its
// segments too, a value split from a visitor's text; none gives "".
func TestLinkOfManySegments(t *testing.T) {
	for what, link := range map[string]func(path ...string) (templ.SafeURL, bool){
		"segments": links.FilesOK, "segments beside a more specific route": tailslinks.FilesOK,
	} {
		linear(t, what, 1<<12, func(n int) func() {
			many, want := slices.Repeat([]string{"a"}, n), "/files"+strings.Repeat("/a", n)
			return func() {
				if got, ok := link(many...); !ok || string(got) != want {
					t.Errorf("%s: %d bytes, %v, want %d", what, len(got), ok, len(want))
				}
			}
		})
	}
	if got := links.Files(); got != "/files" {
		t.Errorf("no segment: %s", got)
	}
}
