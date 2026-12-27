package uitest

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// The runtime reads what a page announces from its own script elements in
// the document's tree (browser/ownScript.js ownScripts): a start tag of the
// runtime's script shown as text, in a comment or in a template's content is
// none of them, so what NavigateFrom sends is not read from it.
func TestShownOfSkipsWhatABrowserReadsAsText(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	from := c.Get("/signin")
	tag, digest := runtimeTagOf(t, from)
	sample := strings.Replace(tag, digest, "0000", 1)
	for name, shown := range map[string]string{
		"xmp":      "<xmp>" + sample + "</script></xmp>",
		"textarea": "<textarea>" + sample + "</script></textarea>",
		"noscript": "<noscript>" + sample + "</script></noscript>",
		"comment":  "<!-- " + sample + "</script> -->",
		"template": "<template>" + sample + "</script></template>",
	} {
		t.Run(name, func(t *testing.T) {
			page := *from
			page.Body = strings.Replace(from.Body, "<body>", "<body>"+shown, 1)
			if page.Body == from.Body {
				t.Fatal("the page has no <body>")
			}
			c.With(t).NavigateFrom(&page, "/welcome")
			if got := s.last().Header.Values("X-Templstack-Head"); len(got) != 1 || got[0] != digest {
				t.Errorf("X-Templstack-Head %q, want %q: the tag shown as text was read as a script element", got, digest)
			}
		})
	}
}

// runtimeTagOf returns the start tag of the runtime's script element of
// page, which ui.Scripts wrote, and the head digest it announces.
func runtimeTagOf(t *testing.T, page *Answer) (tag, digest string) {
	t.Helper()
	tags := regexp.MustCompile(render.RuntimeScriptPattern+`[^>]*>`).FindAllString(page.Body, -1)
	if len(tags) != 1 || headTag.FindString(tags[0]) == "" {
		t.Fatalf("no one runtime script element with a head digest: %q", tags)
	}
	return tags[0], headTag.FindStringSubmatch(tags[0])[1]
}

// Only the elements of the running runtime's own URL count, however they are
// written: the plain runtime beside ui.Scripts's changes nothing, and an
// element of the same URL that carries a head digest too makes none count
// (browser/ownScript.js soleCarrier).
func TestShownOfReadsTheRuntimesOwnURL(t *testing.T) {
	s := newSpy()
	c := New(t, s)
	from := c.Get("/signin")
	tag, digest := runtimeTagOf(t, from)
	url := regexp.MustCompile(`src="([^"]*)"`).FindStringSubmatch(tag)[1]
	for name, tc := range map[string]struct {
		planted string
		want    []string
	}{
		"the plain runtime":                  {render.PlainRuntimeScriptStart + ` data-templstack-head="0000"></script>`, []string{digest}},
		"the same URL without a type":        {`<script src="` + url + `" data-templstack-head="0000"></script>`, nil},
		"the same URL, upper case, unquoted": {`<SCRIPT DATA-TEMPLSTACK-HEAD=0000 SRC=` + url + `></SCRIPT>`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			page := *from
			page.Body = strings.Replace(from.Body, "</body>", tc.planted+"</body>", 1)
			if page.Body == from.Body {
				t.Fatal("the page has no </body>")
			}
			c.With(t).NavigateFrom(&page, "/welcome")
			if got := s.last().Header.Values("X-Templstack-Head"); !slices.Equal(got, tc.want) {
				t.Errorf("X-Templstack-Head %q, want %q", got, tc.want)
			}
		})
	}
}
