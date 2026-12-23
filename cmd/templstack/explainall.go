package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/templgen"
)

// explainFlag is -explain: "" when absent, "first" for -explain, which
// names what first stops each page, "all" for -explain=all, which lists
// every stop (templgen.Generator.Stops).
type explainFlag string

func (e *explainFlag) String() string   { return string(*e) }
func (e *explainFlag) IsBoolFlag() bool { return true }

func (e *explainFlag) Set(s string) error {
	switch s {
	case "true":
		*e = "first"
	case "false":
		*e = ""
	case "all":
		*e = "all"
	default:
		return errors.New("-explain takes no value or all")
	}
	return nil
}

// explainedPage is a page as -explain=all -json writes it, one per line.
type explainedPage struct {
	Tree      string          `json:"tree"`
	Pattern   string          `json:"pattern"`
	Component string          `json:"component"`
	Verdict   string          `json:"verdict"`
	Reason    string          `json:"reason"`
	Stops     []templgen.Stop `json:"stops"`
	// RenderKeys are the render keys the page's template declares; the
	// member is left out for a page without any.
	RenderKeys []templgen.RenderKey `json:"renderKeys,omitempty"`
}

// explainAll prints, for each route tree generated, each page with its
// verdict, as -explain does, and below it every stop of the page: CLASS
// TEXT (at FILE:L:C), with the components of other files and packages
// that hold it, and the page's render keys (printRenderKeys); then how
// many pages each class stops. With asJSON it prints one explainedPage per
// line instead.
func (c *command) explainAll(w io.Writer, asJSON bool) {
	verdicts := c.gen.Verdicts()
	for _, tree := range c.gen.Trees() {
		if !asJSON {
			fmt.Fprintf(w, "route tree %s\n", c.rel(tree.Root))
		}
		var r rule
		pages := map[string]int{}
		for _, p := range tree.Pages {
			page := explainedPage{c.rel(tree.Root), p.Pattern, p.Component, pageVerdict(p, verdicts), p.Reason, c.pageStops(p, verdicts), c.renderKeys(p.Component)}
			r.count(p, page.Verdict)
			classes := map[string]bool{}
			for _, s := range page.Stops {
				classes[s.Class] = true
			}
			for class := range classes {
				pages[class]++
			}
			if asJSON {
				line, _ := json.Marshal(page)
				fmt.Fprintf(w, "%s\n", line)
				continue
			}
			fmt.Fprintf(w, "%s  %s  %s\n", p.Pattern, p.Component, page.Verdict)
			for _, s := range page.Stops {
				fmt.Fprintf(w, "  %s  %s", s.Class, s.Text)
				if s.File != "" {
					fmt.Fprintf(w, " (at %s:%d:%d)", s.File, s.Line, s.Col)
				}
				if len(s.Under) > 0 {
					fmt.Fprintf(w, " in %s", strings.Join(s.Under, " > "))
				}
				fmt.Fprintln(w)
			}
			printRenderKeys(w, page.RenderKeys, page.Verdict)
		}
		if asJSON {
			continue
		}
		fmt.Fprintf(w, "pages with a view: %d of %d; marked: %d (todo: %d)\n", r.universal, r.pages, r.marked, r.todo)
		for _, class := range slices.Sorted(maps.Keys(pages)) {
			fmt.Fprintf(w, "  %s  on %d pages\n", class, pages[class])
		}
	}
}

// pageStops returns every stop of the page p, with files relative to the
// working directory: what the route tree says (a page written in Go, a
// page without a region), then the template's.
func (c *command) pageStops(p routes.Page, verdicts map[string]templgen.Verdict) []templgen.Stop {
	if _, templ := verdicts[p.Component]; !templ {
		return []templgen.Stop{{Class: classGoPage, Text: templgen.StopGoFunction}}
	}
	var stops []templgen.Stop
	for _, s := range c.gen.Stops(p.Component) {
		s.File = c.rel(s.File)
		stops = append(stops, s)
	}
	return stops
}
