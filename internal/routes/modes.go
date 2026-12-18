package routes

import (
	"slices"
	"strconv"
	"strings"
)

// The page modes, words of //templstack:page: ssr=false has the browser
// render the page, also on a document load; csr=false renders it on the
// server alone, without the browser runtime. The default renders on both.
const (
	ssrOff = "ssr=false"
	csrOff = "csr=false"
)

// pageWords reads the words of //templstack:page, in any order: at most
// one layout word, root or bare, and at most one page mode, ssr=false or
// csr=false. msg is the error of words that are not.
func pageWords(args []string) (word, mode, msg string) {
	for i, w := range args {
		switch {
		case slices.Contains(args[:i], w):
			return "", "", w + " is written twice: write it once"
		case w == "ssr=true" || w == "csr=true":
			return "", "", "remove " + w + ": it is the default"
		case (w == ssrOff || w == csrOff) && mode != "":
			return "", "", "ssr=false with csr=false: nothing would render the page; write one of them at most"
		case w == ssrOff || w == csrOff:
			mode = w
		case (w == "root" || w == "bare") && word == "":
			word = w
		default:
			return "", "", wordsMessage("page") + "; and ssr=false or csr=false for its mode"
		}
	}
	return word, mode, ""
}

// wordsMessage is the error of a page or layout directive whose layout
// words are wrong.
func wordsMessage(directive string) string {
	d := "//templstack:" + directive
	return d + " takes no word or one of root, bare: " + d + " root renders inside the root layout only, " + d + " bare with no layout above"
}

// checkMode refuses a page mode on a page that //templstack:server keeps
// on the server, beside its directive or above the package clause of a
// file of its package.
func (t *tree) checkMode(page *fn) {
	server := "//templstack:server"
	switch {
	case page.mode == "" || !page.server && !page.dir.server:
		return
	case !page.server:
		server = "the package's " + server
	}
	if page.mode == ssrOff {
		t.errorAt(page.at, "ssr=false with "+server+": ssr=false leaves the page's first render to the browser, //templstack:server keeps its render on the server; remove one")
		return
	}
	t.errorAt(page.at, "csr=false pages are rendered by the server only already: remove "+server+", or csr=false to keep the browser runtime")
}

// modesLine returns the line of TreeSpec.Modes: the pattern of each route
// of a page with a mode (both of a page with an optional or rest
// parameter, with its tail and without) and its mode; "" for a tree
// without such a page.
func (e *emitter) modesLine(routes []*route) string {
	var lines []string
	for _, r := range routes {
		if r.page.mode == "" {
			continue
		}
		mode := e.support + ".CSROff"
		if r.page.mode == ssrOff {
			mode = e.support + ".SSROff"
		}
		for _, withTail := range r.variants() {
			lines = append(lines, "\t\t"+strconv.Quote(muxPath(r.path(withTail)))+": "+mode+",\n")
		}
	}
	slices.Sort(lines)
	if len(lines) == 0 {
		return ""
	}
	return "\tModes: map[string]" + e.support + ".PageMode{\n" + strings.Join(lines, "") + "\t},\n"
}

// checkModesCall returns the first statement of Handler for a tree with an
// ssr=false page, which checks at start that the browser can render each
// such page; "" for any other tree.
func (e *emitter) checkModesCall(routes []*route) string {
	if !slices.ContainsFunc(routes, func(r *route) bool { return r.page.mode == ssrOff }) {
		return ""
	}
	return "\t// Every ssr=false page needs a view the browser renders: checked here,\n" +
		"\t// after every package registered its views.\n" +
		"\t" + e.support + ".CheckModes(templstackTree)\n"
}
