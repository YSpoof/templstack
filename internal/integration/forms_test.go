package integration

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// The forms with the rest of the application: the sign-in and the
// sign-out without JavaScript, through the guard, the session and the
// policy, as a browser with JavaScript off does; a theme kept in a cookie
// by a form; a session started and ended by forms.

// TestSignInWithoutJavaScript signs in as a plain HTTP client does: it
// follows redirects, keeps cookies and posts the form as a browser
// without JavaScript, with no header of the runtime.
func TestSignInWithoutJavaScript(t *testing.T) {
	server := httptest.NewTLSServer(app())
	defer server.Close()
	jar, _ := cookiejar.New(nil)
	client := server.Client()
	client.Jar = jar
	get := func(path string) (*http.Response, string) {
		t.Helper()
		res, err := client.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		return res, string(body)
	}
	// The guard sends the visitor to the sign-in page, with the page to
	// return to.
	res, body := get("/account")
	if res.Request.URL.Path != "/signin" || res.Request.URL.Query().Get("next") != "/account" || !strings.Contains(body, `action="/signin?next=%2Faccount&amp;_form=integration.signIn"`) {
		t.Fatalf("guard: %s\n%s", res.Request.URL, body)
	}
	post := func(action string, form url.Values) (*http.Response, string) {
		t.Helper()
		r, _ := http.NewRequest(http.MethodPost, server.URL+action, strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", server.URL) // as a browser posting its own page's form
		res, err := client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		return res, string(body)
	}
	action := "/signin?next=%2Faccount&_form=integration.signIn"
	res, body = post(action, url.Values{"Name": {"ada"}, "Password": {"wrong"}, "Next": {"/account"}})
	if res.StatusCode != 422 || !strings.Contains(body, "Wrong password.") {
		t.Errorf("wrong password: %d\n%s", res.StatusCode, body)
	}
	res, body = post(action, url.Values{"Name": {"ada"}, "Password": {"secret"}, "Next": {"/account"}})
	if res.StatusCode != 200 || res.Request.URL.Path != "/account" || !strings.Contains(body, `Signed in as <b class="who">ada</b>`) {
		t.Fatalf("sign in: %d %s\n%s", res.StatusCode, res.Request.URL, body)
	}
	// Sign out, the form of the account page.
	res, body = post("/account?_form=account.signOut", nil)
	if res.Request.URL.Path != "/signin" {
		t.Errorf("sign out: %d %s", res.StatusCode, res.Request.URL)
	}
	if res, _ := get("/account"); res.Request.URL.Path != "/signin" {
		t.Errorf("after the sign-out: %s", res.Request.URL)
	}
}

// TestThemeCookie: the theme form sets a cookie the pages read; a value it
// refuses sets nothing.
func TestThemeCookie(t *testing.T) {
	if rec := serve(t, http.MethodGet, "/theme", ""); !strings.Contains(rec.Body.String(), "theme is light") {
		t.Errorf("default: %s", rec.Body)
	}
	rec := serve(t, http.MethodPost, "/theme?_form=integration.theme", "Theme=dark", fromForm...)
	set := rec.Result().Header.Values("Set-Cookie")
	if rec.Code != http.StatusNoContent || rec.Header().Get("X-Templstack-Redirect") != "/theme" || len(set) != 1 || !strings.HasPrefix(set[0], "__Host-theme=dark; Path=/; Max-Age=31536000;") {
		t.Fatalf("set: %d %v", rec.Code, rec.Header())
	}
	if rec := serve(t, http.MethodGet, "/theme", "", "Cookie", "__Host-theme=dark"); !strings.Contains(rec.Body.String(), "theme is dark") {
		t.Errorf("read back: %s", rec.Body)
	}
	if rec := serve(t, http.MethodPost, "/theme?_form=integration.theme", "Theme=blue", fromForm...); rec.Code != 422 || len(rec.Result().Header.Values("Set-Cookie")) != 0 {
		t.Errorf("refused value: %d %v", rec.Code, rec.Header())
	}
}

// TestSessionByForms: the sign-in form starts a new session, replacing the
// one the visitor had, without JavaScript and with it; the sign-out form
// ends it.
func TestSessionByForms(t *testing.T) {
	signInDocument := func(cookie []string) *httptest.ResponseRecorder {
		return serve(t, http.MethodPost, "/signin?_form=integration.signIn", signInBody("ada", "secret", "/account"), append(fromDocument, cookie...)...)
	}
	first := signInDocument(nil)
	set := first.Result().Header.Values("Set-Cookie")
	if first.Code != http.StatusSeeOther || len(set) != 1 || !sessionCookie.MatchString(set[0]) {
		t.Fatalf("sign in: %d %q", first.Code, set)
	}
	old := []string{"Cookie", strings.SplitN(set[0], ";", 2)[0]}
	again := signInDocument(old).Result().Header.Values("Set-Cookie")
	if len(again) != 1 || again[0] == set[0] {
		t.Fatalf("sign in again: %q, want a new token", again)
	}
	if rec := serve(t, http.MethodGet, "/account", "", old...); rec.Code != http.StatusSeeOther {
		t.Errorf("the replaced session still signs in: %d", rec.Code)
	}
	current := []string{"Cookie", strings.SplitN(again[0], ";", 2)[0]}
	out := serve(t, http.MethodPost, "/account?_form=account.signOut", "", append(fromDocument, current...)...)
	if got := out.Result().Header.Values("Set-Cookie"); out.Code != http.StatusSeeOther || len(got) != 1 || !strings.HasPrefix(got[0], "__Host-session=; Path=/; Max-Age=0;") {
		t.Errorf("sign out: %d %q", out.Code, got)
	}
	if rec := serve(t, http.MethodGet, "/account", "", current...); rec.Code != http.StatusSeeOther {
		t.Errorf("signed out, the cookie still signs in: %d", rec.Code)
	}
}
