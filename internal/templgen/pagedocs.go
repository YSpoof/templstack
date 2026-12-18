package templgen

import (
	"fmt"
	"go/ast"
	"slices"
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// What belongs to the document (pagemodes.go): a page is placed inside
// the root layout or the framework's default document, which write the
// doctype, html, head and body, ui.Styles and ui.Scripts. A page that
// writes one of them, itself or through a component it calls of its
// package or of another package of the module, is an error at generation:
// the document would be written twice, and ui.Document refuses it at every
// render; a second ui.Scripts would start the runtime twice. A block or a
// view that calls ui.Styles or ui.Scripts stops.

// The messages of what belongs to the document.
const (
	pageUIHead   = "calls ui.%s, which the layout or the framework's document writes: remove it"
	callDocument = "calls %s, which %s (at %s): "
	callUIHead   = "the layout or the framework's document writes it: remove it"
	bareMeant    = "; the old //templstack:page bare is a page without a layout, whose document the framework writes with its scripts: for a page without the runtime write //templstack:page csr=false"
	// The stops of blocks and views.
	stopUIHead      = "calls ui.%s, which belongs to the head of a layout or of the framework's document"
	stopUIComponent = "calls ui.%s, a component of package ui the browser cannot render"
)

// documentPart is what a template writes that belongs to the document:
// what it is, as "writes <html>" or "calls ui.Scripts", its place, and
// whether it is the document itself rather than ui.Styles or ui.Scripts.
type documentPart struct {
	what, where string
	document    bool
}

// uiStop returns the stop of a call of the function name of package ui
// that is no decision, in a block or a view.
func uiStop(name string) string {
	if name == "Styles" || name == "Scripts" {
		return fmt.Sprintf(stopUIHead, name)
	}
	return fmt.Sprintf(stopUIComponent, name)
}

// uiDocumentCall returns Styles or Scripts when n calls that function of
// package ui, else "".
func (r *rewriter) uiDocumentCall(n *parser.TemplElementExpression) string {
	call := r.callAt(n.Expression)
	if call == nil || !isFuncCall(r.pkg.Info, call, uiPath, "Styles", "Scripts") {
		return ""
	}
	return funcOf(r.pkg.Info, call).Name()
}

// documentPart returns the first part of the document that nodes write,
// following the components they call, each entered once; nil for none.
func (r *rewriter) documentPart(nodes []parser.Node, entered map[*parser.HTMLTemplate]bool) *documentPart {
	for _, n := range nodes {
		var found *documentPart
		switch n := n.(type) {
		case *parser.DocType:
			found = &documentPart{"writes a doctype", r.place(n.Range.From), true}
		case *parser.Element:
			switch name := strings.ToLower(n.Name); name {
			case "html", "head", "body":
				found = &documentPart{"writes <" + name + ">", r.place(n.Range.From), true}
			}
		case *parser.TemplElementExpression:
			if name := r.uiDocumentCall(n); name != "" {
				found = &documentPart{"calls ui." + name, r.place(n.Expression.Range.From), false}
			} else if name, p := r.calleeDocument(n, entered); p != nil {
				found = &documentPart{"calls " + name + ", which " + p.what, p.where, p.document}
			}
		}
		if found == nil {
			forBodies(n, nil, func(nodes []parser.Node, _ parser.Node, _ bool) {
				if found == nil {
					found = r.documentPart(nodes, entered)
				}
			})
		}
		if found != nil {
			return found
		}
	}
	return nil
}

// calleeDocument returns the name of the component of the module that n
// calls and the first part of the document it writes, or nil: one of the
// package followed here, one of another package as its generation kept it
// (keepDocument).
func (r *rewriter) calleeDocument(n *parser.TemplElementExpression, entered map[*parser.HTMLTemplate]bool) (string, *documentPart) {
	name := calledName(n)
	if owner, h := r.calledTemplate(n); h != nil {
		if entered[h] {
			return "", nil
		}
		entered[h] = true
		return name, owner.documentPart(h.Children, entered)
	}
	call := r.callAt(n.Expression)
	if call == nil || r.nested[call] != nil || r.f.gen == nil {
		return "", nil
	}
	fn := r.foreignFunc(call)
	if fn == nil {
		return "", nil
	}
	if _, stop := r.foreignForm(fn, name, "", false, call); stop != "" {
		return "", nil // generating its package failed: its own errors tell
	}
	return name, r.f.gen.documents[fn.Pkg().Path()+"."+fn.Name()]
}

// keepDocument keeps, for pages of other packages, the first part of the
// document the template h of the file writes, its place from the module's
// root, rel being its package's directory from there.
func (g *Generator) keepDocument(r *rewriter, h *parser.HTMLTemplate, rel string) {
	p := r.documentPart(h.Children, map[*parser.HTMLTemplate]bool{h: true})
	if p == nil {
		return
	}
	p.where = rooted(rel, p.where)
	g.documents[r.qualified(templateName(h))] = p
}

// documentCallErrors reports, as an error at n, a call of the page
// template whose file is r's that writes a part of the document; bare
// tells a page marked bare.
func (r *rewriter) documentCallErrors(n *parser.TemplElementExpression, bare bool) {
	at := n.Expression.Range.From
	if name := r.uiDocumentCall(n); name != "" {
		r.errs = append(r.errs, r.templateError(at, fmt.Sprintf(pageUIHead, name)))
		return
	}
	name, p := r.calleeDocument(n, map[*parser.HTMLTemplate]bool{})
	switch {
	case p == nil:
	case p.document:
		r.errs = append(r.errs, r.templateError(at, fmt.Sprintf(callDocument, name, p.what, p.where)+pageDocument+bareText(bare)))
	default:
		r.errs = append(r.errs, r.templateError(at, fmt.Sprintf(callDocument, name, p.what, p.where)+callUIHead))
	}
}

// bareText returns bareMeant for a page marked bare, else "".
func bareText(bare bool) string {
	if bare {
		return bareMeant
	}
	return ""
}

// pageBare reports whether the page directive in g has the word bare.
func pageBare(g *ast.CommentGroup) bool { return slices.Contains(pageWords(g), "bare") }
