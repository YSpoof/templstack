package routes

import (
	"slices"
	"strings"
)

// attachment is one path of a //templstack:attach directive: the package,
// and every package below it, belongs to the tree and is served behind
// the middleware of dir.
type attachment struct {
	path  string
	dir   *dir
	where string // file and line, for messages
}

// attachDirective records //templstack:attach PATH..., which belongs above
// the package clause of a file that every build includes. Each path is
// checked (attachProblem) and reported at the directive.
func (t *tree) attachDirective(d *dir, f File, dv directive) {
	switch {
	case dv.pos > f.Syntax.Package:
		t.errorAt(dv.pos, "//templstack:attach must be above the package clause: put it in the comment above package "+f.Syntax.Name.Name)
		return
	case len(dv.args) == 0:
		t.errorAt(dv.pos, "//templstack:attach takes the import paths of the packages to attach: //templstack:attach example.com/app/features/share")
		return
	case !unconstrained(f):
		t.errorAt(dv.pos, "//templstack:attach is in "+f.Name+", which a build constraint or its name leaves out of some builds: "+
			"attachments may not depend on the build; move the directive to a file every build includes")
		return
	}
	for _, p := range dv.args {
		if msg := t.attachProblem(p); msg != "" {
			t.errorAt(dv.pos, "//templstack:attach "+p+": "+msg)
			continue
		}
		t.attaches = append(t.attaches, attachment{path: p, dir: d, where: t.where(d, f.Name, dv.pos)})
	}
}

// attachProblem says why the tree cannot attach the package at p, or "".
func (t *tree) attachProblem(p string) string {
	root := t.dirs[0].ImportPath
	switch {
	case Under(root, p):
		return "the package is at or above the root " + root + ", so the attachment would cover the tree itself"
	case Under(p, root):
		return "the package is already in the tree"
	}
	name, ok := "", false
	if t.config.Package != nil {
		name, ok = t.config.Package(p)
	}
	switch {
	case !ok:
		return "no package of the module has this import path"
	case name == "main":
		return "the package is a command (package main), which cannot be imported"
	case !internalAllowed(p, root):
		return "the package is below an internal directory that does not hold the root, so the root package cannot import it"
	}
	if chain := t.importChain(p, root); chain != nil {
		return "the package imports the root (" + strings.Join(chain, " imports ") + "), so the root package cannot import it"
	}
	for _, a := range t.attaches {
		switch {
		case a.path == p:
			return "the tree attaches it already at " + a.where
		case Under(p, a.path) || Under(a.path, p):
			return "the tree attaches " + a.path + " at " + a.where + ", which is above or below it: attach one of the two"
		}
	}
	return ""
}

// Under reports whether the import path pkg is dir or below it, by path
// segments.
func Under(pkg, dir string) bool {
	rest, ok := strings.CutPrefix(pkg, dir)
	return ok && (rest == "" || rest[0] == '/')
}

// internalAllowed reports whether a package at from may import the package
// at p by the internal rule: every internal element of p's path stands
// below a directory that holds from.
func internalAllowed(p, from string) bool {
	elems := strings.Split(p, "/")
	for i, e := range elems {
		if e == "internal" && !Under(from, strings.Join(elems[:i], "/")) {
			return false
		}
	}
	return true
}

// attachedChain returns the variable of the chain of a's directory, or
// "nil" when no middleware serves it.
func (e *emitter) attachedChain(a attachment) string {
	if v := e.chainVar(a.dir); v != "" {
		return v
	}
	return "nil"
}

// treeImports returns the import paths of packages outside the tree and
// its attachments among closure, sorted, each once: the libraries whose
// expression tables the tree's handler serves when they belong to no tree.
func (t *tree) treeImports(closure []string) []string {
	root := t.dirs[0].ImportPath
	out := slices.DeleteFunc(slices.Clone(closure), func(p string) bool {
		return Under(p, root) || slices.ContainsFunc(t.attaches, func(a attachment) bool { return Under(p, a.path) })
	})
	slices.Sort(out)
	return slices.Compact(out)
}
