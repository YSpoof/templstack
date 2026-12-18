package templgen

import (
	"strings"
	"testing"
)

// TestForeignWrapGuarded generates the route tree testdata/foreignwrap:
// public renders admin/kit, whose code admin's middleware guards, through
// wrap, a package no middleware guards: wrap.Wrap renders kit.Secret
// itself, wrap.Frame renders the value public makes of it, or that a
// resource returns. Every view and block of public that would copy
// kit.Secret's markup stops, naming admin/kit and the middleware (class
// guardedCode, or callee for wrap.Wrap's stop), and public's generated files hold
// none of it; so does a keyed row of kit.SecretRow, whose key a block or
// a view would copy. A component a resource returns is Go's: it reaches no
// view.
func TestForeignWrapGuarded(t *testing.T) {
	const dir = "testdata/foreignwrap"
	const pkg = "github.com/yspoof/templstack/internal/templgen/testdata/foreignwrap/"
	g := NewRun()
	generateIn(t, g, dir+"/admin/kit", dir+"/wrap")
	public, warnings := generateIn(t, g, dir+"/public")
	var src string
	for _, file := range public {
		src += string(file)
	}
	if strings.Contains(src, "secret markup") || strings.Contains(src, `\"secret-\"`) || strings.Contains(src, "RegisterUses(") {
		t.Errorf("public copies admin/kit's code:\n%s", src)
	}
	guarded := "of the package " + pkg + "admin/kit, whose code is behind the middleware of " + pkg + "admin"
	verdicts := g.Verdicts()
	for page, class := range map[string]string{"WrapView": "callee", "ValueView": "guardedCode", "RowView": "guardedCode"} {
		v := verdicts[pkg+"public."+page]
		text := v.Stop[:max(strings.LastIndex(v.Stop, " (at "), 0)]
		if !strings.Contains(v.Stop, guarded+", which does not guard the view of this page") || classOf(text) != class {
			t.Errorf("%s: %q (%s), want the view stopped by admin's middleware (%s)", page, v.Stop, classOf(text), class)
		}
	}
	if v := verdicts[pkg+"public.ResourceView"]; !strings.HasPrefix(v.Stop, "renders secrets.Get(ctx), a component written in Go") {
		t.Errorf("ResourceView: %q, want the value stopped as Go's", v.Stop)
	}
	all := strings.Join(warnings, "\n")
	if strings.Count(all, guarded) != 3 || len(warnings) != 3 {
		t.Errorf("public: want the three blocks stopped by admin's middleware:\n%s", all)
	}
}
