package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/templgen"
)

// explain prints, for each route tree generated, one line per page, sorted
// by pattern, PATTERN  COMPONENT  VERDICT (pageVerdict), and then how many
// pages have each mode. A page whose view navigates in the browser gets a
// note line for each resource read its view evaluates itself
// (Verdict.Notes), whose whole result then reaches the browser; every page
// a line for each of its render keys and their writes (printRenderKeys).
func (c *command) explain(w io.Writer) {
	verdicts := c.gen.Verdicts()
	var total rule
	for _, tree := range c.gen.Trees() {
		fmt.Fprintf(w, "route tree %s\n", c.rel(tree.Root))
		count := map[string]int{}
		r := rule{violations: len(c.gen.Violations(tree))}
		for _, p := range tree.Pages {
			verdict := pageVerdict(p, verdicts)
			r.count(p, verdict)
			mode, _, _ := strings.Cut(verdict, ":")
			mode, _, _ = strings.Cut(mode, ";")
			count[mode]++
			if strings.HasPrefix(verdict, verdictThrough) {
				count[verdictThrough]++
			}
			fmt.Fprintf(w, "%s  %s  %s\n", p.Pattern, p.Component, verdict)
			if navigable(verdict) {
				for _, note := range verdicts[p.Component].Notes {
					fmt.Fprintf(w, "  note: the view reads %s: its whole result and every branch that depends on it reach the browser on a navigation\n", note)
				}
			}
			printRenderKeys(w, c.renderKeys(p.Component), verdict)
		}
		fmt.Fprintf(w, "pages: %d; SSR+CSR: %d (%d navigate through the server); ssr=false: %d; csr=false: %d; server: %d (views navigate after ui.ServerNavigation(false) only); "+
			"marked //templstack:server: %d (todo: %d); not universal: %d\n",
			r.pages, count[verdictCSR], count[verdictThrough], count["CSR, ssr=false"], count["SSR, csr=false"], count["SSR"], r.marked, r.todo, r.violations)
		total.add(r)
	}
	servers := 0
	for _, v := range c.gen.ComponentVerdicts() {
		if _, page := verdicts[v.Component]; !page && v.Stop == templgen.StopServer {
			servers++
		}
	}
	fmt.Fprintf(w, "universal rule: %d of %d pages universal; %d marked //templstack:server (%d todo); %d not universal; components marked //templstack:server: %d\n",
		total.universal, total.pages, total.marked, total.todo, total.violations, servers)
}

// explainComponents prints, for each package generated, whether blocks
// and pages' views of other packages render each of its components in the
// browser: NAME  browser, with "(views only: has a block)" for one that
// renders a block of its own, or NAME  server: STOP (at PLACE), and below
// a component that is not a page its render keys (a page's are under the
// page); then how many render in the browser.
func (c *command) explainComponents(w io.Writer) {
	split := func(v templgen.ComponentVerdict) (pkg, name string) {
		i := strings.LastIndexByte(v.Component, '.')
		return v.Component[:i], v.Component[i+1:]
	}
	verdicts, pages := c.gen.ComponentVerdicts(), c.gen.Verdicts()
	for i := 0; i < len(verdicts); {
		pkg, _ := split(verdicts[i])
		fmt.Fprintf(w, "components of %s\n", pkg)
		browser, n := 0, 0
		for ; i < len(verdicts); i++ {
			p, name := split(verdicts[i])
			if p != pkg {
				break
			}
			n++
			switch v := verdicts[i]; {
			case v.Stop != "":
				fmt.Fprintf(w, "%s  server: %s\n", name, v.Stop)
			case v.ViewsOnly:
				fmt.Fprintf(w, "%s  browser (views only: has a block)\n", name)
				browser++
			default:
				fmt.Fprintf(w, "%s  browser\n", name)
				browser++
			}
			if _, page := pages[verdicts[i].Component]; !page {
				printRenderKeys(w, c.renderKeys(verdicts[i].Component), "")
			}
		}
		fmt.Fprintf(w, "components rendered in the browser: %d of %d\n", browser, n)
	}
}

// The verdicts of a page (docs/reference.md, "templstack generate
// -explain"): its mode, and for one rendered by the server only, or whose
// view navigates through the server, why.
const (
	verdictCSR       = "SSR+CSR"
	verdictThrough   = "SSR+CSR; CSR navigation through the server: "
	verdictBrowser   = "CSR, ssr=false: the browser renders the first load"
	verdictNoRuntime = "SSR, csr=false: no runtime"
	verdictServer    = "SSR: "
)

// hasView reports whether a page of verdict has a view.
func hasView(verdict string) bool {
	return strings.HasPrefix(verdict, verdictCSR) || verdict == verdictBrowser
}

// navigable reports whether the view of a page of verdict navigates in the
// browser.
func navigable(verdict string) bool { return verdict == verdictCSR || verdict == verdictBrowser }

// pageVerdict returns the verdict of the page p: "SSR+CSR" for a page whose
// view navigates in the browser, its reads known before rendering;
// "SSR+CSR; CSR navigation through the server: " and why, for a page whose
// view serves the development check while its navigations go through the
// server; "CSR, ssr=false: ..." for a page the browser renders on its first
// load too;
// "SSR, csr=false: no runtime"; or "SSR: " and what keeps the server
// rendering it alone. A page without a verdict is no template: the page
// check judges every page template of a package generated.
func pageVerdict(p routes.Page, verdicts map[string]templgen.Verdict) string {
	v, templ := verdicts[p.Component]
	switch {
	case p.Server:
		return verdictServer + strings.TrimSpace(templgen.StopServer+" "+p.Reason)
	case !templ:
		return verdictServer + templgen.StopGoFunction
	case p.Mode == "csr=false":
		return verdictNoRuntime
	case v.Stop != "":
		return verdictServer + v.Stop
	case v.Navigation != "":
		return verdictThrough + v.Navigation
	case p.Mode == "ssr=false":
		return verdictBrowser
	}
	return verdictCSR
}
