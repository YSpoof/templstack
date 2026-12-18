package ui

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// The views of the pages of browserTree besides viewIndex.
const (
	viewPlain = "uiViewTest.Plain"
	viewLegal = "uiViewTest.Legal"
)

func init() {
	registerView(viewPlain, viewSource, viewReads, []any{resourceRows, callNone})
	registerView(viewLegal, viewSource, viewReads, []any{resourceRows, callNone})
}

// browserTree returns a tree of three pages with views: /tool is ssr=false,
// /plain default and /legal csr=false.
func browserTree(s *treeSet) *link.Tree {
	spec := treeSpec(webRoot)
	spec.Pages = []string{"/legal", "/plain", "/tool"}
	spec.Views = map[string]string{"/legal": viewLegal, "/plain": viewPlain, "/tool": viewIndex}
	spec.Modes = map[string]link.PageMode{"/tool": link.SSROff, "/legal": link.CSROff}
	return s.addTree(spec)
}

// Scenario "pages.js lists the ssr=false pages": the export csr, the
// patterns of the tree's ssr=false pages as the list and views write them,
// sorted, after views, absent when there is none. An ssr=false page's view
// is named even with the default ServerNavigation(true), and only its; with
// ServerNavigation(false) every page's is, and csr stays the ssr=false ones.
func TestPagesListsCSR(t *testing.T) {
	var s treeSet
	tree := browserTree(&s)
	name := viewName(viewIndex)
	list := `export default ["/legal","/plain","/tool"];` + "\n"
	only := list + `export const views = {"/tool":"` + name + `"};` + "\n" + `export const csr = ["/tool"];` + "\n"
	if got := pagesText(&s, tree); got != only {
		t.Errorf("default:\n%s\nwant:\n%s", got, only)
	}
	withPageData(t)
	all := list + `export const views = {"/plain":"` + name + `","/tool":"` + name + `"};` + "\n" + `export const csr = ["/tool"];` + "\n"
	if got := pagesText(&s, tree); got != all {
		t.Errorf("views on:\n%s\nwant:\n%s", got, all)
	}
	ServerNavigation(true)
	if got := pagesText(&s, tree); got != only {
		t.Errorf("default again:\n%s\nwant:\n%s", got, only)
	}
}

// Scenario "No ssr=false page, nothing changes": a tree without one has the
// pages.js it had, byte for byte, with the default and with views on; its
// views' modules and its build value are the same.
func TestPagesWithoutCSRUnchanged(t *testing.T) {
	var s treeSet
	spec := treeSpec(webRoot)
	spec.Pages = []string{"/legal", "/plain"}
	spec.Views = map[string]string{"/plain": viewPlain}
	spec.Modes = map[string]link.PageMode{"/legal": link.CSROff}
	tree := s.addTree(spec)
	list := string(pageListAsset(spec.Pages).body)
	if got := pagesText(&s, tree); got != list {
		t.Errorf("default: %s", got)
	}
	withPageData(t)
	if got, want := pagesText(&s, tree), list+`export const views = {"/plain":"`+viewName(viewIndex)+`"};`+"\n"; got != want {
		t.Errorf("views on: %s, want %s", got, want)
	}
	if strings.Contains(pagesText(&s, tree), "csr") {
		t.Error("csr in a tree without an ssr=false page")
	}
}

// An ssr=false page's view is the browser's whatever ServerNavigation
// says: pages.js names it (rendersInBrowser, which uitest.RendersInBrowser
// reports), and its module, page data and view navigation are served; no
// other page's, no csr=false page's.
func TestBrowserRenders(t *testing.T) {
	var s treeSet
	tree := browserTree(&s)
	v := &view{key: viewIndex}
	if !browserRenders(tree, v) || browserRenders(tree, &view{key: "uiViewTest.other"}) || browserRenders(nil, v) || browserRenders(tree, nil) {
		t.Error("browserRenders")
	}
	for _, c := range []struct {
		pattern string
		renders bool
	}{
		{"/tool", true},
		{"/plain", false},
		{"/legal", false},
	} {
		if trees, renders := s.rendersInBrowser(nil, c.pattern); trees != 1 || renders != c.renders {
			t.Errorf("%s with the default: %d %v", c.pattern, trees, renders)
		}
	}
	withPageData(t)
	if _, renders := s.rendersInBrowser(nil, "/plain"); !renders {
		t.Error("/plain with views on")
	}
}
