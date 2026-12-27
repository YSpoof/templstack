package templgen

import (
	"go/ast"
	"go/constant"
	"strconv"

	"github.com/yspoof/templstack/internal/render"
)

// keep rewrites Keep(names...) to KeepRef(ctx, names...), which writes the
// render's token into data-templstack-keep. Each name is a string constant
// the list form keeps; the generator refuses any other here, at its
// position.
func (r *rewriter) keep(call *ast.CallExpr) (string, bool) {
	if r.spread(call) == nil {
		r.errorAt(call.Pos(), "Keep can only be spread directly into an element, as <video id=\"intro\" { Keep()... }>")
		return "", false
	}
	if call.Ellipsis.IsValid() {
		r.errorAt(call.Ellipsis, "Keep takes its attribute names written out, as Keep(\"class\", \"open\"), not a slice")
		return "", false
	}
	args := []string{"ctx"}
	for _, name := range call.Args {
		if !r.constantName(name, "attribute name of Keep", "class") {
			return "", false
		}
		v := constant.StringVal(r.pkg.Info.Types[name].Value)
		if !render.KeepName(v) {
			r.errorAt(name.Pos(), "Keep cannot keep the attribute "+strconv.Quote(v)+": it keeps class, hidden, open, aria-* but aria-current, and data-* but the framework's (data-ts..., data-templstack...)")
			return "", false
		}
		args = append(args, r.text(name)) // not its value, which may depend on the build target
	}
	if !r.ctx(call) {
		return "", false
	}
	return r.form("KeepRef", "", args...), true
}
