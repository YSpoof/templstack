package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/yspoof/templstack/internal/dev"
	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/templgen"
)

// generatedNames are the names of the generated files besides templ's,
// whose writes the development loop ignores.
var generatedNames = []string{routes.FileName, routes.LinksFileName, templgen.FormsFile, stylesGo, stylesCSS}

// runDev runs the development loop: it generates, builds and runs the
// application in wd, and does so again after every change, until ctx ends.
// args are an optional package and, after --, the application's arguments.
func runDev(ctx context.Context, args []string, wd string, stdout, stderr io.Writer) int {
	var appArgs []string
	if i := slices.Index(args, "--"); i >= 0 {
		args, appArgs = args[:i], args[i+1:]
	}
	if len(args) > 1 || len(args) == 1 && (args[0] == "" || args[0][0] == '-') {
		fmt.Fprint(stderr, usage)
		return 2
	}
	pkg := "."
	if len(args) == 1 {
		pkg = args[0]
	}
	err := dev.Run(ctx, dev.Options{
		Dir:       wd,
		Package:   pkg,
		Args:      appArgs,
		Generate:  devGenerate(wd, stderr),
		Generated: generatedNames,
		Stdout:    stdout,
		Stderr:    stderr,
	})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// devGenerate returns the generation of the development loop: the same as
// templstack generate in wd. Its problems are printed as they are found, as
// templstack generate prints them (plain), and the loop keeps the running
// application. A package's render keys note is printed on the first
// generation and then only when its render keys change (command.notes).
func devGenerate(wd string, stderr io.Writer) func(context.Context) error {
	notes := map[string]string{}
	return func(ctx context.Context) error {
		c := newCommand(wd, plain{stderr})
		c.notes = notes
		if _, ok := c.generateAll(ctx, []string{"."}); !ok {
			return errors.New("see the problems above")
		}
		return nil
	}
}
