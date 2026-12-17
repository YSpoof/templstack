package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/templgen"
)

const usage = "usage: templstack generate [-explain] [directory...]\n       templstack dev [package] [-- args...]\n       templstack daisyui [directory]\nenvironment: TEMPLSTACK_TAILWIND, TEMPLSTACK_TAILWIND_SHA256 (see docs/styles.md)\n"

// run runs the command with args, the arguments after the program name, as
// if started in the directory wd; ctx ends templstack dev and interrupts templstack
// generate, which then writes nothing more. It returns the exit
// status: 0 on success, 1 when any package failed or the development loop
// could not start, 2 on wrong usage.
func run(ctx context.Context, args []string, wd string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "generate":
		return runGenerate(ctx, args[1:], wd, stdout, stderr)
	case "dev":
		return runDev(ctx, args[1:], wd, stdout, stderr)
	case "daisyui":
		return runDaisyui(ctx, args[1:], wd, stdout, stderr)
	}
	fmt.Fprint(stderr, usage)
	return 2
}

func runGenerate(ctx context.Context, args []string, wd string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprint(stderr, usage) }
	explain := flags.Bool("explain", false, "")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	roots := flags.Args()
	if len(roots) == 0 {
		roots = []string{"."}
	}
	c := newCommand(wd, stderr)
	written, ok := c.generateAll(ctx, roots)
	if !ok {
		return 1
	}
	warnIgnored(ctx, written, stderr)
	if *explain {
		c.explain(stdout)
	}
	return 0
}

// explain prints, for each route tree generated, one line per page, sorted
// by pattern, PATTERN  COMPONENT  VERDICT (pageVerdict), and then how many
// pages have each verdict. A page whose view navigates in the browser gets
// a note line for each resource read its view evaluates itself
// (Verdict.Notes), whose whole result then reaches the browser.
func (c *command) explain(w io.Writer) {
	verdicts := c.gen.Verdicts()
	for _, tree := range c.gen.Trees() {
		fmt.Fprintf(w, "route tree %s\n", c.rel(tree.Root))
		navigable, views := 0, 0
		for _, p := range tree.Pages {
			verdict := pageVerdict(p, verdicts)
			if strings.HasPrefix(verdict, "view") {
				views++
			}
			if verdict == viewNavigable {
				navigable++
			}
			fmt.Fprintf(w, "%s  %s  %s\n", p.Pattern, p.Component, verdict)
			if verdict == viewNavigable {
				for _, note := range verdicts[p.Component].Notes {
					fmt.Fprintf(w, "  note: the view reads %s: its whole result and every branch that depends on it reach the browser on a navigation\n", note)
				}
			}
		}
		fmt.Fprintf(w, "pages: %d; view, navigable: %d; view, server navigation: %d; server: %d (views navigate after ui.ServerNavigation(false) only)\n",
			len(tree.Pages), navigable, views-navigable, len(tree.Pages)-views)
	}
}

// viewNavigable is the verdict of a page whose view navigates in the
// browser.
const viewNavigable = "view; navigable"

// pageVerdict returns the verdict of the page p: "view; navigable" for a
// page whose view navigates in the browser, its reads known before
// rendering; "view; server navigation: " and why, for a page whose view
// serves the development check while its navigations go through the
// server; or "server: " and what keeps the server rendering it alone. A
// page without a verdict is no template: the page check judges every page
// template of a package generated.
func pageVerdict(p routes.Page, verdicts map[string]templgen.Verdict) string {
	v, templ := verdicts[p.Component]
	switch {
	case !templ:
		return "server: " + templgen.StopGoFunction
	case v.Stop == templgen.StopServer:
		return "server: " + v.Stop
	case !p.Region:
		return "server: " + templgen.StopNoRegion
	case v.Stop != "":
		return "server: " + v.Stop
	case v.Navigation != "":
		return "view; server navigation: " + v.Navigation
	}
	return viewNavigable
}

// generateAll is command.generateAll for a new command.
func generateAll(ctx context.Context, roots []string, wd string, stderr io.Writer) (written []string, ok bool) {
	return newCommand(wd, stderr).generateAll(ctx, roots)
}

// newCommand returns a command run as if started in the directory wd,
// resolved like the roots, so messages relative to it stay short when it
// is reached through a symbolic link.
func newCommand(wd string, stderr io.Writer) *command {
	if resolved, err := filepath.EvalSymlinks(wd); err == nil {
		wd = resolved
	}
	return &command{wd: wd, stderr: stderr, gen: templgen.NewRun()}
}

