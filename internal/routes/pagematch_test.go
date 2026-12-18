package routes_test

import (
	"cmp"
	"encoding/json/v2"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The browser decides whether a link leads to a page of the application by
// matching its path against the registered page patterns (matchesPage in
// browser/navigateRules.js), with the cases of browser/testdata/pagematch.json.
// This test asks the real generated handler the same question: for each
// distinct pattern list of the file it generates a route tree with exactly
// those pages, builds a program with the handlers, serves it, and sends each
// case's path as a raw request line (so //about and %2F reach the handler as
// a browser would send them). Three trees are built per list: one with string
// parameters and one with int parameters, whose page addresses end without
// a slash, and one with string parameters whose addresses end in one
// (//templstack:slash). The browser's matcher leaves one final slash out,
// so it agrees with both: the server redirects the other form of a page's
// address with 308 to the tree's form, which ask follows.

// pageMatchFile is the browser's table. TEMPLSTACK_PAGEMATCH names another copy,
// such as a newer one from another checkout, to check against this router.
var pageMatchFile = cmp.Or(os.Getenv("TEMPLSTACK_PAGEMATCH"), "../../browser/testdata/pagematch.json")

// matchCase is one case of the file. Server and ServerInt are optional
// additions that say what the handler answers when that is not the default
// (page for a page, notFound for the rest): page, notFound, redirect or
// badRequest. The file need not have them; when it does, they are checked.
type matchCase struct {
	Patterns  []string `json:"patterns"`
	Path      string   `json:"path"`
	Page      bool     `json:"page"`
	Server    string   `json:"server"`
	ServerInt string   `json:"serverInt"`
	// Rest marks a case whose patterns hold a rest pattern, {...}.
	Rest bool `json:"rest"`
	// Never marks a case whose patterns hold an entry starting with !.
	Never bool `json:"never"`
}

// Answers of the handler, as classified by answer.
const (
	answerPage       = "page"
	answerNotFound   = "notFound"
	answerRedirect   = "redirect"
	answerBadRequest = "badRequest"
	answerHandler    = "handler" // an endpoint answered, not a page
)

// notExpressible lists patterns, by pattern list, that no route tree can
// hold: a file or directory name in a route tree may only use letters,
// digits, '-', '_', '.' and '~' (TestSegmentCharacters), and a space or a
// percent sign is not one. The browser matches them, the server has no such
// page, and the test pins the server's answer for the path the case asks
// about instead of skipping the case.
var notExpressible = map[string]string{
	"/a%20b in /,/about,/posts,/posts/{},/posts/{}/comments/{},/café,/a b": answerNotFound,
	"/%E0%A4%A in /%E0%A4%A": answerBadRequest, // net/http refuses a malformed escape before any handler
}

// refusedValues pins the cases where the browser takes the path for a page,
// as {} and {...} match any segment, but the handler answers not found: a
// string or rest parameter whose decoded value holds a slash, a backslash or
// a NUL byte names no page. The browser then loads the path as a document
// and meets the same answer.
var refusedValues = map[string]string{
	"/posts/a%2Fb in /,/about,/posts,/posts/{},/posts/{}/comments/{},/café,/a b": answerNotFound,
	"/files/a%2Fb in /files/{...}":       answerNotFound,
	"/files/a%2Fb/c%2Fd in /files/{...}": answerNotFound,
}

// notExpressibleLists pins, with the reason, the pattern lists of the table
// that no route tree can give: generation refuses the tree, so their cases
// run against no handler. The test checks that this is exactly the set of
// such lists in the table, so a new one fails until someone looks at it.
var notExpressibleLists = map[string]string{
	"/files/{},!/files/{}": "a ! entry equal to a page pattern: a page and a handler cannot share a URL",
	"/posts/{},!/posts/{}": "a ! entry equal to a page pattern: a page and a handler cannot share a URL",
}

// unexpressibleList reports whether no route tree gives patterns: a !
// entry equals a page pattern, so the handler it stands for and the page
// would share a URL.
func unexpressibleList(patterns []string) bool {
	return slices.ContainsFunc(patterns, func(p string) bool {
		return strings.HasPrefix(p, "!") && slices.Contains(patterns, p[1:])
	})
}

// redirected pins the paths the handler redirects instead of answering,
// with the target. All of them are not pages for the browser too, which
// then loads them as documents and meets the same redirect.
var redirected = map[string]string{
	"//about":       "/about",
	"/files//a":     "/files/a",
	"/files/a//b":   "/files/a/b",
	"/posts//files": "/posts/files",
}

// intDisagreements lists the cases where the browser's answer (a page, since
// {} matches any segment) and the answer of a handler with int parameters
// differ by design: a segment that is not an int in canonical form gets the
// not-found page, rendered by the application. They are pinned exactly.
var intDisagreements = []string{
	"/%7B%7D in /{}",
	"/a/b in /{},/{}/{}",
	"/posts/%7B%7D in /,/about,/posts,/posts/{},/posts/{}/comments/{},/café,/a b",
	"/posts/abc in /,/about,/posts,/posts/{},/posts/{}/comments/{},/café,/a b",
	"/x in /{}",
	"/api/x in /{...},!/api/{},/api/docs", // the endpoint's int parameter: a plain 404
}

// slashDisagreements pins the cases where the tree with //templstack:slash
// answers otherwise than the browser says: a file-like page keeps its
// address without a slash there, and the slash form is not found; the
// browser fetches it in place and shows the not-found page.
var slashDisagreements = map[string]string{
	"/about.v2/ in /about.v2": answerNotFound,
}

func caseKey(c matchCase) string { return c.Path + " in " + strings.Join(c.Patterns, ",") }

func listKey(patterns []string) string { return strings.Join(patterns, "\n") }

func TestPageMatchAgreesWithTheHandler(t *testing.T) {
	data, err := os.ReadFile(pageMatchFile)
	if err != nil {
		t.Fatalf("the browser's cases are missing, so agreement between the browser's matcher and the router cannot be checked: %v", err)
	}
	var cases []matchCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatalf("%s: %v", pageMatchFile, err)
	}
	if len(cases) == 0 {
		t.Fatalf("%s holds no cases", pageMatchFile)
	}
	// The table may hold entries starting with !, paths that are never
	// pages; these cases add some on the Go side, whether it does or not.
	cases = append(cases, notPageCases...)
	// The rest cases must include a rest page beside a more specific
	// static page, so the handler's two patterns for a rest page and the
	// mux's preference for the static one are checked against the browser.
	if !slices.ContainsFunc(cases, func(c matchCase) bool {
		return c.Rest && slices.ContainsFunc(c.Patterns, func(p string) bool { return strings.HasSuffix(p, "/{...}") }) &&
			slices.ContainsFunc(c.Patterns, func(p string) bool { return !strings.Contains(p, "{") && p != "/" })
	}) {
		t.Errorf("%s has no rest case with a static page beside the rest page", pageMatchFile)
	}

	// Lists no tree can give are pinned; their cases are counted, not run.
	unexpressible := map[string]bool{}
	for _, c := range cases {
		if unexpressibleList(c.Patterns) {
			unexpressible[strings.Join(c.Patterns, ",")] = true
		}
	}
	for key := range unexpressible {
		if notExpressibleLists[key] == "" {
			t.Errorf("no route tree gives the patterns %s: pin them in notExpressibleLists with the reason", key)
		}
	}
	for key := range notExpressibleLists {
		if !unexpressible[key] {
			// An older copy of the table: logged, so a stale pin is seen.
			t.Logf("notExpressibleLists pins %s, which this table does not hold", key)
		}
	}
	pinnedCases := 0

	// One tree per distinct pattern list and kind of parameter.
	var lists [][]string
	hosts := map[string]string{} // list key -> host prefix
	for _, c := range cases {
		if unexpressible[strings.Join(c.Patterns, ",")] {
			continue
		}
		if _, ok := hosts[listKey(c.Patterns)]; !ok {
			hosts[listKey(c.Patterns)] = "l" + strconv.Itoa(len(lists))
			lists = append(lists, c.Patterns)
		}
	}
	scratch, err := filepath.Abs(filepath.Join("testdata", "tmp-pagematch-"+strconv.Itoa(os.Getpid())))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(scratch); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(scratch); err != nil {
			t.Error(err)
		}
	})
	// The generator refuses every pinned list.
	for key := range unexpressible {
		_, err := writeTree(t, filepath.Join(scratch, "refused"), "refused", strings.Split(key, ","), "string", false)
		if err == nil || !strings.Contains(err.Error(), "a page and a handler cannot share a URL") {
			t.Errorf("patterns %s: generation gives %v, want the refusal of a page and a handler on one URL", key, err)
		}
		if err := os.RemoveAll(filepath.Join(scratch, "refused")); err != nil {
			t.Fatal(err)
		}
	}
	var servedHosts []string
	for i, patterns := range lists {
		for _, kind := range []struct {
			suffix, typ string
			slash       bool
		}{{"s", "string", false}, {"i", "int", false}, {"z", "string", true}} {
			host := "l" + strconv.Itoa(i) + kind.suffix
			generateTree(t, filepath.Join(scratch, host), host, patterns, kind.typ, kind.slash)
			servedHosts = append(servedHosts, host)
		}
	}
	addr := startProgram(t, scratch, servedHosts)

	agree, byDesign := 0, 0
	var intDifferent []string
	never := 0
	for _, c := range cases {
		if unexpressible[strings.Join(c.Patterns, ",")] {
			pinnedCases++
			continue
		}
		if c.Never {
			never++
		}
		host := hosts[listKey(c.Patterns)]
		key := caseKey(c)
		strict := ask(t, addr, host+"s", c.Path)
		withInt := ask(t, addr, host+"i", c.Path)
		slashed := ask(t, addr, host+"z", c.Path)

		// The handler's answer is compared with the table directly: a page
		// where the browser takes the path for a page, anything else where it
		// does not. Only the pinned exceptions differ.
		if c.Page && redirected[c.Path] != "" {
			t.Errorf("%s: the table says page for a path the handler redirects", key)
		}
		if target := redirected[c.Path]; target != "" && (strict.answer != answerRedirect || strict.location != target) {
			t.Errorf("%s: the handler answers %s to %q, want a redirect to %q", key, strict.answer, strict.location, target)
		}
		pinned := cmp.Or(notExpressible[key], refusedValues[key])
		// The tree with //templstack:slash agrees too; its redirect of
		// another spelling goes to the address in its form.
		if target := redirected[c.Path]; target != "" && (slashed.answer != answerRedirect || slashed.location != target && slashed.location != target+"/") {
			t.Errorf("%s: the slash tree answers %s to %q, want a redirect to %q or %q", key, slashed.answer, slashed.location, target, target+"/")
		}
		switch want := cmp.Or(slashDisagreements[key], pinned); {
		case want != "" && slashed.answer != want:
			t.Errorf("%s: the slash tree answers %s, pinned %s", key, slashed.answer, want)
		case want == "" && (slashed.answer == answerPage) != c.Page:
			t.Errorf("%s: the slash tree answers %s, the browser says page: %v", key, slashed.answer, c.Page)
		}
		special := pinned != ""
		switch isPage := strict.answer == answerPage; {
		case special && strict.answer != pinned:
			t.Errorf("%s: the handler answers %s, pinned %s", key, strict.answer, pinned)
			continue
		case special:
			byDesign++
		case isPage != c.Page:
			t.Errorf("%s: the handler answers %s, the browser says page: %v", key, strict.answer, c.Page)
			continue
		default:
			agree++
		}
		if c.Server != "" && c.Server != strict.answer {
			t.Errorf("%s: the file says the server answers %s, it answers %s", key, c.Server, strict.answer)
		}

		// With int parameters the answer is the same, except that a page or
		// an endpoint whose parameter is not an int in canonical form is not
		// found.
		if withInt.answer != strict.answer {
			if strict.answer != answerPage && strict.answer != answerHandler || withInt.answer != answerNotFound {
				t.Errorf("%s: int parameters answer %s, string parameters %s", key, withInt.answer, strict.answer)
			}
			intDifferent = append(intDifferent, key)
		}
		if c.ServerInt != "" && c.ServerInt != withInt.answer {
			t.Errorf("%s: the file says int parameters answer %s, they answer %s", key, c.ServerInt, withInt.answer)
		}
	}
	// Every difference must be pinned; a pin the table does not reach is
	// logged, for an older copy of the table.
	for _, key := range intDifferent {
		if !slices.Contains(intDisagreements, key) {
			t.Errorf("%s: int parameters answer otherwise than string parameters; pin it in intDisagreements if that is by design", key)
		}
	}
	for _, key := range intDisagreements {
		if !slices.Contains(intDifferent, key) {
			t.Logf("intDisagreements pins %s, which this table does not reach", key)
		}
	}
	t.Logf("%d cases: %d agree with the browser, %d are pinned differences of the pattern syntax, %d differ with int parameters by design, "+
		"%d of a list no tree gives; %d never cases of the table ran against handlers",
		len(cases), agree, byDesign, len(intDifferent), pinnedCases, never)
}

