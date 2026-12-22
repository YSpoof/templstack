package templgen

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/gosrc"
)

// Names of ui's registries: a program panics at start when two
// declarations give one registry the same name. The keys of the handles
// of storage signals (rx.NewMemoryState, NewLocalState, NewSessionState;
// storedhandle.go), of URL state (NewQueryState, NewQueryFlagState) and of
// snapshots (NewSnapshotState) are checked alike, a registry per kind: rx keeps no registry, and a key
// of a kind is one signal, which one handle declares. Procedures, streams and
// resources share one (ui/proc.go addProc); shards (ui/shard.go), forms
// (ui/form.go) and events (ui/event.go) have one each. The generator reads
// the declarations of a package and of the packages of its module it
// imports, directly or not: any program that links the package links them
// all, so a name two of them give one registry is an error here. It sees
// package variables and the top-level statements of func init that call a
// constructor of package ui with a constant name; a name computed at run
// time, a declaration elsewhere in a function, and packages that import
// none of those it generates (two siblings that only main brings together)
// are left to the panic at start.

// registry is the registry of a constructor of package ui, or of a
// handle of package rx, and the kind of what it declares, or "" for any
// other function.
func registry(fn *types.Func) (reg, kind string) {
	switch fn.Pkg().Path() {
	case rxPath:
		if name := storedConstructors[fn.Name()]; name != "" {
			return name + " key", name + " handle"
		}
		switch stateConstructors[fn.Name()] {
		case "Query", "QueryFlag": // one key space
			return "URL state key", "URL state handle"
		case "Snapshot":
			return "Snapshot key", "Snapshot handle"
		}
		return "", ""
	case uiPath:
	default:
		return "", ""
	}
	switch name := fn.Name(); {
	case strings.HasPrefix(name, "NewProc"):
		return "procedure, stream and resource", "procedure"
	case strings.HasPrefix(name, "NewStream"):
		return "procedure, stream and resource", "stream"
	case strings.HasPrefix(name, "NewResource"):
		return "procedure, stream and resource", "resource"
	case strings.HasPrefix(name, "NewShard"):
		return "shard", "shard"
	case name == "NewForm":
		return "form", "form"
	case name == "NewEvent":
		return "event", "event"
	}
	return "", ""
}

// namedAt is the kind of a declaration that gave a name in a registry, and
// where.
type namedAt struct {
	kind string
	at   token.Position
}

// nameClashes returns an error at each declaration of pkg, or of the
// packages of its module it imports, that sources can read, whose constant
// name another declaration among them gave its registry first, naming that
// one by its path under root.
func nameClashes(pkg *gosrc.Package, sources func(*types.Package) (*types.Info, []*ast.File, error), root string) ErrorList {
	var errs ErrorList
	seen := map[[2]string]namedAt{}
	visited := map[string]bool{}
	var visit func(info *types.Info, files []*ast.File, imports []*types.Package)
	visit = func(info *types.Info, files []*ast.File, imports []*types.Package) {
		for _, call := range registeringCalls(files) {
			fn := funcOf(info, call)
			if fn == nil || fn.Pkg() == nil || len(call.Args) == 0 {
				continue
			}
			reg, kind := registry(fn)
			name := info.Types[call.Args[0]].Value
			if reg == "" || name == nil || name.Kind() != constant.String {
				continue
			}
			key, at := [2]string{reg, constant.StringVal(name)}, pkg.Fset.Position(call.Args[0].Pos())
			first, clash := seen[key]
			if !clash {
				seen[key] = namedAt{kind, at}
				continue
			}
			rel, err := filepath.Rel(root, first.at.Filename)
			if err != nil {
				rel = first.at.Filename
			}
			msg := "%s %q has the name of the %s at %s:%d:%d: %s names are unique in a program, which panics at start otherwise; rename one"
			if fn.Pkg().Path() == rxPath {
				msg = "%s %q has the key of the %s at %s:%d:%d: a %s names one signal, which one handle declares; use that handle, or rename one"
			}
			errs = append(errs, Error{File: at.Filename, Line: at.Line, Column: at.Column,
				Msg: fmt.Sprintf(msg, kind, key[1], first.kind, filepath.ToSlash(rel), first.at.Line, first.at.Column, reg)})
		}
		imports = slices.Clone(imports)
		slices.SortFunc(imports, func(a, b *types.Package) int { return strings.Compare(a.Path(), b.Path()) })
		for _, imp := range imports {
			if visited[imp.Path()] {
				continue
			}
			visited[imp.Path()] = true
			if info, files, err := sources(imp); info != nil && err == nil {
				visit(info, files, imp.Imports())
			}
		}
	}
	visited[pkg.Types.Path()] = true
	visit(pkg.Info, pkg.Files, pkg.Types.Imports())
	return errs
}

// registeringCalls returns the calls that set the package variables of files,
// in their declarations and in the top-level statements of func init, in
// source order.
func registeringCalls(files []*ast.File) []*ast.CallExpr {
	var calls []*ast.CallExpr
	add := func(values []ast.Expr) {
		for _, v := range values {
			if call, ok := ast.Unparen(v).(*ast.CallExpr); ok {
				calls = append(calls, call)
			}
		}
	}
	for _, f := range files {
		for _, d := range f.Decls {
			if gd, ok := d.(*ast.GenDecl); ok && gd.Tok == token.VAR {
				for _, spec := range gd.Specs {
					add(spec.(*ast.ValueSpec).Values)
				}
			}
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Name.Name == "init" && fd.Body != nil {
				for _, s := range fd.Body.List {
					if as, ok := s.(*ast.AssignStmt); ok {
						add(as.Rhs)
					}
				}
			}
		}
	}
	return calls
}
