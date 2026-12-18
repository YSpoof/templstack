package handlertest_test

import (
	"slices"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/guardbeside"
)

// TestGuardBeside runs the golden tree guardbeside: admin, behind
// RequireAdmin with a layout and an error page, has the parameter directory
// {user}; beside it, {team}/reports has middleware that refuses no one. The
// unknown path /admin/reports/nothing is below both directories. One
// directory answers it, admin/{user}, as the mux prefers the literal
// segment: its error page inside admin's layout, behind admin's
// middleware. The error pages and the middleware are chosen by two
// switches of the handler, which once disagreed there: admin's error page
// and layout rendered behind the middleware of {team}/reports alone, for a
// visitor RequireAdmin refuses.
func TestGuardBeside(t *testing.T) {
	admin := []string{"X-Admin", "1"}
	h := guardbeside.Handler()
	for _, c := range []guarded{
		{"GET", "/admin/ana/profile", nil, 303, "", nil},
		{"GET", "/admin/ana/profile", admin, 200, "admin.Layout{user.Profile ana}", []string{"admin"}},
		{"GET", "/acme/reports", nil, 200, "reports.Index acme", []string{"reports"}},
		// A page of {team}/reports: admin has no page there, so the mux
		// takes admin for a team.
		{"GET", "/admin/reports", nil, 200, "reports.Index admin", []string{"reports"}},
		// Unknown paths below admin: behind its middleware, whatever the
		// directories beside it.
		{"GET", "/admin/reports/nothing", nil, 303, "", nil},
		{"GET", "/admin/reports/nothing", admin, 404, "admin.Layout{admin.Oops 404}", []string{"admin"}},
		{"GET", "/admin/nothing", nil, 303, "", nil},
		{"GET", "/admin/ana/nothing", nil, 303, "", nil},
		// Unknown paths of the directories beside it.
		{"GET", "/acme/reports/nothing", nil, 404, "app.Oops 404", []string{"reports"}},
		{"GET", "/acme/nothing", nil, 404, "app.Oops 404", nil},
	} {
		rec := request(h, c.method, c.path, c.header...)
		chain := rec.Header().Values("X-Chain")
		if rec.Code != c.status || c.body != "" && rec.Body.String() != c.body || !slices.Equal(chain, c.chain) {
			t.Errorf("%s %s %v: %d %q chain %v; want %d %q chain %v", c.method, c.path, c.header, rec.Code, rec.Body, chain, c.status, c.body, c.chain)
		}
	}
}
