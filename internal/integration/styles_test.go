package integration

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

var (
	stylesLink    = regexp.MustCompile(`<link rel="stylesheet" href="(/_templstack/styles-[0-9a-f]{24}\.css)">`)
	inlineStyle   = regexp.MustCompile(`<style|\sstyle=`)
	runtimeScript = regexp.MustCompile(render.RuntimeScriptPattern)
)

// TestStyles: every page inside the root layout links the one built
// stylesheet, before the runtime; no page, the bare one included, holds a
// <style> element or a style attribute, which the policy would refuse; and
// the file holds the rules of /styled's classes, of the layout and of the
// runtime's marks.
func TestStyles(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(app())
	defer server.Close()
	member := httptest.NewServer(signedIn(app(), signInAs(t, "ada")[1]))
	defer member.Close()

	hrefs := map[string]bool{}
	check := func(server *httptest.Server, path string) {
		_, body := request(t, server, http.MethodGet, path)
		if inlineStyle.MatchString(body) {
			t.Errorf("%s holds an inline style:\n%s", path, body)
		}
		links := stylesLink.FindAllStringSubmatchIndex(body, -1)
		if path == "/print" {
			if len(links) != 0 {
				t.Errorf("/print links a stylesheet")
			}
			return
		}
		if len(links) != 1 || !runtimeScript.MatchString(body[links[0][1]:]) {
			t.Errorf("%s: want one stylesheet link before the runtime in\n%s", path, body)
			return
		}
		hrefs[body[links[0][2]:links[0][3]]] = true
	}
	for _, path := range everyPage.signedOut {
		check(server, path)
	}
	for _, path := range everyPage.signedIn {
		check(member, path)
	}
	if len(hrefs) != 1 {
		t.Fatalf("the pages link %d stylesheets, want one: %v", len(hrefs), hrefs)
	}

	for href := range hrefs {
		status, css := request(t, server, http.MethodGet, href)
		if status != http.StatusOK {
			t.Fatalf("%s: status %d", href, status)
		}
		for _, rule := range []string{
			`.border-\[\#e8590c\]{border-color:#e8590c}`, `.p-4{`, `.bg-sky-100{`, `.rounded-lg{`,
			`.card{border:1px solid #8884;`, `li.done{text-decoration:line-through}`,
			`a[data-templstack-pending]:after{content:" …"}`, `.sections a[aria-current=page]{font-weight:700}`,
		} {
			if !strings.Contains(css, rule) {
				t.Errorf("the stylesheet lacks %s", rule)
			}
		}
	}
}
