package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// noteWithheld prints, for the package generated in dir, the notes about its
// password inputs written by hand, each with what a visitor sees after a
// failed submission first: at one whose name or type the generator could not
// read, for which the browser renders the initial values of every form of
// its input type, and at one whose input type the generated code cannot name
// (templgen.Generator.WithheldValues). The exit status stays. With c.notes
// (templstack dev) it prints only when they differ from those of the last
// generation, as noteRenderKeys does.
func (c *command) noteWithheld(dir string) {
	var lines strings.Builder
	for _, n := range c.gen.WithheldValues() {
		if filepath.Dir(n.File) == dir {
			fmt.Fprintf(&lines, "%s:%d:%d: note: %s\n", c.rel(n.File), n.Line, n.Column, n.Msg)
		}
	}
	if c.notes != nil {
		key := "withheld " + dir // beside the render keys, by dir
		seen := c.notes[key]
		if c.notes[key] = lines.String(); seen == lines.String() {
			return
		}
	}
	fmt.Fprint(c.stderr, lines.String())
}
