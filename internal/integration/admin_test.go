package integration

import (
	"net/http"
	"strings"
	"testing"
)

// TestAdminExport: the endpoint below /admin is behind RequireAdmin, which
// hands on the user it let in: signed in, the endpoint answers for ada;
// signed out, the middleware's redirect answers first.
func TestAdminExport(t *testing.T) {
	sameSite := []string{"Sec-Fetch-Site", "same-origin"}
	if rec := serve(t, http.MethodPost, "/admin/export", "", append(sameSite, signInAs(t, "ada")...)...); rec.Code != http.StatusOK || rec.Body.String() != "export for ada\n" {
		t.Errorf("signed in: %d %q", rec.Code, rec.Body)
	}
	if rec := serve(t, http.MethodPost, "/admin/export", "", sameSite...); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/signin?next=%2Fadmin%2Fexport" {
		t.Errorf("signed out: %d %v", rec.Code, rec.Header())
	}
	// A form's post that the middleware turns away returns to the page's
	// path: its query names the form (_form), which is no page's address.
	form := append(sameSite, "Content-Type", "application/x-www-form-urlencoded")
	if rec := serve(t, http.MethodPost, "/admin?_form=account.signOut&a=1", "", form...); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/signin?next=%2Fadmin" {
		t.Errorf("form post signed out: %d %v", rec.Code, rec.Header())
	}
	// A request URI too long to carry as next: sign-in without it.
	for _, path := range []string{"/admin?a=", "/account?a="} {
		if rec := serve(t, http.MethodGet, path+strings.Repeat("a", 4100), ""); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/signin" {
			t.Errorf("%s long: %d %.60v", path, rec.Code, rec.Header())
		}
	}
}
