package handlertest_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/linked"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/linked/links"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/linked/shared"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/linked/tags"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/linkroot"
	rootlinks "github.com/yspoof/templstack/internal/routes/testdata/golden/linkroot/links"
	tailslinks "github.com/yspoof/templstack/internal/routes/testdata/golden/tails/links"
	"github.com/yspoof/templstack/internal/routes/testdata/kinds"
	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

type linkCase struct {
	link templ.SafeURL
	body string // what the page or endpoint renders with the values
}

// TestLinks requests every typed link of the trees linked and linkroot from
// the tree's own handler: each reaches its page or endpoint, whose body
// shows that the values arrived unchanged, spaces, %, ?, # and non-ASCII
// letters included. Each link is its own canonical spelling: the handler
// answers it with no redirect.
func TestLinks(t *testing.T) {
	const odd = "a b%?#é" // every character a segment must escape
	green, n, code := kinds.Color("green"), 0, shared.Code("A B%?#É")
	lang := odd
	follow(t, linked.Handler(), []linkCase{
		{links.Home(), "Home"},
		{links.Post(linked.Slug("olá mundo%?#")), "Post olá mundo%?#"},
		{links.Docs(nil), "Docs nil"},
		{links.Docs(&lang), "Docs " + odd},
		{links.Files(), "Files 0 []"},
		{links.Files(odd, "x", "ü"), "Files 3 [" + odd + "|x|ü]"},
		{links.PostsIndex(), "posts.Index"},
		{links.PostsPost(-7), "posts.Post -7"},
		{links.UsersUserProfile(odd), "user.Profile"},
		{links.UsersUserLikes(odd), "user.Likes " + odd},
		{links.Pricing(), "marketing.Pricing"},
		{links.ColorsShade(nil), "colors.Shade nil"},
		{links.ColorsShade(&green), "colors.Shade green"},
		{links.ColorsMix(kinds.Color("red")), "colors.Mix red"},
		{links.TagsTag(tags.Name(odd)), "tags.Tag " + odd},
		{links.TagsKindItem(links.T(odd), tags.Name("x")), "kind.Item " + odd + " x"},
		{links.CodesCode(nil), "codes.Code nil"},
		{links.CodesCode(&code), "codes.Code " + string(code)},
		{links.PagesList(nil), "pages.List nil"},
		{links.PagesList(&n), "pages.List 0"},
		{links.ApiPing(), "api.Ping"},
		{links.ApiAny(), "api.Any GET"},
		{links.ApiItemsItem(odd), "items.Item " + odd + " []"},
		{links.ApiItemsItem(odd, "x y", "é"), "items.Item " + odd + " [x y|é]"},
		{links.TagsTag(tags.Name(`a/b\c`)), `tags.Tag a/b\c`},
		{links.Post(linked.Slug(`a/b\c`)), `Post a/b\c`},
		{links.UsersUserLikes("a+b;c,d"), "user.Likes a+b;c,d"},
		{links.Files("a+b", "c;d,e"), "Files 2 [a+b|c;d,e]"},
		{links.TagsTag(tags.Name("a+b;c,d")), "tags.Tag a+b;c,d"},
		// One segment: not the browser files, which are matched on segments.
		{links.Post(linked.Slug("_templstack/x")), "Post _templstack/x"},
	})
	if got, want := links.UsersUserLikes("a b?#%é"), templ.SafeURL("/users/a%20b%3F%23%25%C3%A9/likes"); got != want {
		t.Errorf("escaped link %q, want %q", got, want)
	}
	follow(t, linkroot.Handler(), []linkCase{
		{rootlinks.Home(), "home []"},
		{rootlinks.Home(odd, "x"), "home [" + odd + "|x]"},
	})
}

