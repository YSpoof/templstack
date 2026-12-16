package codetest_test

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/codetest/site"
	"github.com/yspoof/templstack/ui/internal/codetest/site/account"
	"github.com/yspoof/templstack/ui/internal/codetest/site/account/admin"
	"github.com/yspoof/templstack/ui/internal/codetest/site/account/users"
	"github.com/yspoof/templstack/ui/internal/codetest/site/kit"
	"github.com/yspoof/templstack/ui/internal/codetest/site/staff"
)

// constants are the strings only one table holds, by group: the directory
// with middleware below the root whose module holds them, "" for exprs.js.
var constants = map[string][]string{
	"":              {site.Constant, kit.Constant},
	"account":       {account.Constant, account.BlockConstant, users.Constant},
	"account/admin": {admin.Constant, admin.OtherConstant},
	"staff":         {staff.Constant},
}

// holds checks that body holds the code of the groups want and of no
// other group.
func holds(t *testing.T, what, body string, want ...string) {
	t.Helper()
	holdsOf(t, constants, what, body, want...)
}

// holdsOf is holds for the constants of another tree, by group.
func holdsOf(t *testing.T, constants map[string][]string, what, body string, want ...string) {
	t.Helper()
	for group, all := range constants {
		for _, constant := range all {
			if strings.Contains(body, constant) != slices.Contains(want, group) {
				t.Errorf("%s: holds %s of group %q: %v", what, constant, group, !slices.Contains(want, group))
			}
		}
	}
}

func TestCodeByGroup(t *testing.T) {
	holds(t, "exprs.js", get(runtimeDir()+"exprs.js").Body.String(), "")
	holds(t, "exprs.js at its plain path", get("/_templstack/exprs.js").Body.String(), "")
	cases := []struct {
		dir, user string
		want      []string
	}{
		// account/users has no middleware of its own: its code is in the
		// module of account.
		{"account", "bob", []string{"account"}},
		{"account/admin", "admin", []string{"account/admin"}},
		{"staff", "staff", []string{"staff"}},
	}
	for _, c := range cases {
		rw := get(moduleURL(c.dir), as(c.user))
		if rw.Code != http.StatusOK {
			t.Fatalf("module of %s for %s: %d %s", c.dir, c.user, rw.Code, rw.Body)
		}
		holds(t, "module of "+c.dir, rw.Body.String(), c.want...)
	}
	if rw := get(moduleURL("account/users"), as("bob")); rw.Code != http.StatusNotFound {
		t.Errorf("a directory without middleware of its own has no module: %d", rw.Code)
	}
}

func TestModuleOfARefusedVisitor(t *testing.T) {
	for _, edit := range []func(*http.Request){as(""), func(r *http.Request) { r.Header.Set("X-Templstack-Request", "1") }} {
		rw := get(moduleURL("account"), edit)
		if rw.Code != http.StatusSeeOther || rw.Header().Get("Location") != "/signin" || rw.Header().Get("X-Templstack-Redirect") != "" {
			t.Errorf("signed out: %d %v, want the middleware's 303 as written", rw.Code, rw.Header())
		}
		holds(t, "refused module of account", rw.Body.String())
	}
	// The middleware of account/admin refuses with a page of its own.
	rw := get(moduleURL("account/admin"), as("bob"))
	if rw.Code != http.StatusOK || !strings.HasPrefix(rw.Header().Get("Content-Type"), "text/html") {
		t.Errorf("not an admin: %d %v, want the refusal page", rw.Code, rw.Header())
	}
	holds(t, "refused module of account/admin", rw.Body.String())
	rw = get(moduleURL("staff"), as("admin"))
	if rw.Code != http.StatusForbidden || strings.Contains(rw.Body.String(), staff.Constant) {
		t.Errorf("not staff: %d %q", rw.Code, rw.Body)
	}
}

func TestModuleAnswer(t *testing.T) {
	before := account.Runs.Load()
	rw := get(moduleURL("account"), as("bob"))
	if runs := account.Runs.Load() - before; runs != 1 {
		t.Errorf("the middleware ran %d times, want once", runs)
	}
	h := rw.Header()
	if h.Get("Content-Type") != "text/javascript; charset=utf-8" || h.Get("Cache-Control") != "private, no-cache" || h.Get("ETag") == "" || h.Get("Vary") != "Accept-Encoding" {
		t.Errorf("headers: %v", h)
	}
	if gz := get(moduleURL("account"), as("bob"), func(r *http.Request) { r.Header.Set("Accept-Encoding", "gzip") }); gz.Header().Get("Content-Encoding") != "gzip" {
		t.Errorf("not compressed: %v", gz.Header())
	}
	etag := func(r *http.Request) { r.Header.Set("If-None-Match", h.Get("ETag")) }
	if again := get(moduleURL("account"), as("bob"), etag); again.Code != http.StatusNotModified {
		t.Errorf("revalidation: %d", again.Code)
	}
	if again := get(moduleURL("account"), as(""), etag); again.Code != http.StatusSeeOther {
		t.Errorf("revalidation signed out: %d, want the middleware's answer", again.Code)
	}
	if head := fetch(http.MethodHead, moduleURL("account"), as("bob")); head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Errorf("HEAD: %d %d bytes", head.Code, head.Body.Len())
	}
	if post := fetch(http.MethodPost, moduleURL("account"), as("bob")); post.Code != http.StatusMethodNotAllowed || post.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("POST: %d %v", post.Code, post.Header())
	}
	// A middleware that set no-store, in any case, keeps it, and is offered
	// no ETag to revalidate with: the module is sent whole every time.
	staffModule := get(moduleURL("staff"), as("staff"))
	if staffModule.Header().Get("Cache-Control") != "Private, No-Store" || staffModule.Header().Get("ETag") != "" {
		t.Errorf("staff: %v", staffModule.Header())
	}
	revalidate := func(r *http.Request) { r.Header.Set("If-None-Match", h.Get("ETag")) }
	for _, gzip := range []string{"", "gzip"} {
		encoding := func(r *http.Request) { r.Header.Set("Accept-Encoding", gzip) }
		again := get(moduleURL("staff"), as("staff"), encoding, revalidate, func(r *http.Request) { r.Header.Set("If-None-Match", `"x", *`) })
		if again.Code != http.StatusOK || again.Header().Get("ETag") != "" || again.Body.Len() == 0 {
			t.Errorf("staff, If-None-Match *, encoding %q: %d %v", gzip, again.Code, again.Header())
		}
	}
}

func TestUnknownModule(t *testing.T) {
	for _, target := range []string{
		runtimeDir() + "code-000000000000000000000000.js",
		"/_templstack/" + moduleOf("account"), // only in the runtime directory
	} {
		rw := get(target, as("admin"))
		if rw.Code != http.StatusNotFound || rw.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: %d %v", target, rw.Code, rw.Header())
		}
	}
}

func TestWorkerListsNoModule(t *testing.T) {
	body := get("/_templstack/serviceWorkerBuild.js").Body.String()
	if !regexp.MustCompile(`/exprs-[0-9a-f]{24}\.js"`).MatchString(body) || strings.Contains(body, "code-") {
		t.Errorf("worker build module: %s", body)
	}
}