// notPageCases are cases with ! entries, paths that are never pages: an
// endpoint serves them, more specific than a page pattern that covers them.
var notPageCases = []matchCase{
	{Patterns: []string{"/posts/{}", "!/posts/feed"}, Path: "/posts/feed", Page: false},
	{Patterns: []string{"/posts/{}", "!/posts/feed"}, Path: "/posts/7", Page: true},
	{Patterns: []string{"/files/{...}", "!/files/raw/{...}"}, Path: "/files/raw", Page: false},
	{Patterns: []string{"/files/{...}", "!/files/raw/{...}"}, Path: "/files/raw/a/b", Page: false},
	{Patterns: []string{"/files/{...}", "!/files/raw/{...}"}, Path: "/files/rawx", Page: true},
	{Patterns: []string{"/files/{...}", "!/files/raw/{...}"}, Path: "/files/a/raw", Page: true},
}

// matchesPattern reports whether path matches a pattern of the page list,
// as the browser's matcher reads it: segments compared decoded, {} one
// non-empty segment, a last {...} none or more non-empty segments.
func matchesPattern(pattern, path string) bool {
	split := func(p string) []string {
		if p == "/" {
			return nil
		}
		return strings.Split(p[1:], "/")
	}
	want, got := split(pattern), split(path)
	for i, s := range got {
		if v, err := url.PathUnescape(s); err == nil {
			got[i] = v
		}
	}
	if n := len(want); n > 0 && want[n-1] == "{...}" {
		if len(got) < n-1 || slices.Contains(got[n-1:], "") {
			return false
		}
		want, got = want[:n-1], got[:n-1]
	}
	if len(want) != len(got) {
		return false
	}
	for i := range want {
		if want[i] == "{}" && got[i] == "" || want[i] != "{}" && want[i] != got[i] {
			return false
		}
	}
	return true
}