// follow requests each link as a server reads the request line.
func follow(t *testing.T, h http.Handler, cases []linkCase) {
	t.Helper()
	for _, c := range cases {
		u, err := url.ParseRequestURI(string(c.link))
		if err != nil || !strings.HasPrefix(string(c.link), "/") || u.RawQuery != "" || u.Fragment != "" {
			t.Errorf("link %q is not a path (%v)", c.link, err)
			continue
		}
		r := httptest.NewRequest("GET", "/", nil)
		r.URL = u
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != 200 || rec.Body.String() != c.body {
			t.Errorf("GET %s: %d %q, want 200 %q", c.link, rec.Code, rec.Body.String(), c.body)
		}
	}
}

// failing is a TextMarshaler whose MarshalText fails.
type failing struct{}

func (failing) MarshalText() ([]byte, error) { return nil, errors.New("no text") }

func (*failing) UnmarshalText([]byte) error { return nil }

// TestLinkPanics: a value the page refuses makes no link: the function
// panics, naming itself and the parameter.
func TestLinkPanics(t *testing.T) {
	for _, c := range []struct {
		name, want string
		link       func() templ.SafeURL
	}{
		{"empty string", `UsersUserLikes: parameter user is "" (escaped), which names no page`, func() templ.SafeURL { return links.UsersUserLikes("") }},
		{"dot", `UsersUserLikes: parameter user is "." (escaped), which names no page`, func() templ.SafeURL { return links.UsersUserLikes(".") }},
		{"dot dot", `UsersUserLikes: parameter user is ".." (escaped), which names no page`, func() templ.SafeURL { return links.UsersUserLikes("..") }},
		{"slash", `UsersUserLikes: parameter user is "a%2Fb" (escaped), which names no page`, func() templ.SafeURL { return links.UsersUserLikes("a/b") }},
		{"backslash", `UsersUserLikes: parameter user is "a%5Cb" (escaped), which names no page`, func() templ.SafeURL { return links.UsersUserLikes(`a\b`) }},
		{"NUL", `UsersUserLikes: parameter user is "a%00b" (escaped), which names no page`, func() templ.SafeURL { return links.UsersUserLikes("a\x00b") }},
		{"optional string", `Docs: parameter lang is ".." (escaped), which names no page`, func() templ.SafeURL { dots := ".."; return links.Docs(&dots) }},
		{"rest value", `Files: parameter path is "" (escaped), which names no page`, func() templ.SafeURL { return links.Files("a", "") }},
		{"endpoint rest value", `ApiItemsItem: parameter rest is "x%2Fy" (escaped), which names no page`, func() templ.SafeURL { return links.ApiItemsItem("a", "x/y") }},
		{"root rest value", `Home: parameter path is "." (escaped), which names no page`, func() templ.SafeURL { return rootlinks.Home(".") }},
		{"empty text", `TagsTag: parameter name is ""`, func() templ.SafeURL { return links.TagsTag(tags.Name("")) }},
		{"dot dot text", `Post: parameter slug is ".."`, func() templ.SafeURL { return links.Post(linked.Slug("..")) }},
		{"MarshalText fails", `TagsTag: parameter name: no text`, func() templ.SafeURL { return links.TagsTag(failing{}) }},
		{"text UnmarshalText refuses", `TagsTag: parameter name is "` + strings.Repeat("x", 21) + `", which its UnmarshalText refuses`,
			func() templ.SafeURL { return links.TagsTag(tags.Name(strings.Repeat("x", 21))) }},
		{"text of a root type UnmarshalText refuses", `Post: parameter slug is "ABC", which its UnmarshalText refuses`,
			func() templ.SafeURL { return links.Post(linked.Slug("ABC")) }},
		{"optional text UnmarshalText refuses", `CodesCode: parameter c is "abc", which its UnmarshalText refuses`,
			func() templ.SafeURL { lower := shared.Code("abc"); return links.CodesCode(&lower) }},
		{"literal sibling", `Post: parameter slug gives the URL "/docs"`, func() templ.SafeURL { return links.Post(linked.Slug("docs")) }},
		{"literal sibling of a rest", `Files: parameter path gives the URL "/files/new"`, func() templ.SafeURL { return tailslinks.Files("new") }},
		{"browser files", `Post: parameter slug gives the URL "/_templstack"`, func() templ.SafeURL { return links.Post(linked.Slug("_templstack")) }},
		{"slash alone text", `TagsTag: parameter name is "/"`, func() templ.SafeURL { return links.TagsTag(tags.Name("/")) }},
		{"browser files by a root rest", `Home: parameter path gives the URL "/_templstack"`, func() templ.SafeURL { return rootlinks.Home("_templstack") }},
		{"browser files below", `Home: parameter path gives the URL "/_templstack/x"`, func() templ.SafeURL { return rootlinks.Home("_templstack", "x") }},
		{"literal sibling of an optional", `Docs: parameter lang gives the URL "/docs/intro"`, func() templ.SafeURL { intro := "intro"; return tailslinks.Docs(&intro) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			defer func() {
				msg, _ := recover().(string)
				if !strings.HasPrefix(msg, c.want) {
					t.Errorf("panic %q, want one starting with %q", msg, c.want)
				}
			}()
			got := c.link()
			t.Errorf("no panic: %q", got)
		})
	}
}

