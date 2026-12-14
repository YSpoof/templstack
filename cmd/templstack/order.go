package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/templgen"
)

// graph holds what the directories of a run depend on among themselves.
type graph struct {
	// imports maps a directory to the directories of the run it imports,
	// directly or through packages of the module outside the run, such as
	// plain Go packages without templates.
	imports map[string]map[string]bool
	// order is the run's directories, each after those it imports, and the
	// root of a route tree after every directory of its tree, whose
	// packages its route handler imports.
	order []string
	// lookups is the resolver's count of uncached file-system lookups.
	lookups int
}

// newGraph reads the imports of dirs and orders them. extra adds imports
// of files not written yet, by directory. Ties keep the path order, so the
// order is the same on every run. A cycle is an error naming its packages.
func newGraph(dirs []string, extra map[string][]string) (*graph, error) {
	run := map[string]bool{}
	for _, dir := range dirs {
		run[dir] = true
	}
	r := newResolver(run)
	for dir, imports := range extra {
		r.extra[dir] = imports
	}
	g := &graph{imports: map[string]map[string]bool{}}
	needs := map[string]map[string]bool{}
	for _, dir := range dirs {
		imports, err := r.reach(dir)
		if err != nil {
			return nil, err
		}
		g.imports[dir] = imports
		needs[dir] = maps.Clone(imports)
	}
	for _, dir := range dirs {
		if root := treeRoot(dir); root != "" && root != dir && run[root] {
			needs[root][dir] = true
		}
	}
	done := map[string]bool{}
	for len(g.order) < len(dirs) {
		progress := false
		for _, dir := range dirs {
			if done[dir] || anyKey(needs[dir], func(d string) bool { return !done[d] }) {
				continue
			}
			done[dir], progress = true, true
			g.order = append(g.order, dir)
		}
		if !progress {
			// Every package left waits for another; those that reach
			// themselves are the cycle, the others only wait for it.
			var cycle []string
			for _, dir := range dirs {
				if !done[dir] && reaches(needs, dir, dir, map[string]bool{}) {
					path, _ := templgen.ImportPath(dir)
					cycle = append(cycle, path)
				}
			}
			return nil, fmt.Errorf("import cycle among the packages %s", strings.Join(cycle, ", "))
		}
	}
	g.lookups = r.lookups
	return g, nil
}

// dependsOn returns a directory among those in set that dir imports,
// directly or through other directories of the run, or "".
func (g *graph) dependsOn(dir string, set map[string]bool) string {
	seen := map[string]bool{}
	var walk func(d string) string
	walk = func(d string) string {
		for _, dep := range slices.Sorted(maps.Keys(g.imports[d])) {
			if set[dep] {
				return dep
			}
			if !seen[dep] {
				seen[dep] = true
				if found := walk(dep); found != "" {
					return found
				}
			}
		}
		return ""
	}
	return walk(dir)
}

// reaches reports whether to is reachable from from through needs.
func reaches(needs map[string]map[string]bool, from, to string, seen map[string]bool) bool {
	for next := range needs[from] {
		if next == to {
			return true
		}
		if !seen[next] {
			seen[next] = true
			if reaches(needs, next, to, seen) {
				return true
			}
		}
	}
	return false
}

// resolver follows the imports of packages of a module. It caches what it
// reads from the file system: the imports of each directory, the module
// root of each directory, the module path of each root, and which
// directories of the run each plain package reaches.
type resolver struct {
	imports map[string][]string
	roots   map[string]string
	modules map[string]string
	plain   map[string]map[string]bool // nil while being computed
	run     map[string]bool
	// extra are imports of files not written yet, by directory.
	extra map[string][]string
	// lookups counts the uncached file-system lookups, for the test that
	// pins the cost.
	lookups int
}

func newResolver(run map[string]bool) *resolver {
	return &resolver{imports: map[string][]string{}, roots: map[string]string{}, modules: map[string]string{},
		plain: map[string]map[string]bool{}, run: run, extra: map[string][]string{}}
}

// reach returns the directories of the run that dir imports, following the
// imports of packages of dir's module that are not in the run.
func (r *resolver) reach(dir string) (map[string]bool, error) {
	found := map[string]bool{}
	imports, err := r.importsOf(dir)
	if err != nil {
		return nil, err
	}
	for _, path := range imports {
		d := r.moduleDir(path, dir)
		switch {
		case d == "" || d == dir:
		case r.run[d]:
			found[d] = true // its own imports are its own entry
		default:
			through, err := r.reachPlain(d)
			if err != nil {
				return nil, err
			}
			maps.Copy(found, through)
		}
	}
	return found, nil
}

// reachPlain is reach for a package outside the run, computed once. A
// cycle among plain packages, which the compiler refuses anyway, ends the
// search instead of looping.
func (r *resolver) reachPlain(dir string) (map[string]bool, error) {
	if found, ok := r.plain[dir]; ok {
		return found, nil // nil while being computed: a cycle
	}
	r.plain[dir] = nil
	found, err := r.reach(dir)
	if err != nil {
		return nil, err
	}
	r.plain[dir] = found
	return found, nil
}

func (r *resolver) importsOf(dir string) ([]string, error) {
	if imports, ok := r.imports[dir]; ok {
		return imports, nil
	}
	r.lookups++
	imports, err := templgen.PackageImports(dir)
	imports = append(imports, r.extra[dir]...)
	r.imports[dir] = imports
	return imports, err
}

// moduleDir returns the directory of the package path when it belongs to
// the module of the directory from, or "".
func (r *resolver) moduleDir(path, from string) string {
	root := r.moduleRoot(from)
	if root == "" {
		return ""
	}
	module, ok := r.modules[root]
	if !ok {
		r.lookups++
		module, _ = templgen.ImportPath(root)
		r.modules[root] = module
	}
	dir := ""
	switch {
	case module == "":
	case path == module:
		dir = root
	case strings.HasPrefix(path, module+"/"):
		dir = filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(path, module+"/")))
	}
	if dir == "" {
		return ""
	}
	// A directory that holds an imported package exists; only the module
	// root of a path that names none is looked up, and gives "".
	if r.moduleRoot(dir) != root {
		return ""
	}
	return dir
}

// moduleRoot returns the directory of the nearest go.mod at or above dir,
// or "".
func (r *resolver) moduleRoot(dir string) string {
	if root, ok := r.roots[dir]; ok {
		return root
	}
	r.lookups++
	root := ""
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		switch {
		case templgen.IsModuleRoot(dir):
			root = dir
		case filepath.Dir(dir) != dir:
			root = r.moduleRoot(filepath.Dir(dir))
		}
	}
	r.roots[dir] = root
	return root
}
