package coherence

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"
)

// entry is one case found in source: the key and the function literal.
// Shared marks a case of the map Shared, whose literal declares shared
// functions and returns the handler under test (handlerOf).
type entry struct {
	Key    string
	Lit    *ast.FuncLit
	Shared bool
}

// discover finds every `"key": func...` element of the package-level
// map[string]any literals. Any other element of such a map is an error,
// because the translator could not see it.
func discover(fset *token.FileSet, files []*ast.File) ([]entry, error) {
	var entries []entry
	var errs []error
	seen := map[string]bool{}
	for _, file := range files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				vs := spec.(*ast.ValueSpec)
				for i, val := range vs.Values {
					lit, ok := val.(*ast.CompositeLit)
					if !ok || types.ExprString(lit.Type) != "map[string]any" {
						continue
					}
					for _, elt := range lit.Elts {
						e, err := entryOf(elt)
						switch {
						case err != nil:
							errs = append(errs, fmt.Errorf("%s: %w", fset.Position(elt.Pos()), err))
						case seen[e.Key]:
							errs = append(errs, fmt.Errorf("%s: duplicate key %q", fset.Position(elt.Pos()), e.Key))
						default:
							seen[e.Key] = true
							e.Shared = vs.Names[i].Name == "Shared"
							entries = append(entries, e)
						}
					}
				}
			}
		}
	}
	return entries, errors.Join(errs...)
}

func entryOf(elt ast.Expr) (entry, error) {
	kv, ok := elt.(*ast.KeyValueExpr)
	if !ok {
		return entry{}, errors.New("map element is not a key-value pair")
	}
	key, ok := kv.Key.(*ast.BasicLit)
	if !ok || key.Kind != token.STRING {
		return entry{}, errors.New("key is not a string literal")
	}
	fn, ok := kv.Value.(*ast.FuncLit)
	if !ok {
		return entry{}, errors.New("value is not a function literal")
	}
	text, err := strconv.Unquote(key.Value)
	return entry{Key: text, Lit: fn}, err
}

// checkKeys fails when the keys found in source and the keys of the compiled
// maps differ, which means a case is invisible to one of the two sides.
func checkKeys(entries []entry, compiled map[string]any) error {
	inSource := map[string]bool{}
	var onlySource, onlyCompiled []string
	for _, e := range entries {
		inSource[e.Key] = true
		if _, ok := compiled[e.Key]; !ok {
			onlySource = append(onlySource, e.Key)
		}
	}
	for key := range compiled {
		if !inSource[key] {
			onlyCompiled = append(onlyCompiled, key)
		}
	}
	if len(onlySource)+len(onlyCompiled) == 0 {
		return nil
	}
	slices.Sort(onlySource)
	slices.Sort(onlyCompiled)
	return fmt.Errorf("case keys differ: only in source [%s], only in compiled maps [%s]",
		strings.Join(onlySource, " "), strings.Join(onlyCompiled, " "))
}

// params lists the parameter identifiers of a literal in order. An unnamed
// parameter appears as nil.
func params(lit *ast.FuncLit) []*ast.Ident {
	var out []*ast.Ident
	for _, field := range lit.Type.Params.List {
		if len(field.Names) == 0 {
			out = append(out, nil)
		}
		out = append(out, field.Names...)
	}
	return out
}

func paramNames(lit *ast.FuncLit) []string {
	var names []string
	for _, id := range params(lit) {
		if id == nil {
			names = append(names, "_")
		} else {
			names = append(names, id.Name)
		}
	}
	return names
}

// returned is the expression of a body that is exactly one `return x`, or nil.
func returned(lit *ast.FuncLit) ast.Expr {
	if len(lit.Body.List) != 1 {
		return nil
	}
	ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	return ret.Results[0]
}

// handlerOf is the function literal a case of the map Shared returns last:
// the handler under test, whose captures are the case literal's
// parameters and whose shared functions are its declarations. It is nil
// for any other body.
func handlerOf(lit *ast.FuncLit) *ast.FuncLit {
	list := lit.Body.List
	if len(list) == 0 {
		return nil
	}
	ret, ok := list[len(list)-1].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	handler, _ := ret.Results[0].(*ast.FuncLit)
	return handler
}
