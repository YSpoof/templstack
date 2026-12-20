package templgen

import (
	"fmt"
	"go/ast"
	"go/token"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/gosrc"
)

// The rewrite of a package runs in phases, each over every file of the
// package before the next, so that a block or a page's view may call a
// component of another file: that file's markers are rewritten, and its
// blocks built, before the call is.
//
//  1. newRewriter: the marker calls, in their generated forms, then the
//     password inputs of the package (passwords) and the paths its
//     generic field helpers leave to their callers (helperPaths), and the
//     rows of a type parameter its generic components bind (rowBinds);
//  2. buildBlocks: the blocks;
//  3. checkPages: the verdicts and views of the pages;
//  4. assemble: the generated Go.

// rewriteAll runs the first three phases over list, the files of one
// package, pkg, whose import path is pkgPath, and returns their rewriters,
// in the order of list, for assemble; key gives each file's table key.
func rewriteAll(list []*file, pkg *gosrc.Package, pkgPath string, key func(*file) string, where func(token.Pos) string) []*rewriter {
	pf := &packageForms{owners: map[string]*rewriter{}, forms: map[formKey]*componentForm{}, passwordStops: map[*ast.CallExpr]string{}}
	rs := make([]*rewriter, len(list))
	for i, f := range list {
		rs[i] = f.newRewriter(pkg, pkgPath, key(f), where, pf)
	}
	passwords(rs)
	helperPaths(rs)
	rowBinds(rs)
	for _, r := range rs {
		r.buildBlocks()
	}
	for _, r := range rs {
		r.checkPages()
	}
	return rs
}

// buildBlocks builds the file's blocks.
func (r *rewriter) buildBlocks() {
	if r.clean {
		r.edits = append(r.edits, r.blocks()...)
		r.warnStale()
	}
}

// checkPages judges the file's pages and builds their views, after every
// block of the package is built: a block in a page, or in a component it
// calls, is written by reference.
func (r *rewriter) checkPages() {
	if !r.clean {
		return
	}
	f := r.f
	f.verdicts, f.views = r.pageChecks(r.pkgPath)
	if f.collect || slices.ContainsFunc(f.verdicts, judged) {
		f.stops = r.templateStops(r.pkgPath)
	}
	if registerViews {
		r.views = f.views
		r.edits = append(r.edits, r.viewRecords()...)
	}
	// A read in a marker call of a block is in that call's text.
	kept := outside(r.reads, append(slices.Clone(r.edits), r.formCalls...))
	for _, e := range kept {
		r.follow(e.start)
	}
	r.edits = append(r.edits, kept...)
	r.publishedFields(f.views)
}

// judged reports whether the universal rule needs the stops of the page of
// v: one that stops, or that //templstack:server keeps on the server.
func judged(v Verdict) bool { return v.Stop != "" && v.Stop != StopNoRuntime }

// assemble returns the file's generated Go with every marker call in its
// generated form and, when any expression was translated, the expression
// table registered in an init function; its errors; and its warnings, those
// about markers that stay as they are among them. A file without markers
// is returned unchanged.
func (r *rewriter) assemble() (src []byte, errs, warns ErrorList) {
	f := r.f
	if r.ast == nil {
		return nil, r.errs, nil
	}
	edits, forms := r.edits, r.formCalls
	r.fileRegistrations()
	r.rowWarnings()
	r.liveReads()
	// The wrappers go first: an insertion applies before an edit at its
	// offset.
	edits = append(append(append(r.foreignSpreads(), r.renderKeyEdits()...), r.stateEdits()...), edits...)
	r.queries()
	r.refAttrs()
	r.islandChildren()
	// A form call inside a rewritten marker call is in that call's text.
	edits = append(edits, slices.DeleteFunc(forms, func(e edit) bool {
		return slices.ContainsFunc(edits, func(m edit) bool { return m.start <= e.start && e.end <= m.end })
	})...)
	f.edits, f.table = nil, ""
	if len(r.errs) > 0 || len(r.table) == 0 && len(edits) == 0 && r.filesInit == "" && r.passwordsInit == "" {
		return f.src, r.errs, r.warns
	}
	if len(r.table) == 0 && len(edits) == 0 {
		return r.filesOnly(), nil, r.warns
	}
	edits = append(append(r.unusedImports(), edits...), r.ownImports())
	out := apply(f.src, edits)
	f.edits = edits
	switch {
	case len(r.table) > 0:
		f.table = "[" + strings.Join(r.table, ", ") + "]"
		out = fmt.Appendf(out, "\n// init registers the JavaScript of the reactive expressions of %s, and the types of their captures.\n"+
			"func init() {\n\ttemplstackui.RegisterScript(%q, %s)\n\t%s.RegisterCaptures(%q, [][]string{%s})\n%s%s}\n",
			path.Base(f.templPath), r.key, strconv.Quote(f.table), refAlias, r.key, strings.Join(r.types, ", "), r.viewRegistrations(), r.usesRegistration())
	case len(r.views) > 0:
		out = fmt.Appendf(out, "\n// init registers the views of the pages of %s.\nfunc init() {\n%s%s}\n", path.Base(f.templPath), r.viewRegistrations(), r.usesRegistration())
	}
	return append(append(out, r.filesInit...), r.passwordsInit...), nil, r.warns
}
