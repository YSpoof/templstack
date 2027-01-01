package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/templgen"
)

const usage = "usage: templstack generate [-explain | -explain=all [-json] | -mark] [directory...]\n       templstack dev [package] [-- args...]\n       templstack daisyui [directory]\nenvironment: TEMPLSTACK_TAILWIND, TEMPLSTACK_TAILWIND_SHA256 (see docs/styles.md)\n"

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
		return runGenerate(ctx, args[1:], wd, plain{stdout}, plain{stderr})
	case "dev":
		return runDev(ctx, args[1:], wd, stdout, stderr)
	case "daisyui":
		return runDaisyui(ctx, args[1:], wd, plain{stdout}, plain{stderr})
	}
	fmt.Fprint(stderr, usage)
	return 2
}

// optionalArgument returns the one argument templstack dev and templstack
// daisyui take at most, "" without one; ok is false for more than one, an
// empty one, or one that starts with -: neither has a flag.
func optionalArgument(args []string) (arg string, ok bool) {
	switch {
	case len(args) == 0:
		return "", true
	case len(args) > 1 || args[0] == "" || args[0][0] == '-':
		return "", false
	}
	return args[0], true
}

func runGenerate(ctx context.Context, args []string, wd string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprint(stderr, usage) }
	var explain explainFlag
	flags.Var(&explain, "explain", "")
	asJSON := flags.Bool("json", false, "")
	mark := flags.Bool("mark", false, "")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *mark && explain != "" || *asJSON && explain != "all" {
		fmt.Fprint(stderr, usage)
		return 2
	}
	roots := []string{"."}
	if flags.NArg() > 0 {
		roots = roots[:0]
		for _, arg := range flags.Args() {
			root, err := walkRoot(arg)
			if err != nil {
				fmt.Fprintln(stderr, err)
				fmt.Fprint(stderr, usage)
				return 2
			}
			roots = append(roots, root)
		}
	}
	if *mark {
		return markPages(ctx, roots, wd, stderr)
	}
	c := newCommand(wd, stderr)
	if explain == "all" {
		c.gen.CollectStops()
	}
	written, ok := c.generateAll(ctx, roots)
	if c.failed {
		return 1
	}
	if ok {
		warnIgnored(ctx, written, stderr)
	}
	// Violations of the universal rule alone leave every tree generated
	// in memory: the explanation says what to rewrite.
	switch explain {
	case "first":
		c.explain(stdout)
		c.explainComponents(stdout)
	case "all":
		c.explainAll(stdout, *asJSON)
	}
	if !ok {
		return 1
	}
	return 0
}

// walkRoot returns the directory an argument of templstack generate names.
// A directory stands for it and everything below it; dir/... and ..., the
// go command's spelling of the same, are dir and the working directory.
// ... anywhere else is an error.
func walkRoot(arg string) (string, error) {
	dir, cut := strings.CutSuffix(arg, "...")
	switch {
	case cut && dir == "":
		return ".", nil
	case cut && os.IsPathSeparator(dir[len(dir)-1]) && !strings.Contains(dir, "..."):
		return filepath.Clean(dir), nil
	}
	if strings.Contains(arg, "...") {
		return "", fmt.Errorf("templstack generate: %s: ... is accepted only as the last element, as dir/... or ...: like dir alone, it means the directory and everything below it", arg)
	}
	return arg, nil
}

// newCommand returns a command run as if started in the directory wd,
// resolved like the roots, so messages relative to it stay short when it
// is reached through a symbolic link.
func newCommand(wd string, stderr io.Writer) *command {
	if resolved, err := filepath.EvalSymlinks(wd); err == nil {
		wd = resolved
	}
	c := &command{wd: wd, stderr: stderr, gen: templgen.NewRun(), strict: universalRule}
	if c.strict {
		c.gen.UniversalRule()
	}
	return c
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
	dirs, g, results, failed := c.generateOnly(ctx, roots)
	if g == nil {
		return nil, false
	}
	if ctx.Err() != nil {
		c.fail(errors.New("templstack: interrupted; nothing written"))
		return nil, false
	}
	defer c.summarize()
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
		c.noteRenderKeys(dir) // written: the note is of what the run wrote
		c.noteWithheld(dir)
		// What the directory no longer is leaves no file behind: a package
		// with forms, the root of a tree (its route handler), the links
		// package of one, a root with styles/app.css.
		if results[dir][templgen.FormsFile] == nil {
			c.removeGenerated(filepath.Join(dir, templgen.FormsFile), templgen.Header)
		}
		if !isRoot(dir) {
			c.removeGenerated(filepath.Join(dir, routes.FileName), routes.Header)
		}
		if results[dir][routes.LinksFileName] == nil {
			c.removeGenerated(filepath.Join(dir, routes.LinksFileName), routes.Header)
		}
		if results[dir][stylesCSS] == nil {
			c.removeGenerated(filepath.Join(dir, stylesCSS), stylesCSSHeader)
			c.removeGenerated(filepath.Join(dir, stylesGo), stylesGoHeader)
		}
	}
	return written, !c.failed && !c.violated
}