// generateAll generates the templates and route handlers below roots, and
// returns the generated files, as absolute paths, and whether every package
// and tree succeeded. Problems are printed to stderr, each once.
//
// Every package is generated in memory first, in the order of the imports
// among them, and the files generated for a package are what the packages
// after it are checked against (templgen.Generator.Provide), so a fresh
// clone without generated files generates in one run. A package that
// imports a failed one is not checked, which would only repeat the
// failure. Then the files are written: a route tree as a whole or not at
// all, any other package when it succeeded and imports nothing left
// unwritten. When ctx ends, generation stops between packages and nothing
// more is written.
func (c *command) generateAll(ctx context.Context, roots []string) (written []string, ok bool) {
	dirs := c.packageDirs(roots)
	links, linkImports := c.treeLinks(dirs)
	for dir := range links {
		if !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
	}
	slices.Sort(dirs)
	g, err := newGraph(dirs, linkImports)
	if err != nil {
		c.fail(err)
		return nil, false
	}
	results, failed := c.generate(ctx, g, links)
	if ctx.Err() != nil {
		c.fail(errors.New("templstack: interrupted; nothing written"))
		return nil, false
	}
	unwritten := c.unwritten(g, failed)
	for _, dir := range dirs {
		if unwritten[dir] {
			continue
		}
		c.removeLeftovers(dir)
		for _, name := range slices.Sorted(maps.Keys(results[dir])) {
			if betweenFiles != nil {
				betweenFiles()
			}
			if ctx.Err() != nil {
				c.fail(errors.New("templstack: interrupted; nothing more written"))
				return nil, false
			}
			path := filepath.Join(dir, name)
			c.write(path, results[dir][name])
			written = append(written, path)
		}
		c.removeStale(dir, results[dir])
		if !isRoot(dir) {
			c.removeStaleRoutes(dir)
		}
		if results[dir][routes.LinksFileName] == nil {
			c.removeStaleLinks(dir)
		}
		if results[dir][stylesCSS] == nil {
			c.removeStaleStyles(dir)
		}
	}
	return written, !c.failed
}

// treeLinks computes the typed links of every route tree among dirs, by
// the directory of their package, and gives each file to the checks of the
// packages that import it, so they see the new links before they are
// written. It returns the imports of each links file too, for the order of
// the run. A tree with an error has none: generating its root reports it.
func (c *command) treeLinks(dirs []string) (links map[string][]byte, imports map[string][]string) {
	links, imports = map[string][]byte{}, map[string][]string{}
	for _, root := range dirs {
		if !isRoot(root) {
			continue
		}
		dir, src, err := templgen.Links(root)
		if err != nil || dir == "" {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), routes.LinksFileName, src, parser.ImportsOnly)
		if err != nil {
			c.fail(err)
			continue
		}
		for _, spec := range f.Imports {
			if p, err := strconv.Unquote(spec.Path.Value); err == nil {
				imports[dir] = append(imports[dir], p)
			}
		}
		if err := c.gen.Provide(dir, map[string][]byte{routes.LinksFileName: src}); err != nil {
			c.fail(err)
			continue
		}
		links[dir] = src
	}
	return links, imports
}

// generate generates the packages of g in memory, in its order, and returns
// the files of every package that succeeded, by directory, and the
// directories that failed. links are the links files by directory, from
// treeLinks. It stops between packages when ctx ends.
func (c *command) generate(ctx context.Context, g *graph, links map[string][]byte) (results map[string]map[string][]byte, failed map[string]bool) {
	results, failed = map[string]map[string][]byte{}, map[string]bool{}
	for _, dir := range g.order {
		if ctx.Err() != nil {
			break
		}
		// The root package is checked with the route handler, which reads
		// every template of its tree: after a failure in the tree, it would
		// only report the same problems again, and the tree is not written.
		if isRoot(dir) && anyKey(failed, below(dir)) {
			failed[dir] = true
			continue
		}
		if dep := g.dependsOn(dir, failed); dep != "" {
			c.fail(fmt.Errorf("%s: not generated: it imports %s, which failed", c.rel(dir), c.rel(dep)))
			failed[dir] = true
			continue
		}
		has, err := hasTemplates(dir)
		if err != nil {
			c.fail(err)
			failed[dir] = true
			continue
		}
		src, isLinks := links[dir]
		if !has && !isLinks {
			continue // only stale generated files; removed in the write phase
		}
		generate := c.gen.Package
		switch {
		case isRoot(dir):
			generate = c.gen.RootPackage
		case isLinks:
			generate = func(dir string) (map[string][]byte, templgen.ErrorList, error) { return c.gen.LinksPackage(dir, src) }
		}
		files, warnings, err := generate(dir)
		c.report(warnings, "warning: ")
		if err == nil {
			err = c.gen.Provide(dir, files)
		}
		if err == nil && isRoot(dir) {
			files, err = c.withStyles(ctx, dir, files)
			if err != nil && ctx.Err() != nil {
				failed[dir] = true // interrupted, not failed: the run says so
				continue
			}
		}
		if err != nil {
			c.fail(err)
			failed[dir] = true
			continue
		}
		results[dir] = files
	}
	return results, failed
}

