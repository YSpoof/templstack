package differ

import (
	"cmp"
	"encoding/json/v2"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

// document is what the scout learned of a page of the tree by GET: its
// status, frame digest (data-templstack-frame, empty for a page without a
// page region) and the paths of the same-origin links it holds.
type document struct {
	status   int
	location string // the path a redirect leads to
	frame    string
	links    []string
}

var (
	frameAttr = regexp.MustCompile(`data-templstack-frame="([^"]*)"`)
	pagesAttr = regexp.MustCompile(`data-templstack-pages="([^"]+)"`)
	runtimeJS = regexp.MustCompile(`src="(/_templstack/runtime-[0-9a-f]+/)runtime\.js"`)
	hrefAttr  = regexp.MustCompile(`<a\s[^>]*?href="([^"]*)"`)
)

// scout is the tree as a browser-mode server answers it: the page list and
// views of pages.js, and the documents of its concrete pages.
type scout struct {
	base  string
	list  []string          // pages.js default export
	views map[string]string // pages.js views: pattern -> view module
	csr   []string          // pages.js csr: the patterns of the ssr=false pages
	docs  map[string]*document
	order []string // the paths of docs, in the order they were found
}

// get answers path from the scout's server, without following redirects.
func (s *scout) get(path string) (int, string, error) {
	status, _, body, err := s.answer(path)
	return status, body, err
}

// answer is get with the Location of a redirect.
func (s *scout) answer(path string) (int, string, string, error) {
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Get(s.base + path)
	if err != nil {
		return 0, "", "", err
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	return response.StatusCode, response.Header.Get("Location"), string(body), err
}

// visit fetches path once and records its document.
func (s *scout) visit(path string) (*document, error) {
	if d, ok := s.docs[path]; ok {
		return d, nil
	}
	status, location, body, err := s.answer(path)
	if err != nil {
		return nil, err
	}
	d := &document{status: status}
	if p, ok := localPath(location); ok && status >= 300 && status < 400 {
		d.location = p
	}
	if m := frameAttr.FindStringSubmatch(body); m != nil {
		d.frame = m[1]
	}
	for _, m := range hrefAttr.FindAllStringSubmatch(body, -1) {
		if p, ok := localPath(html.UnescapeString(m[1])); ok && !slices.Contains(d.links, p) {
			d.links = append(d.links, p)
		}
	}
	s.docs[path] = d
	s.order = append(s.order, path)
	return d, nil
}

// localPath returns the path of href, a link of a page, when it names a
// path of the page's origin.
func localPath(href string) (string, bool) {
	u, err := url.Parse(href)
	if err != nil || u.Scheme != "" || u.Host != "" || !strings.HasPrefix(u.Path, "/") || strings.HasPrefix(u.Path, "/_templstack/") {
		return "", false
	}
	return u.EscapedPath(), true
}

// newScout reads the page list and views of the tree served at base from
// its page at start ("/" when empty), then visits start, its pages without
// parameters and extra, and the pages of the tree their links and
// redirects lead to, and theirs, at most 80 in all.
func newScout(base, start string, extra []string) (*scout, error) {
	s := &scout{base: base, docs: map[string]*document{}}
	start = cmp.Or(start, "/")
	status, location, body, err := s.answer(start)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		answer := strings.TrimSpace(fmt.Sprint(status, " ", location))
		return nil, fmt.Errorf("the scout's start %s answers %s: give the tree's list a Start that answers 200, or a Visitor it answers 200 to (differ.Tree)", start, answer)
	}
	pages, script := pagesAttr.FindStringSubmatch(body), runtimeJS.FindStringSubmatch(body)
	if pages == nil || script == nil {
		return nil, fmt.Errorf("%s names no pages.js", start)
	}
	_, text, err := s.get(script[1] + pages[1])
	if err != nil {
		return nil, err
	}
	for line := range strings.Lines(text) {
		line = strings.TrimSuffix(strings.TrimSpace(line), ";")
		if list, ok := strings.CutPrefix(line, "export default "); ok {
			if err := json.Unmarshal([]byte(list), &s.list); err != nil {
				return nil, fmt.Errorf("pages.js: %v", err)
			}
		}
		if views, ok := strings.CutPrefix(line, "export const views = "); ok {
			if err := json.Unmarshal([]byte(views), &s.views); err != nil {
				return nil, fmt.Errorf("pages.js views: %v", err)
			}
		}
		if csr, ok := strings.CutPrefix(line, "export const csr = "); ok {
			if err := json.Unmarshal([]byte(csr), &s.csr); err != nil {
				return nil, fmt.Errorf("pages.js csr: %v", err)
			}
		}
	}
	seeds := append([]string{start}, extra...)
	for _, p := range s.list {
		if !strings.HasPrefix(p, "!") && !strings.Contains(p, "{") {
			seeds = append(seeds, p)
		}
	}
	for _, p := range seeds {
		if _, err := s.visit(p); err != nil {
			return nil, err
		}
	}
	for i := 0; i < len(s.order); i++ {
		d := s.docs[s.order[i]]
		for _, link := range append(slices.Clone(d.links), d.location) {
			if len(s.docs) >= 80 {
				return s, nil
			}
			if link != "" && s.isPage(link) {
				if _, err := s.visit(link); err != nil {
					return nil, err
				}
			}
		}
	}
	return s, nil
}

// isPage reports whether path is one of the tree's pages, by its list.
func (s *scout) isPage(path string) bool {
	decides := s.decides(path)
	return decides != "" && !strings.HasPrefix(decides, "!")
}

// decides returns the entry of the page list that decides path, as the
// browser's matchesPage picks it: the most specific that matches, a literal
// segment before {} and {} before {...}, earlier segments first; "" for
// none.
func (s *scout) decides(path string) string {
	best := ""
	for _, p := range s.list {
		if listMatches(strings.TrimPrefix(p, "!"), path) && (best == "" || moreSpecific(strings.TrimPrefix(p, "!"), strings.TrimPrefix(best, "!"))) {
			best = p
		}
	}
	return best
}

// moreSpecific reports whether pattern a is more specific than b.
func moreSpecific(a, b string) bool {
	rank := func(part string) int {
		switch part {
		case "{...}":
			return 0
		case "{}":
			return 1
		}
		return 2
	}
	pa, pb := strings.Split(a, "/"), strings.Split(b, "/")
	for i := 0; i < len(pa) && i < len(pb); i++ {
		if ra, rb := rank(pa[i]), rank(pb[i]); ra != rb {
			return ra > rb
		}
	}
	return len(pa) > len(pb)
}

// listMatches reports whether path matches pattern as pages.js writes it
// ({} a segment, {...} the rest), a final slash aside.
func listMatches(pattern, path string) bool {
	if len(path) > 1 {
		path = strings.TrimSuffix(path, "/")
	}
	want, have := strings.Split(pattern, "/"), strings.Split(path, "/")
	for i, part := range want {
		switch {
		case part == "{...}":
			return true
		case i >= len(have):
			return false
		case part == "{}":
			if have[i] == "" {
				return false
			}
		case part != have[i]:
			return false
		}
	}
	return len(want) == len(have)
}

// listForm writes a route pattern as templstack generate -explain prints it
// (/posts/{id}, /files/{path...}, /{$}) in pages.js's form (/posts/{},
// /files/{...}, /).
func listForm(pattern string) string {
	if pattern == "/{$}" {
		return "/"
	}
	parts := strings.Split(pattern, "/")
	for i, part := range parts {
		switch {
		case strings.HasPrefix(part, "{") && strings.HasSuffix(part, "...}"):
			parts[i] = "{...}"
		case strings.HasPrefix(part, "{"):
			parts[i] = "{}"
		}
	}
	return strings.Join(parts, "/")
}

// target returns the address to visit for page: its URL when given, its
// pattern without parameters, or the first page the scout found that
// matches it; "" with the reason when there is none.
func (s *scout) target(page Page) (string, string) {
	if page.URL != "" {
		return page.URL, ""
	}
	form := listForm(page.Pattern)
	if !strings.Contains(form, "{") {
		return form, ""
	}
	for _, p := range s.order {
		if s.decides(p) == form && s.docs[p].status == http.StatusOK {
			return p, ""
		}
	}
	return "", "no link of the tree's pages leads to a page of this pattern; give Page.URL"
}

// start returns the page to navigate to target from: a page of the same
// frame digest that links to target, else one of the same frame digest
// (the driver adds a link), and whether it links; "" with the reason when
// no page shares the frame. A target that decides it was not found (its
// document load answers 404, ui.NotFound) is compared as any other page:
// both runs navigate to it alike, and the status is not compared. Another
// error status comes from a failed read, which a view navigation leaves to
// the server (docs/pageviews.md): the page is not compared. A target
// that redirects (a resource's cx.Redirect) is compared where it lands, from
// another page of that page's frame.
func (s *scout) start(target string) (string, bool, string) {
	d, err := s.visit(target)
	landing := target
	if err == nil && d.location != "" {
		landing = d.location
		d, err = s.visit(landing)
	}
	switch {
	case err != nil:
		return "", false, err.Error()
	case d.status != http.StatusOK && d.status != http.StatusNotFound:
		return "", false, fmt.Sprintf("%s answers %d", target, d.status)
	case d.frame == "":
		return "", false, target + " has no frame digest"
	}
	var same []string
	for _, p := range s.order {
		if p != target && p != landing && s.docs[p].status == http.StatusOK && s.docs[p].frame == d.frame {
			same = append(same, p)
		}
	}
	for _, p := range same {
		if slices.Contains(s.docs[p].links, target) {
			return p, true, ""
		}
	}
	if len(same) > 0 {
		return same[0], false, ""
	}
	// The page alone in its frame: from itself with a query no view reads.
	self := target + "?differ=start"
	if strings.Contains(target, "?") {
		self = target + "&differ=start"
	}
	q, err := s.visit(self)
	if err != nil {
		return "", false, err.Error()
	}
	if q.status == d.status && q.frame == d.frame {
		return self, false, ""
	}
	return "", false, fmt.Sprintf("no start page: no other page of the tree has the frame of %s, nor %s (%d, frame %.8s against %.8s)", target, self, q.status, q.frame, d.frame)
}
