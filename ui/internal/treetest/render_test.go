package treetest_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/treetest/components"
	"github.com/yspoof/templstack/ui/internal/treetest/desktopkit"
	"github.com/yspoof/templstack/ui/internal/treetest/features/ban"
	"github.com/yspoof/templstack/ui/internal/treetest/features/misc"
	"github.com/yspoof/templstack/ui/internal/treetest/features/share"
	"github.com/yspoof/templstack/ui/internal/treetest/lan"
	"github.com/yspoof/templstack/ui/internal/treetest/web"
	"github.com/yspoof/templstack/ui/internal/treetest/web/admin"
)

// view returns a component that renders f with its context.
func view(f func(ctx context.Context, w io.Writer) error) func() templ.Component {
	return func() templ.Component { return templ.ComponentFunc(f) }
}

// renders checks the status of GET path through h and, for a failure,
// that the log of the request holds message.
func renders(t *testing.T, what string, h http.Handler, path string, status int, message string) {
	t.Helper()
	start := len(logs.String())
	rw := get(h, path)
	logged := logs.String()[start:]
	if rw.Code != status || message != "" && !strings.Contains(logged, message) {
		t.Errorf("%s: %d, log %q; want %d and %q", what, rw.Code, logged, status, message)
	}
}

func TestPlacementOfOtherTreesDeclarations(t *testing.T) {
	web.Views["misc"] = misc.Stats.Component
	lan.Views["adminstats"] = admin.Stats.Component
	lan.Views["form"] = view(func(ctx context.Context, w io.Writer) error {
		ref.FormRef(ctx, admin.Purge) // panics when refused
		return nil
	})
	lan.Views["capture"] = func() templ.Component { return ref.TextRef("1a1a.0", "x", admin.Ban) }
	renders(t, "shard of no tree on a page of web", webH, "/t/misc", 500, `ui: shard \"misc.stats\" is not served by this route tree; attach its package with //templstack:attach`)
	another := ": it belongs to route tree " + web.Path + ", and a declaration is served by one tree only; move it to a package of this tree, or to a package this tree attaches"
	renders(t, "shard of web on a page of lan", lanH, "/t/adminstats", 500, `ui: shard \"admin.stats\" is not served by this route tree`+another)
	renders(t, "form of web on a page of lan", lanH, "/t/form", 500, `ui: form \"admin.purge\" is not served by this route tree`+another)
	lan.Views["banlist"] = ban.List.Component
	renders(t, "shard attached to web on a page of lan", lanH, "/t/banlist", 500, `ui: shard \"ban.list\" is not served by this route tree`+another)
	renders(t, "captured procedure of web", lanH, "/t/capture", 200, "")
	if rw := call(lanH, "admin.ban", signedIn); rw.Code != 404 {
		t.Errorf("call of the captured admin.ban through lan: %d, want 404", rw.Code)
	}
	// The same shard on its own tree's page behind its middleware.
	web.Views["adminstats"] = admin.Stats.Component
	if rw := send(webH, http.MethodGet, "/admin/t/adminstats", "", "", signedIn); rw.Code != 200 {
		t.Errorf("admin.stats on /admin: %d", rw.Code)
	}
}

func TestExpressionTablesNotServedAtRender(t *testing.T) {
	lan.Views["panel"] = admin.Panel
	lan.Views["desktopkit"] = desktopkit.Live
	lan.Views["share"] = share.Live
	lan.Views["components"] = components.Live
	lan.Views["own"] = lan.Live
	renders(t, "component of web on lan", lanH, "/t/panel", 500, "ui: the expressions of adad are not served by this route tree")
	renders(t, "library lan does not import", lanH, "/t/desktopkit", 500, "ui: the expressions of d0d0 are not served by this route tree")
	renders(t, "library attached to web", lanH, "/t/share", 500, "ui: the expressions of 5a5a are not served by this route tree")
	renders(t, "library of both trees on lan", lanH, "/t/components", 200, "")
	renders(t, "own table", lanH, "/t/own", 200, "")
	web.Views["desktopkit"] = desktopkit.Live
	web.Views["share"] = share.Live
	web.Views["components"] = components.Live
	web.Views["lan"] = lan.Live
	renders(t, "library web imports", webH, "/t/desktopkit", 200, "")
	renders(t, "attached package", webH, "/t/share", 200, "")
	renders(t, "library of both trees on web", webH, "/t/components", 200, "")
	renders(t, "component of lan on web", webH, "/t/lan", 500, "ui: the expressions of 1a1a are not served by this route tree")
}

// A render without a request skips the tree checks; the middleware check
// of a placed shard still applies.
func TestRendersWithoutARequest(t *testing.T) {
	for name, c := range map[string]templ.Component{
		"shard of the root": web.Clock.Component(),
		"shard of no tree":  misc.Stats.Component(),
		"marker of web":     admin.Panel(),
		"marker of lan":     lan.Live(),
	} {
		var b strings.Builder
		if err := c.Render(ui.NewContext(context.Background()), &b); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := admin.Stats.Component().Render(ui.NewContext(context.Background()), io.Discard); err == nil || !strings.Contains(err.Error(), "behind the middleware") {
		t.Errorf("shard behind middleware without a request: %v, want the middleware check", err)
	}
}