// unwritten returns the directories that stay unwritten, found by repeating
// until nothing changes: failed packages; every package of a tree with an
// unwritten package, since a tree is written whole or not at all; and every
// package that imports an unwritten one, since it was checked against files
// that are not written. Only the last kind is named, once each: the others
// are the failure itself or its tree.
func (c *command) unwritten(g *graph, failed map[string]bool) map[string]bool {
	unwritten := maps.Clone(failed)
	treeUnwritten := func(dir string) bool {
		root := treeRoot(dir)
		return root != "" && anyKey(unwritten, func(d string) bool { return treeRoot(d) == root })
	}
	for changed := true; changed; {
		changed = false
		for _, dir := range g.order {
			switch {
			case unwritten[dir]:
				continue
			case treeUnwritten(dir):
			default:
				dep := g.dependsOn(dir, unwritten)
				if dep == "" {
					continue
				}
				c.fail(fmt.Errorf("%s: not written: it imports %s, which is not written", c.rel(dir), c.rel(dep)))
			}
			unwritten[dir], changed = true, true
		}
	}
	return unwritten
}

type command struct {
	wd     string
	stderr io.Writer
	gen    *templgen.Generator
	failed bool
	// noStyles leaves the stylesheet files out: withStyles returns the
	// files unchanged, so the run needs no compiler (current_test.go).
	noStyles bool
}

// packageDirs returns every directory under roots that holds a template, a
// generated file or a route handler, sorted and without duplicates. A root
// inside a route tree stands for the whole tree, whose handler depends on
// all of it; a walk stops at a directory with a go.mod of its own.
func (c *command) packageDirs(roots []string) []string {
	dirs := map[string]bool{}
	for _, root := range roots {
		if !filepath.IsAbs(root) {
			root = filepath.Join(c.wd, root)
		}
		// A root given as a symbolic link is followed; links inside the walk
		// are not.
		resolved, err := filepath.EvalSymlinks(root)
		if err != nil {
			c.fail(err)
			continue
		}
		root = resolved
		if tree := treeRoot(root); tree != "" {
			root = tree
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case d.IsDir() && path != root && (templgen.SkipDir(d.Name()) || templgen.IsModuleRoot(path)):
				return filepath.SkipDir
			case d.Type()&fs.ModeSymlink != 0:
				// A link is not followed: not a file to generate from, and
				// not a directory to walk (WalkDir does not enter it).
				return nil
			case !d.IsDir() && (strings.HasSuffix(d.Name(), templgen.TemplateExt) || templgen.IsOutput(d.Name()) || d.Name() == routes.FileName ||
				d.Name() == routes.LinksFileName || d.Name() == stylesGo || d.Name() == stylesCSS):
				dirs[filepath.Dir(path)] = true
			}
			return nil
		})
		if err != nil {
			c.fail(err)
		}
	}
	return slices.Sorted(maps.Keys(dirs))
}

// treeRoot returns the nearest directory at or above dir that holds
// app.templ, within dir's module, or "".
func treeRoot(dir string) string {
	for d := dir; ; d = filepath.Dir(d) {
		if isRoot(d) {
			return d
		}
		if templgen.IsModuleRoot(d) || filepath.Dir(d) == d {
			return ""
		}
	}
}

func isRoot(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, templgen.RootFile))
	return err == nil
}

// write writes content to path unless the file already holds it. It writes
// a temporary file in the same directory and renames it, so a process that
// is killed leaves the old file or the new one, never half of one. The
// temporary name starts with a dot: the walk and the watcher of templstack dev
// ignore it.
func (c *command) write(path string, content []byte) {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, content) {
		return
	}
	if err := writeFile(path, content); err != nil {
		c.fail(err)
	}
}

// betweenFiles, when set, runs before each file of the write phase; tests
// use it to interrupt the run there.
var betweenFiles func()

// Temporary files are named tmpPrefix, decimal digits, tmpSuffix.
const (
	tmpPrefix = ".templstack-"
	tmpSuffix = ".tmp"
)

