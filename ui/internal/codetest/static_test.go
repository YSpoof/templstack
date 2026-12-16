package codetest_test

import (
	"slices"
	"strings"
	"testing"
)

// The rule is decided by the translated code a render uses, entry by entry:
// a static component of a guarded package (no handler, signal or reactive
// attribute) renders anywhere, also when the package, and the file it is
// in, hold code elsewhere; a component with a handler of that package, of
// either file, fails outside the chain.
func TestStaticComponentsOfAGuardedPackage(t *testing.T) {
	for _, name := range []string{"adminIcon", "adminLogo"} {
		log := len(logs.String())
		rw := get("/leak/"+name, as(""))
		body := rw.Body.String()
		if rw.Code != 200 || !strings.Contains(body, "<svg") || strings.Contains(body, "code-") {
			t.Errorf("%s on a public page: %d %s", name, rw.Code, body)
		}
		if got := logs.String()[log:]; got != "" {
			t.Errorf("%s on a public page logged %q", name, got)
		}
	}
	log := len(logs.String())
	if rw := get("/leak/adminOther", as("admin")); rw.Code != 500 {
		t.Errorf("a handler of the package's other file on a public page: %d", rw.Code)
	}
	if !strings.Contains(strings.ReplaceAll(logs.String()[log:], `\"`, `"`), ruleMessage("account/admin/other.go", "account/admin")) {
		t.Errorf("log: %q", logs.String()[log:])
	}
}

// A helper package directly under a root without middleware is public: its
// code is in exprs.js, and pages behind middleware and outside it use it.
func TestHelperUnderAPublicRoot(t *testing.T) {
	for _, c := range []struct {
		target, user string
		want         []string
	}{
		{"/", "", nil},
		{"/leak/kit", "", nil},
		{"/account", "bob", []string{moduleOf("account")}},
	} {
		rw := get(c.target, as(c.user))
		if got := tableCode(t, rw.Body.String()); rw.Code != 200 || !strings.Contains(rw.Body.String(), ">kit<") || !slices.Equal(got, c.want) {
			t.Errorf("%s: %d, loads %v, want %v", c.target, rw.Code, got, c.want)
		}
	}
}
