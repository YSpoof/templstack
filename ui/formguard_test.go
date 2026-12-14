package ui_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
	"github.com/yspoof/templstack/ui/internal/mwtest/admin"
	"github.com/yspoof/templstack/ui/internal/mwtest/shared"
)

// A form is guarded by the chain of the package that created it, as a
// procedure is: it is submitted only on a page whose request ran that
// chain, and rendered only there.

// formPage is a page that renders form's attributes, registered as the
// generated handler registers a page for POST: behind the form checks,
// then behind chain.
func formPage(chain *gen.Middleware, form any) http.Handler {
	page := ui.Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			ref.FormRef(ctx, form)
			_, err := io.WriteString(w, "page")
			return err
		})
	})
	h := gen.Behind(chain, page)
	post := gen.FormPost(h)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			post.ServeHTTP(w, r)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// submitForm posts a URL-encoded body as a program does: no Origin and no
// Sec-Fetch-Site; user and runtime add X-User and the runtime's header.
func submitForm(h http.Handler, target, user string, runtime bool) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, target, strings.NewReader("What=all"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if user != "" {
		r.Header.Set("X-User", user)
	}
	if runtime {
		r.Header.Set("X-Templstack-Request", "1")
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	return rw
}

func TestGuardedForm(t *testing.T) {
	guarded := formPage(adminChain, admin.Purge)
	open := formPage(nil, admin.Purge)
	// A guarded form posted to a page outside its chain: 404 before the
	// body is read, the function not run, with or without a user.
	admin.PurgeRuns.Store(0)
	for _, user := range []string{"", "ana"} {
		if rw := submitForm(open, "/about?_form=mw.admin.purge", user, false); rw.Code != http.StatusNotFound {
			t.Errorf("on an unguarded page, user %q: %d %q", user, rw.Code, rw.Body)
		}
	}
	if rw := submitForm(formPage(publicChain, admin.Purge), "/public?_form=mw.admin.purge", "ana", false); rw.Code != http.StatusNotFound {
		t.Errorf("behind another chain: %d", rw.Code)
	}
	if admin.PurgeRuns.Load() != 0 {
		t.Fatalf("the function ran %d times outside its chain", admin.PurgeRuns.Load())
	}
	// On its own page: behind the guard, for both kinds of submission.
	for _, runtime := range []bool{false, true} {
		rw := submitForm(guarded, "/admin?_form=mw.admin.purge", "ana", runtime)
		to := rw.Header().Get("Location")
		if runtime {
			to = rw.Header().Get("X-Templstack-Redirect")
		}
		if want := map[bool]int{false: 303, true: 204}[runtime]; rw.Code != want || to != "/admin" {
			t.Errorf("signed in, runtime %v: %d %v", runtime, rw.Code, rw.Header())
		}
		rw = submitForm(guarded, "/admin?_form=mw.admin.purge", "", runtime)
		to = rw.Header().Get("Location")
		if runtime {
			to = rw.Header().Get("X-Templstack-Redirect")
		}
		if want := map[bool]int{false: 303, true: 204}[runtime]; rw.Code != want || to != "/signin" {
			t.Errorf("signed out, runtime %v: %d %v", runtime, rw.Code, rw.Header())
		}
		if rw := submitForm(guarded, "/admin?_form=mw.admin.purge", "forbidden", runtime); rw.Code != http.StatusForbidden {
			t.Errorf("forbidden, runtime %v: %d", runtime, rw.Code)
		}
	}
	if got := admin.PurgeRuns.Load(); got != 2 {
		t.Errorf("the function ran %d times, want 2 (signed in)", got)
	}
	// A form of an unguarded package: on any page.
	shared.OpenRuns.Store(0)
	if rw := submitForm(formPage(nil, shared.OpenForm), "/about?_form=mw.shared.openForm", "", false); rw.Code != http.StatusSeeOther || shared.OpenRuns.Load() != 1 {
		t.Errorf("open form: %d, %d runs", rw.Code, shared.OpenRuns.Load())
	}
	if rw := submitForm(formPage(adminChain, shared.OpenForm), "/admin?_form=mw.shared.openForm", "ana", false); rw.Code != http.StatusSeeOther {
		t.Errorf("open form on a guarded page: %d", rw.Code)
	}
}

// A guarded form rendered on a page outside its chain fails the render,
// where its author sees it.
func TestGuardedFormRendered(t *testing.T) {
	log := captureLog(t)
	rw := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/about", nil)
	formPage(nil, admin.Purge).ServeHTTP(rw, r)
	if rw.Code != http.StatusInternalServerError || !strings.Contains(log.String(), "mw.admin.purge") {
		t.Errorf("%d %q, log %q", rw.Code, rw.Body, log)
	}
	r = httptest.NewRequest(http.MethodGet, "/admin", nil)
	r.Header.Set("X-User", "ana")
	rw = httptest.NewRecorder()
	formPage(adminChain, admin.Purge).ServeHTTP(rw, r)
	if rw.Code != http.StatusOK {
		t.Errorf("on its page: %d %q", rw.Code, rw.Body)
	}
}