// writeFile writes content to path through a temporary file in the same
// directory and a rename. A rewritten file keeps its mode; a new one gets
// what os.Create gives, 0666 without the process's umask, because the
// temporary file is created that way.
func writeFile(path string, content []byte) error {
	var mode fs.FileMode
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	tmp, err := createTemp(filepath.Dir(path))
	if err != nil {
		return err
	}
	_, err = tmp.Write(content)
	if err == nil && mode != 0 {
		err = tmp.Chmod(mode)
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

// createTemp creates a new temporary file in dir with mode 0666 before the
// umask; os.CreateTemp would use 0600.
func createTemp(dir string) (*os.File, error) {
	for range 100 {
		name := filepath.Join(dir, tmpPrefix+strconv.FormatUint(rand.Uint64(), 10)+tmpSuffix)
		f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o666)
		if !errors.Is(err, fs.ErrExist) {
			return f, err
		}
	}
	return nil, errors.New("templstack: no free temporary file name in " + dir)
}

// isTemp reports whether name has exactly the form of the temporary files
// the command creates.
func isTemp(name string) bool {
	digits, ok := strings.CutPrefix(name, tmpPrefix)
	digits, ok2 := strings.CutSuffix(digits, tmpSuffix)
	return ok && ok2 && digits != "" && strings.Trim(digits, "0123456789") == ""
}

// removeLeftovers removes temporary files that a killed run left in dir:
// only regular files whose name has exactly the form createTemp gives.
func (c *command) removeLeftovers(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		c.fail(err)
		return
	}
	for _, entry := range entries {
		if entry.Type().IsRegular() && isTemp(entry.Name()) {
			if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil {
				c.fail(err)
			}
		}
	}
}

// rel returns dir relative to the working directory, for messages.
func (c *command) rel(dir string) string {
	if r, err := filepath.Rel(c.wd, dir); err == nil {
		return r
	}
	return dir
}

// removeStaleRoutes removes the route handler of a directory that is no
// longer the root of a tree, when it starts with the header the generator
// writes, so a hand-written file is never lost.
func (c *command) removeStaleRoutes(dir string) {
	c.removeGenerated(filepath.Join(dir, routes.FileName))
}

// removeStaleLinks removes the links file of a directory that is no longer
// the links package of a tree, as removeStaleRoutes does.
func (c *command) removeStaleLinks(dir string) {
	c.removeGenerated(filepath.Join(dir, routes.LinksFileName))
}

// removeGenerated removes the file at path when it starts with the header
// of the route generator.
func (c *command) removeGenerated(path string) {
	content, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		c.fail(err)
	case bytes.HasPrefix(content, []byte(routes.Header)):
		if err := os.Remove(path); err != nil {
			c.fail(err)
		}
	}
}

// below returns a function that reports whether a directory lies below dir.
func below(dir string) func(string) bool {
	return func(d string) bool { return strings.HasPrefix(d, dir+string(filepath.Separator)) }
}

// anyKey reports whether f holds for a key of set.
func anyKey(set map[string]bool, f func(string) bool) bool {
	for key := range set {
		if f(key) {
			return true
		}
	}
	return false
}

// hasTemplates reports whether dir holds a template of its own; a link to a
// template is not one. The directory is listed, not globbed: its path may
// hold characters a pattern reads as special.
func hasTemplates(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	return slices.ContainsFunc(entries, func(entry fs.DirEntry) bool {
		return strings.HasSuffix(entry.Name(), templgen.TemplateExt) && entry.Type()&fs.ModeSymlink == 0
	}), err
}

// removeStale removes the generated files of dir that were not generated
// now and whose template is gone. templgen.Stale checks the header templ
// writes, so a hand-written file is never lost.
func (c *command) removeStale(dir string, files map[string][]byte) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		c.fail(err)
		return
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !templgen.IsOutput(name) || files[name] != nil {
			continue
		}
		path := filepath.Join(dir, name)
		stale, err := templgen.Stale(path)
		if err == nil && stale {
			err = os.Remove(path)
		}
		if err != nil {
			c.fail(err)
		}
	}
}

// fail reports err and marks the run as failed. Errors at a position are
// printed one per line, with paths relative to the working directory.
func (c *command) fail(err error) {
	c.failed = true
	var list templgen.ErrorList
	if !errors.As(err, &list) {
		fmt.Fprintln(c.stderr, err)
		return
	}
	c.report(list, "")
}

// report prints problems one per line, with paths relative to the working
// directory, each message after prefix.
func (c *command) report(list templgen.ErrorList, prefix string) {
	for _, e := range list {
		e.File = c.rel(e.File)
		e.Msg = prefix + e.Msg
		fmt.Fprintln(c.stderr, e)
	}
}
