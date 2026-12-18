package templgen

import (
	"go/ast"
	"go/types"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/transpile"
)

// Files of sets: SET.URL(NAME) in a template, SET a package variable of
// type *ui.FileSet and NAME a constant, is $.file(ID) in the browser
// (internal/transpile files.go). The file that writes the call registers
// the pair from an init of its own, as
//
//	templstackui.RegisterFile("ID", assets.Static, "logo.png", "PKGPATH/app.templ:18:23")
//
// when its browser code names it: its table, its pages' views, or the form
// of one of its components, which other files and packages copy. The server
// writes the address of each file into the modules whose code names it
// (ui/fileurls.go), and the registration checks at start-up that the set
// has the file. A NAME that is not constant is refused by the translator.

// fileRegistrations sets r.filesInit: the init of the file that registers
// each file of a set its browser code names, or "". The forms of the
// components that write such a call are built here, before keepForms
// keeps them, with the errors and warnings of the build dropped as there.
func (r *rewriter) fileRegistrations() {
	var lines, code []string
	seen := map[string]bool{}
	for _, n := range r.f.t.Nodes {
		h, ok := n.(*parser.HTMLTemplate)
		if !ok || templateName(h) == "" {
			continue
		}
		fd := r.templateDecl(h)
		calls := r.fileCalls(fd)
		if len(calls) == 0 {
			continue
		}
		if code == nil {
			code = append([]string{strings.Join(r.table, "")}, r.viewSources()...)
		}
		code = append(code, r.formSources(h)...)
		for _, c := range calls {
			if !seen[c.id] && slices.ContainsFunc(code, func(s string) bool { return strings.Contains(s, `$.file("`+c.id+`")`) }) {
				seen[c.id] = true
				lines = append(lines, c.line(r))
			}
		}
	}
	if len(lines) > 0 {
		r.filesInit = "\n// init registers the files of sets that the browser code of " + path.Base(r.f.templPath) + " names.\nfunc init() {\n" + strings.Join(lines, "") + "}\n"
	}
}

// filesOnly returns the file's Go when its only changes are r.filesInit
// and r.passwordsInit: templ's, with the import of ui/gen, those of the
// packages of the password inputs' types, and those inits.
func (r *rewriter) filesOnly() []byte {
	end := r.importsEnd()
	r.f.edits = []edit{{end, end, "\n\nimport templstackui \"" + genPath + "\"" + r.handleImportLines()}}
	return append(append(apply(r.f.src, r.f.edits), r.filesInit...), r.passwordsInit...)
}

// fileCall is a call SET.URL(NAME) with a constant NAME: its identity, the
// set as the call writes it, NAME and the call.
type fileCall struct {
	id, set, name string
	call          *ast.CallExpr
}

// fileCalls returns the calls of fd, a template's function, that name a
// file of a set by a constant name.
func (r *rewriter) fileCalls(fd *ast.FuncDecl) []fileCall {
	var calls []fileCall
	if fd == nil {
		return nil
	}
	ast.Inspect(fd, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if set, name, isConst, ok := transpile.FileURL(r.pkg.Info, c); ok && isConst {
			calls = append(calls, fileCall{transpile.FileID(set, name), types.ExprString(ast.Unparen(c.Fun).(*ast.SelectorExpr).X), name, c})
		}
		return true
	})
	return calls
}

// line returns the registration of c in the file of r.
func (c fileCall) line(r *rewriter) string {
	return "\ttemplstackui.RegisterFile(" + strconv.Quote(c.id) + ", " + c.set + ", " + strconv.Quote(c.name) + ", " +
		strconv.Quote(path.Join(r.pkgPath, r.where(c.call.Pos()))) + ")\n"
}

// viewSources returns the sources of the views of the file's pages.
func (r *rewriter) viewSources() []string {
	sources := make([]string, len(r.views))
	for i, v := range r.views {
		sources[i] = v.source
	}
	return sources
}

// formSources returns the sources of the forms of the template h, a
// block's and a view's, that build.
func (r *rewriter) formSources(h *parser.HTMLTemplate) []string {
	var sources []string
	errs, warns := len(r.errs), len(r.warns)
	for _, page := range []bool{false, true} {
		if f := r.keptForm(formKey{r.qualified(templateName(h)), page}, h, componentBody(r, h)); f.stop == nil {
			sources = append(sources, f.source)
		}
	}
	r.errs, r.warns = r.errs[:errs], r.warns[:warns]
	return sources
}
