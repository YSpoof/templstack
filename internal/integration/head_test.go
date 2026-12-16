package integration

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/render/rendertest"
)

// headDigest finds the head digest on the script element, which carries
// the request's nonce under the policy, the visitor's tag of a signed-in
// page, and on every page the content names of exprs.js and pages.js.
var headDigest = regexp.MustCompile(render.RuntimeScriptPattern + `(?: nonce="[A-Za-z0-9]+")? data-templstack-token="[A-Z2-7]{26}" data-templstack-build="[0-9a-f]{24}" data-templstack-head="([0-9a-f]{24})"(?: data-templstack-frame="[0-9a-f]{32}")?(?: data-templstack-visitor="[0-9a-f]{16}")? data-templstack-exprs="exprs-[0-9a-f]{24}\.js" data-templstack-pages="pages-[0-9a-f]{24}\.js"></script>`)

// digestOf returns the head digest of the page at path.
func digestOf(t *testing.T, server *httptest.Server, path string) string {
	t.Helper()
	_, body := request(t, server, http.MethodGet, path)
	m := headDigest.FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("%s: no head digest on the script element in\n%s", path, body)
	}
	return m[1]
}

// TestHeadDigests: under the policy, every page and error page inside the
// root layout, /styled with its stylesheet too, shares one head digest, so
// the browser shows one in place of another; the bare print page, with a
// document of its own, has another.
func TestHeadDigests(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(app())
	defer server.Close()
	member := httptest.NewServer(signedIn(app(), signInAs(t, "ada")[1]))
	defer member.Close()

	shared := digestOf(t, server, "/")
	// Scenario "Head digest": two renders whose preload links carry
	// different nonces share the digest.
	preloadNonce := regexp.MustCompile(`<link rel="modulepreload" href="/_templstack/runtime-[0-9a-f]{24}/[A-Za-z]+\.js" nonce="([A-Za-z0-9]+)">`)
	_, one := request(t, server, http.MethodGet, "/")
	_, two := request(t, server, http.MethodGet, "/")
	if a, b := preloadNonce.FindStringSubmatch(one), preloadNonce.FindStringSubmatch(two); a == nil || b == nil || a[1] == b[1] || digestOf(t, server, "/") != shared {
		t.Errorf("preload links with a nonce of their own render: %v, %v", a, b)
	}
	check := func(server *httptest.Server, path string) {
		if got := digestOf(t, server, path); got != shared {
			t.Errorf("%s: head digest %s, want %s, the one of the root layout", path, got, shared)
		}
	}
	for _, path := range everyPage.signedOut {
		if path != "/print" {
			check(server, path)
		}
	}
	for _, path := range everyPage.signedIn {
		check(member, path)
	}
	if digestOf(t, server, "/print") == shared {
		t.Error("/print: the bare page has the root layout's head digest")
	}
}

// TestHeadRegion: the root layout's title and description, and those of an
// error page's ui.Head over them, are in the head region at the end of the
// head, between two markers that carry the page's token.
func TestHeadRegion(t *testing.T) {
	server := httptest.NewServer(Handler())
	defer server.Close()
	const site = " · templstack example"
	const description = `<meta name="description" content="A templstack example: pages, signals and shards on templ.">`
	for path, want := range map[string]string{
		"/":              "<title>templstack example</title>" + description,
		"/posts/missing": description + "<title>No such post" + site + "</title>",
	} {
		_, body := request(t, server, http.MethodGet, path)
		token := regexp.MustCompile(`data-templstack-token="([A-Z2-7]{26})"`).FindStringSubmatch(body)
		if token == nil {
			t.Fatalf("%s: no token in %s", path, body)
		}
		region := "<!--ts^ " + token[1] + "-->" + want + "<!--/ts^ " + token[1] + "--></head>"
		if !strings.Contains(body, region) || strings.Count(body, "<title>") != 1 || strings.Count(body, `name="description"`) != strings.Count(want, `name="description"`) {
			t.Errorf("%s: no region %s in\n%s", path, region, body)
		}
	}
}

// TestBarePage: /print writes its own document, with no layout, loads the
// runtime itself, and its title moves into the head region at the end of
// its head.
func TestBarePage(t *testing.T) {
	emptyTasks(t)
	addTitle("Print me")
	server := httptest.NewServer(Handler())
	defer server.Close()
	response, body := fetch(t, server, http.MethodGet, "/print")
	body = rendertest.MaskTokens(body)
	checkTokens(t, "/print", body)
	for _, want := range []string{
		"<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><link rel=\"modulepreload\" ",
		`/runtime.js" data-templstack-token="` + T + `"`,
		// The title moved into the head region, at the end of the head.
		`></script><!--ts^ ` + T + `--><title>Todo list</title><!--/ts^ ` + T + `--></head>`,
		`<ul class="print-tasks"><li data-ts-`,
		`☐ Print me</li></ul>`,
	} {
		if response.StatusCode != http.StatusOK || !strings.Contains(body, want) {
			t.Errorf("/print: status %d, does not hold %s:\n%s", response.StatusCode, want, body)
		}
	}
	if strings.Contains(body, "<nav") || strings.Contains(body, "<main>") {
		t.Errorf("/print holds the root layout:\n%s", body)
	}
}
