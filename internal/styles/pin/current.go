package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"slices"
	"strconv"
)

// describe says which release was taken for the version asked for, and
// when it was published: a two-part version takes the newest patch, which
// the output names.
func describe(repo, asked string, r release) string {
	line := fmt.Sprintf("%s %s, published %s", repo, r.Tag, r.Published)
	if r.Tag != asked {
		line += fmt.Sprintf(" (the newest patch of %s)", asked)
	}
	return line
}

// unchanged fails when the version stays and a sum changed: a published
// release does not change, so a different sum means the download or the
// digest was replaced.
func unchanged(name string, old, new pins) error {
	if old.Version != new.Version {
		return nil
	}
	for _, asset := range slices.Sorted(maps.Keys(new.Sums)) {
		if was, ok := old.Sums[asset]; ok && was != "" && was != new.Sums[asset] {
			return fmt.Errorf("%s %s: the sha256 of %s changed from %s to %s, but the version did not; refusing to pin it", name, new.Version, asset, was, new.Sums[asset])
		}
	}
	return nil
}

// readPins reads the versions and sums of the pins file at path.
func readPins(path string) (tailwind, daisyui pins, err error) {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		return pins{}, pins{}, err
	}
	tailwind.Sums, daisyui.Sums = map[string]string{}, map[string]string{}
	str := func(e ast.Expr) string {
		if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			s, _ := strconv.Unquote(lit.Value)
			return s
		}
		return ""
	}
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			v, ok := spec.(*ast.ValueSpec)
			if !ok || len(v.Names) != 1 || len(v.Values) != 1 {
				continue
			}
			switch v.Names[0].Name {
			case "tailwindVersion":
				tailwind.Version = str(v.Values[0])
			case "daisyuiVersion":
				daisyui.Version = str(v.Values[0])
			case "tailwindSums", "daisyuiSums":
				sums := tailwind.Sums
				if v.Names[0].Name == "daisyuiSums" {
					sums = daisyui.Sums
				}
				if lit, ok := v.Values[0].(*ast.CompositeLit); ok {
					for _, elt := range lit.Elts {
						if kv, ok := elt.(*ast.KeyValueExpr); ok {
							sums[str(kv.Key)] = str(kv.Value)
						}
					}
				}
			}
		}
	}
	return tailwind, daisyui, nil
}
