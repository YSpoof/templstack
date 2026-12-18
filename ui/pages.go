package ui

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

// pageRegistry holds the page patterns of a program without route trees
// (RegisterPages), which the browser runtime reads from pages.js to know
// which links it may follow in place; a route tree's handler serves its
// own list (TreeSpec.Pages, pagesOf).
var pageRegistry struct {
	sync.Mutex
	patterns map[string]bool // nil until RegisterPages ran
	// pages is pages.js, built on first use and dropped when a list is
	// added.
	pages *asset
}

// RegisterPages adds page patterns to the list of a program without route
// trees, which serves its pages with Page: a generated route handler lists
// its tree's pages itself, in the same form, and serves that list. A
// pattern is a path of literal segments and
// {} for exactly one non-empty segment, such as /posts/{}, and may end in
// {...}, which stands for the path before it and every path below with
// non-empty segments: /files/{...} is /files, /files/a, /files/a/b. Only
// the root, /, ends with a slash. An entry that starts with ! is a pattern
// of paths that are never pages. Among the entries that match a path, the
// most specific decides, as http.ServeMux does: a literal segment before
// {}, {} before {...}, and on a tie a pattern without {...} before one with
// it; for the same pattern the ! entry wins. A route tree lists one for
// each endpoint a page pattern covers, such as !/posts/feed beside
// /posts/{}, so the browser loads it as a document at once. pages.js
// carries the entries sorted, ! entries first. Literal segments are written as the decoded URL
// shows them. The lists of several calls are merged; a pattern given twice
// counts once. A malformed pattern panics, naming it.
func RegisterPages(patterns ...string) {
	for _, p := range patterns {
		if err := checkPagePattern(p); err != nil {
			panic(fmt.Sprintf("ui: RegisterPages: pattern %q: %v", p, err))
		}
	}
	pageRegistry.Lock()
	defer pageRegistry.Unlock()
	if pageRegistry.patterns == nil {
		pageRegistry.patterns = map[string]bool{}
	}
	for _, p := range patterns {
		pageRegistry.patterns[p] = true
	}
	pageRegistry.pages = nil
}

// checkPagePattern reports what is wrong with a page pattern.
func checkPagePattern(p string) error {
	p = strings.TrimPrefix(p, "!") // a path that is never a page
	switch {
	case !utf8.ValidString(p):
		return fmt.Errorf("not valid UTF-8")
	case p == "/":
		return nil
	case !strings.HasPrefix(p, "/"):
		return fmt.Errorf("does not start with /")
	case strings.HasSuffix(p, "/"):
		return fmt.Errorf("ends with /; only the root pattern / may")
	}
	segments := strings.Split(p[1:], "/")
	for i, seg := range segments {
		switch {
		case seg == "":
			return fmt.Errorf("has an empty segment")
		case seg == "{}":
		case seg == "{...}" && i == len(segments)-1:
		case seg == "{...}":
			return fmt.Errorf("a rest parameter {...} must be the last segment")
		case strings.ContainsAny(seg, "{}"):
			return fmt.Errorf("segment %q: a parameter is written {} and fills the whole segment", seg)
		case seg == "." || seg == "..":
			return fmt.Errorf("segment %q is not a page's", seg)
		}
	}
	return nil
}

// pagesAsset returns pages.js: the sorted list of registered patterns, or
// null when RegisterPages never ran.
func pagesAsset() *asset {
	pageRegistry.Lock()
	defer pageRegistry.Unlock()
	if pageRegistry.pages != nil {
		return pageRegistry.pages
	}
	var patterns []string
	if pageRegistry.patterns != nil {
		patterns = slices.AppendSeq([]string{}, maps.Keys(pageRegistry.patterns))
	}
	pageRegistry.pages = pageListAsset(patterns)
	return pageRegistry.pages
}

// pageListAsset returns pages.js listing patterns, sorted, each once; null
// for a nil list.
func pageListAsset(patterns []string) *asset {
	list := "null"
	if patterns != nil {
		patterns = slices.Clone(patterns)
		slices.Sort(patterns)
		patterns = slices.Compact(patterns)
		// EscapeForJS writes U+2028 and U+2029 as escapes, which older
		// JavaScript engines refuse in string literals.
		body, err := json.Marshal(patterns, jsontext.EscapeForJS(true))
		if err != nil {
			panic(err) // a list of valid UTF-8 strings always encodes
		}
		list = string(body)
	}
	return newAsset([]byte("export default " + list + ";\n"))
}
