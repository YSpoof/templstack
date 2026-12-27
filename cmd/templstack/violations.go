package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/templgen"
)

// universalRule is the switch of the universal rule (docs/structure.md,
// "The universal rule"): a page of a route tree that is not universal and
// carries no //templstack:server fails generation, and its tree is not
// written. It is on for good, and a variable only for the test of what it
// replaced (TestUniversalRuleOff): off, the violations are only counted
// (-explain) and marked (-mark), and no stale mark warns.
var universalRule = true

// The messages of a violation of the universal rule.
const (
	violationPage = "page %s is not universal: %d constructs keep the browser from rendering it as the server does (%s); rewrite them, " +
		"or keep the page on the server with //templstack:server and the reason after it"
	violationListed = "listed below"
	violationFirst  = "the first 3 below; templstack generate -explain=all lists every one"
	violationStop   = "in page %s: %s [%s]"
	violationGo     = "page %s is written in Go: the generator cannot check that the browser renders it as the server does; write it as a templ page, " +
		"or keep it on the server with //templstack:server and the reason after it"
	violationsSummary    = "templstack: %d pages are not universal; pages per class: %s"
	violationsComponents = "templstack: components that keep the most pages on the server: %s"
	violationsWayOut     = "templstack: nothing was written for their route trees; templstack generate -explain=all lists every construct; " +
		"templstack generate -mark writes //templstack:server todo: above each such page, so that the application builds and runs as before"
)

// shownStops is how many stops of a page an error lists.
const shownStops = 3

// treeViolations records the violations of the route tree at root, just
// generated, and reports whether the rule refuses the tree: with the rule
// on and a violation, each is reported.
func (c *command) treeViolations(root string) bool {
	trees := c.gen.Trees()
	i := slices.IndexFunc(trees, func(t templgen.Tree) bool { return t.Root == root })
	if i < 0 {
		return false
	}
	found := c.gen.Violations(trees[i])
	c.violations = append(c.violations, found...)
	if !c.strict || len(found) == 0 {
		return false
	}
	var list templgen.ErrorList
	for _, v := range found {
		list = append(list, violationErrors(v)...)
	}
	c.report(list, "")
	c.violated = true
	return true
}

// violationErrors returns the errors of the violation v: one at the page,
// then one per stop, at most shownStops.
func violationErrors(v templgen.Violation) templgen.ErrorList {
	name := templgen.PageName(v.Page)
	if v.Go {
		return templgen.ErrorList{{File: v.File, Line: v.Line, Column: v.Col, Msg: fmt.Sprintf(violationGo, name)}}
	}
	shown := violationListed
	if len(v.Stops) > shownStops {
		shown = violationFirst
	}
	list := templgen.ErrorList{{File: v.File, Line: v.Line, Column: v.Col, Msg: fmt.Sprintf(violationPage, name, len(v.Stops), shown)}}
	for _, s := range v.Stops[:min(len(v.Stops), shownStops)] {
		list = append(list, templgen.Error{File: s.File, Line: s.Line, Column: s.Col, Msg: fmt.Sprintf(violationStop, name, s.Text, s.Class)})
	}
	return list
}

// summarize prints, once the run is over, how many pages break the rule,
// by class, the components that keep the most pages on the server, and
// the way out.
func (c *command) summarize() {
	if !c.violated {
		return
	}
	classes, components := map[string]int{}, map[string]int{}
	for _, v := range c.violations {
		for _, class := range pageClasses(v) {
			classes[class]++
		}
		seen := map[string]bool{}
		for _, s := range v.Stops {
			if s.Calls != "" && !seen[s.Calls] {
				seen[s.Calls] = true
				components[templgen.PageName(s.Calls)]++
			}
		}
	}
	fmt.Fprintf(c.stderr, violationsSummary+"\n", len(c.violations), counted(classes, len(classes), "%s %d"))
	if len(components) > 0 {
		fmt.Fprintf(c.stderr, violationsComponents+"\n", counted(components, 5, "%s (%d)"))
	}
	fmt.Fprintln(c.stderr, violationsWayOut)
}

// classGoPage is the class of the one stop of a page written in Go.
const classGoPage = "goPage"

// pageClasses returns the distinct classes of the stops of v, in source
// order: goPage for a page written in Go.
func pageClasses(v templgen.Violation) []string {
	if v.Go {
		return []string{classGoPage}
	}
	return stopClasses(v.Stops)
}

// stopClasses returns the distinct classes of stops, in their order.
func stopClasses(stops []templgen.Stop) []string {
	var classes []string
	for _, s := range stops {
		if !slices.Contains(classes, s.Class) {
			classes = append(classes, s.Class)
		}
	}
	return classes
}

// counted returns at most n of counts, each written by format from its
// name and count, comma-separated, by count, then by name.
func counted(counts map[string]int, n int, format string) string {
	names := slices.SortedFunc(maps.Keys(counts), func(a, b string) int { return cmp.Or(counts[b]-counts[a], strings.Compare(a, b)) })
	parts := make([]string, min(n, len(names)))
	for i := range parts {
		parts[i] = fmt.Sprintf(format, names[i], counts[names[i]])
	}
	return strings.Join(parts, ", ")
}

// rule counts the pages of trees under the universal rule, for -explain:
// those with a view (universal), those marked //templstack:server (todo:
// the marks -mark wrote) and those that break the rule.
type rule struct{ pages, universal, marked, todo, violations int }

func (r *rule) add(o rule) {
	r.pages, r.universal, r.marked, r.todo, r.violations = r.pages+o.pages, r.universal+o.universal, r.marked+o.marked, r.todo+o.todo, r.violations+o.violations
}

// count counts the page p, whose verdict is verdict (pageVerdict).
func (r *rule) count(p routes.Page, verdict string) {
	r.pages++
	switch {
	case p.Server:
		r.marked++
		if strings.HasPrefix(p.Reason, "todo:") {
			r.todo++
		}
	case hasView(verdict):
		r.universal++
	}
}