// generateOnly generates the packages below roots in memory, as
// generateAll does before it writes, and returns their directories, the
// graph of their imports (nil when it cannot be made: the run failed), the
// files of every package that succeeded, by directory, and the directories
// that failed.
func (c *command) generateOnly(ctx context.Context, roots []string) (dirs []string, g *graph, results map[string]map[string][]byte, failed map[string]bool) {
	dirs = c.packageDirs(roots)
	c.warnOrphans(dirs) // first: what fails below may follow from it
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
		return dirs, nil, nil, nil
	}
	results, failed = c.generate(ctx, g, links)
	return dirs, g, results, failed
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
// treeLinks. It stops between packages when ctx ends. The warnings that
// depend on every package come last, when none failed.
func (c *command) generate(ctx context.Context, g *graph, links map[string][]byte) (results map[string]map[string][]byte, failed map[string]bool) {
	results, failed = map[string]map[string][]byte{}, map[string]bool{}
	for _, dir := range g.order {
		if linkedRoot(dir) {
			failed[dir] = true // packageDirs told; a tree around it fails with it
		}
	}
	for _, dir := range g.order {
		if ctx.Err() != nil {
			break
		}
		if failed[dir] {
			continue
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
		if err := c.handWritten(dir, isLinks); err != nil {
			c.fail(err)
			failed[dir] = true
			continue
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
		if isRoot(dir) && c.treeViolations(dir) {
			failed[dir] = true // the tree is not written
			continue
		}
		results[dir] = files
	}
	// A package that failed, or was not reached, may hold a caller.
	if len(failed) == 0 && ctx.Err() == nil {
		c.report(c.gen.UncheckedSets(), "warning: ")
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
	// strict refuses a route tree with a page that breaks the universal
	// rule (universalRule); violations are those of the trees generated,
	// and violated tells that strict refused one (violations.go).
	strict     bool
	violations []templgen.Violation
	violated   bool
	// noStyles leaves the stylesheet files out: withStyles returns the
	// files unchanged, so the run needs no compiler (current_test.go).
	noStyles bool
	// notes are, in templstack dev, what each package's notes last told, by
	// kind and directory (repeated); nil prints every note.
	notes map[string]string
}

// repeated reports whether, in templstack dev, told is what the notes of
// kind about dir told in the last generation, and records it for the next:
// a fact, not a request for a change, is not printed again.
func (c *command) repeated(kind, dir, told string) bool {
	if c.notes == nil {
		return false
	}
	key := kind + " " + dir
	last := c.notes[key]
	c.notes[key] = told
	return last == told
}

// packageDirs returns every directory under roots that holds a template, a
// generated file, a route handler or a linked app.templ, sorted and without
// duplicates. A root inside a route tree stands for the whole tree, whose
// handler depends on all of it; a walk stops at a directory with a go.mod
// of its own.
func (c *command) packageDirs(roots []string) []string {
	dirs, linked := map[string]bool{}, map[string]bool{} // linked: told, for roots that overlap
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
				// not a directory to walk (WalkDir does not enter it). A
				// linked app.templ would still make its directory the root
				// of a route tree (isRoot), one that gets no handler and
				// whose pages nothing checks: refused. The directory is
				// listed even with nothing else in it, so that generate
				// fails it, and with it a tree around it.
				if dir := filepath.Dir(path); d.Name() == templgen.RootFile && !linked[dir] {
					c.fail(fmt.Errorf(linkedRootFile, c.rel(path)))
					linked[dir], dirs[dir] = true, true
				}
				return nil
			case !d.IsDir() && (strings.HasSuffix(d.Name(), templgen.TemplateExt) || templgen.IsOutput(d.Name()) || d.Name() == routes.FileName ||
				d.Name() == routes.LinksFileName || d.Name() == templgen.FormsFile || d.Name() == stylesGo || d.Name() == stylesCSS):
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

func isRoot(dir string) bool { return templgen.IsRoot(dir) }

// linkedRootFile refuses an app.templ, %s, that is a symbolic link.
const linkedRootFile = "%s is a symbolic link, and links are not read: its route tree would get no handler and its pages no check; make it a file"

// linkedRoot reports whether the app.templ of dir is a symbolic link.
func linkedRoot(dir string) bool {
	info, err := os.Lstat(filepath.Join(dir, templgen.RootFile))
	return err == nil && info.Mode()&fs.ModeSymlink != 0
}

// rel returns dir relative to the working directory, for messages: a
// control character in a name is written as text (visible), the line feed
// too, so no name starts a line of its own.
func (c *command) rel(dir string) string {
	if r, err := filepath.Rel(c.wd, dir); err == nil {
		dir = r
	}
	return visible(dir, "")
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