// TestLinkOKs: the companion of each link takes the values of every case of
// TestLinkPanics without a panic and reports them refused, and gives the
// link's URL for the values of TestLinks.
func TestLinkOKs(t *testing.T) {
	for _, c := range []struct {
		name, want string
		link       func() (templ.SafeURL, bool)
	}{
		{"empty string", `UsersUserLikes: parameter user is "" (escaped), which names no page`, func() (templ.SafeURL, bool) { return links.UsersUserLikesOK("") }},
		{"dot", `UsersUserLikes: parameter user is "." (escaped), which names no page`, func() (templ.SafeURL, bool) { return links.UsersUserLikesOK(".") }},
		{"dot dot", `UsersUserLikes: parameter user is ".." (escaped), which names no page`, func() (templ.SafeURL, bool) { return links.UsersUserLikesOK("..") }},
		{"slash", `UsersUserLikes: parameter user is "a%2Fb" (escaped), which names no page`, func() (templ.SafeURL, bool) { return links.UsersUserLikesOK("a/b") }},
		{"backslash", `UsersUserLikes: parameter user is "a%5Cb" (escaped), which names no page`, func() (templ.SafeURL, bool) { return links.UsersUserLikesOK(`a\b`) }},
		{"NUL", `UsersUserLikes: parameter user is "a%00b" (escaped), which names no page`, func() (templ.SafeURL, bool) { return links.UsersUserLikesOK("a\x00b") }},
		{"optional string", `Docs: parameter lang is ".." (escaped), which names no page`, func() (templ.SafeURL, bool) { dots := ".."; return links.DocsOK(&dots) }},
		{"rest value", `Files: parameter path is "" (escaped), which names no page`, func() (templ.SafeURL, bool) { return links.FilesOK("a", "") }},
		{"endpoint rest value", `ApiItemsItem: parameter rest is "x%2Fy" (escaped), which names no page`, func() (templ.SafeURL, bool) { return links.ApiItemsItemOK("a", "x/y") }},
		{"root rest value", `Home: parameter path is "." (escaped), which names no page`, func() (templ.SafeURL, bool) { return rootlinks.HomeOK(".") }},
		{"empty text", `TagsTag: parameter name is ""`, func() (templ.SafeURL, bool) { return links.TagsTagOK(tags.Name("")) }},
		{"dot dot text", `Post: parameter slug is ".."`, func() (templ.SafeURL, bool) { return links.PostOK(linked.Slug("..")) }},
		{"MarshalText fails", `TagsTag: parameter name: no text`, func() (templ.SafeURL, bool) { return links.TagsTagOK(failing{}) }},
		{"text UnmarshalText refuses", `TagsTag: parameter name is "` + strings.Repeat("x", 21) + `", which its UnmarshalText refuses`,
			func() (templ.SafeURL, bool) { return links.TagsTagOK(tags.Name(strings.Repeat("x", 21))) }},
		{"text of a root type UnmarshalText refuses", `Post: parameter slug is "ABC", which its UnmarshalText refuses`,
			func() (templ.SafeURL, bool) { return links.PostOK(linked.Slug("ABC")) }},
		{"optional text UnmarshalText refuses", `CodesCode: parameter c is "abc", which its UnmarshalText refuses`,
			func() (templ.SafeURL, bool) { lower := shared.Code("abc"); return links.CodesCodeOK(&lower) }},
		{"literal sibling", `Post: parameter slug gives the URL "/docs"`, func() (templ.SafeURL, bool) { return links.PostOK(linked.Slug("docs")) }},
		{"literal sibling of a rest", `Files: parameter path gives the URL "/files/new"`, func() (templ.SafeURL, bool) { return tailslinks.FilesOK("new") }},
		{"browser files", `Post: parameter slug gives the URL "/_templstack"`, func() (templ.SafeURL, bool) { return links.PostOK(linked.Slug("_templstack")) }},
		{"slash alone text", `TagsTag: parameter name is "/"`, func() (templ.SafeURL, bool) { return links.TagsTagOK(tags.Name("/")) }},
		{"browser files by a root rest", `Home: parameter path gives the URL "/_templstack"`, func() (templ.SafeURL, bool) { return rootlinks.HomeOK("_templstack") }},
		{"browser files below", `Home: parameter path gives the URL "/_templstack/x"`, func() (templ.SafeURL, bool) { return rootlinks.HomeOK("_templstack", "x") }},
		{"literal sibling of an optional", `Docs: parameter lang gives the URL "/docs/intro"`, func() (templ.SafeURL, bool) { intro := "intro"; return tailslinks.DocsOK(&intro) }},
	} {
		if got, ok := c.link(); ok || got != "" {
			t.Errorf("%s: %q %v, want refused", c.name, got, ok)
		}
	}
	green, lang, code := kinds.Color("green"), "a b%?#é", shared.Code("A")
	for _, c := range []struct {
		want templ.SafeURL
		ok   func() (templ.SafeURL, bool)
	}{
		{links.Post(linked.Slug("olá")), func() (templ.SafeURL, bool) { return links.PostOK(linked.Slug("olá")) }},
		{links.Docs(&lang), func() (templ.SafeURL, bool) { return links.DocsOK(&lang) }},
		{links.Files("a", "b"), func() (templ.SafeURL, bool) { return links.FilesOK("a", "b") }},
		{links.ColorsShade(&green), func() (templ.SafeURL, bool) { return links.ColorsShadeOK(&green) }},
		{links.TagsKindItem(links.T("x"), tags.Name("y")), func() (templ.SafeURL, bool) { return links.TagsKindItemOK(links.T("x"), tags.Name("y")) }},
		{links.CodesCode(&code), func() (templ.SafeURL, bool) { return links.CodesCodeOK(&code) }},
		{links.PostsPost(-7), func() (templ.SafeURL, bool) { return links.PostsPostOK(-7) }},
	} {
		if got, ok := c.ok(); !ok || got != c.want {
			t.Errorf("%q %v, want %q", got, ok, c.want)
		}
	}
}

// panickingText is a path value whose MarshalText panics: the companion
// does not hide a panic that is not the link's refusal.
type panickingText struct{}

func (panickingText) MarshalText() ([]byte, error) { panic("MarshalText broke") }
func (*panickingText) UnmarshalText([]byte) error  { return nil }

func TestLinkOKKeepsOtherPanics(t *testing.T) {
	defer func() {
		if r := recover(); r != "MarshalText broke" {
			t.Errorf("recovered %v", r)
		}
	}()
	links.TagsTagOK(panickingText{})
	t.Error("no panic")
}
