package main

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// The gate on the server: what an anonymous visitor reaches (the two public
// pages, each with its own form, and nothing else, code modules included),
// and what a signed-in one does.

// forms holds every form of the tree, by name, with values it accepts.
var forms = map[string]struct {
	handle any
	values url.Values
}{
	"gate.signIn":    {signInForm, url.Values{"Name": {"ada"}, "Password": {"secret"}}},
	"gate.subscribe": {subscribe, url.Values{"Email": {"ada@example.com"}}},
	"gate.rename":    {renameForm, url.Values{"Name": {"grace"}}},
}

// modulePreload matches the address of a code module in a page's preload link.
var modulePreload = regexp.MustCompile(`<link rel="modulepreload" href="([^"]*/code-[0-9a-f]{24}\.js)"`)

// signedIn returns a client of a visitor signed in as ada, through the form.
func signedIn(t *testing.T) *uitest.Client {
	t.Helper()
	c := uitest.New(t, Handler())
	if answer := c.Submit("/login", signInForm, forms["gate.signIn"].values); answer.Status != http.StatusSeeOther || answer.Redirect() != "/" {
		t.Fatalf("sign in: %d %v", answer.Status, answer.Header)
	}
	return c
}

// stored returns a copy of the store.
func stored() map[string]string {
	sessions.Lock()
	defer sessions.Unlock()
	return maps.Clone(sessions.names)
}

// TestAnonymousPages: every page loaded by an anonymous visitor but the two
// public ones is sent to /login; so is every other spelling of a public
// path, since the gate compares r.URL.Path exactly.
func TestAnonymousPages(t *testing.T) {
	c := uitest.New(t, Handler())
	for _, path := range []string{"/", "/?x=1", "/nothing", "/login/", "/login/x", "/LOGIN", "/welcome/"} {
		if answer := c.Get(path); answer.Status != http.StatusSeeOther || answer.Redirect() != "/login" {
			t.Errorf("%s: %d %v", path, answer.Status, answer.Header)
		}
	}
	for _, path := range []string{"/login", "/welcome", "/welcome?thanks=true"} {
		if answer := c.Get(path); answer.Status != http.StatusOK {
			t.Errorf("%s: %d", path, answer.Status)
		}
	}
	// The runtime's navigation gets the redirect in the form it follows.
	if answer := c.Navigate("/"); answer.Status != http.StatusNoContent || answer.Redirect() != "/login" {
		t.Errorf("navigation to /: %d %v", answer.Status, answer.Header)
	}
}

// TestPublicPageModes: /login (csr=false) loads no runtime and names no
// module; /welcome (the default mode) loads the runtime and preloads the
// root's module, which the gate refuses to the same visitor.
func TestPublicPageModes(t *testing.T) {
	c := uitest.New(t, Handler())
	if body := c.Get("/login").Body; strings.Contains(body, "<script") || strings.Contains(body, "/_templstack/runtime-") {
		t.Errorf("/login loads the runtime:\n%s", body)
	}
	welcome := c.Get("/welcome").Body
	found := modulePreload.FindStringSubmatch(welcome)
	if !strings.Contains(welcome, "<script") || found == nil {
		t.Fatalf("/welcome names no code module:\n%s", welcome)
	}
	if answer := c.Get(found[1]); answer.Status != http.StatusUnauthorized || answer.Body != "" {
		t.Errorf("the module /welcome names, anonymous: %d %q", answer.Status, answer.Body)
	}
}

// TestCodeModule: the root's module, whose address a signed-in page names,
// answers the code to that visitor and the gate's 401 to an anonymous one.
func TestCodeModule(t *testing.T) {
	in := signedIn(t)
	found := modulePreload.FindStringSubmatch(in.Get("/").Body)
	if found == nil {
		t.Fatal("/ names no code module")
	}
	module := found[1]
	if answer := in.Get(module); answer.Status != http.StatusOK || !strings.Contains(answer.Body, "renameForm.error") {
		t.Errorf("signed in: %d %v %.200s", answer.Status, answer.Header, answer.Body)
	}
	if answer := uitest.New(t, Handler()).Get(module); answer.Status != http.StatusUnauthorized || answer.Body != "" {
		t.Errorf("anonymous: %d %v %q", answer.Status, answer.Header, answer.Body)
	}
}

// TestResourcesRefuseAnonymous: no resource answers an anonymous visitor.
func TestResourcesRefuseAnonymous(t *testing.T) {
	c := uitest.New(t, Handler())
	resources := c.Resources()
	if len(resources) == 0 {
		t.Fatal("no resource listed")
	}
	for _, r := range resources {
		if a := c.ResourceByName(r.Name, r.ZeroArgs()...); a.Status != http.StatusUnauthorized {
			t.Errorf("%s: %d", r.Name, a.Status)
		}
	}
	if a := c.Call(signOutProc); a.Status != http.StatusUnauthorized {
		t.Errorf("procedure gate.signOut: %d", a.Status)
	}
}

// TestFormsAtPublicPages: at each public page an anonymous visitor may post
// that page's own form and no other; the form of the signed-in page never
// runs there.
func TestFormsAtPublicPages(t *testing.T) {
	for path, own := range public {
		for name, form := range forms {
			before := stored()
			answer := uitest.New(t, Handler()).Submit(path, form.handle, form.values)
			admitted := answer.Status == http.StatusSeeOther
			if want := name == own[0]; admitted != want || (!want && (answer.Status != http.StatusUnauthorized || answer.Body != "")) {
				t.Errorf("%s at %s: %d %q", name, path, answer.Status, answer.Body)
			}
			if name == "gate.rename" && !maps.Equal(stored(), before) {
				t.Errorf("gate.rename ran at %s", path)
			}
		}
	}
	// A POST without _form names no form of the page: refused, as the
	// framework would refuse it (405) behind a gate that admitted it.
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("Name=ada&Password=secret"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Sec-Fetch-Site", "same-origin")
	if answer := uitest.New(t, Handler()).Do(request); answer.Status != http.StatusUnauthorized {
		t.Errorf("POST /login without _form: %d", answer.Status)
	}
}

// TestPublicForms: the public forms, without JavaScript: a failure is the
// page again with 422, the field's error and the input, never the password;
// a success a 303.
func TestPublicForms(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Submit("/login", signInForm, url.Values{"Name": {"ada"}, "Password": {"wrong"}})
	page := answer.Clean()
	for _, want := range []string{`<span class="passwordError">is wrong</span>`, `name="Name" value="ada"`} {
		if answer.Status != http.StatusUnprocessableEntity || !strings.Contains(page, want) {
			t.Errorf("wrong password: %d, lacks %s:\n%s", answer.Status, want, page)
		}
	}
	if strings.Contains(page, `value="wrong"`) || strings.Contains(answer.Body, "<script") {
		t.Errorf("wrong password: the password given back, or a script:\n%s", page)
	}
	if c.Cookie("session") != "" {
		t.Error("wrong password: a session started")
	}

	answer = c.Submit("/welcome", subscribe, url.Values{"Email": {"nope"}})
	page = answer.Clean()
	for _, want := range []string{`<span class="emailError">is no address</span>`, `value="nope"`} {
		if answer.Status != http.StatusUnprocessableEntity || !strings.Contains(page, want) {
			t.Errorf("bad address: %d, lacks %s:\n%s", answer.Status, want, page)
		}
	}
	if answer := c.Submit("/welcome", subscribe, forms["gate.subscribe"].values); answer.Status != http.StatusSeeOther || answer.Redirect() != "/welcome?thanks=true" {
		t.Errorf("good address: %d %v", answer.Status, answer.Header)
	}
	if page := c.Get("/welcome?thanks=true").Clean(); !strings.Contains(page, `<p class="thanks">Subscribed.</p>`) {
		t.Errorf("thanks:\n%s", page)
	}
}

// TestSignedIn: / shows the visitor in the root layout's frame; the rename
// form changes the name; the sign-out ends the session and /login says so.
func TestSignedIn(t *testing.T) {
	c := signedIn(t)
	answer := c.Get("/")
	if page := answer.Clean(); answer.Status != http.StatusOK || !strings.Contains(page, `Signed in as <b class="who">ada</b>.`) || !strings.Contains(page, `class="signOut"`) {
		t.Errorf("/: %d\n%s", answer.Status, page)
	}
	if answer := c.Submit("/", renameForm, url.Values{"Name": {"grace"}}); answer.Status != http.StatusSeeOther || answer.Redirect() != "/" {
		t.Errorf("rename: %d %v", answer.Status, answer.Header)
	}
	if page := c.Get("/").Clean(); !strings.Contains(page, `<b class="who">grace</b>`) {
		t.Errorf("after rename:\n%s", page)
	}
	if answer := c.Submit("/", renameForm, url.Values{"Name": {" "}}, uitest.InPlace()); answer.FormErrors()["Name"] == "" {
		t.Errorf("empty name: %d %q", answer.Status, answer.Body)
	}
	if answer := c.Call(signOutProc); answer.Status != http.StatusNoContent || answer.Redirect() != "/login" {
		t.Errorf("sign out: %d %v", answer.Status, answer.Header)
	}
	if page := c.Get("/login").Clean(); !strings.Contains(page, `<p class="flash" role="status">Signed out.</p>`) {
		t.Errorf("/login after the sign-out:\n%s", page)
	}
	if answer := c.Get("/"); answer.Status != http.StatusSeeOther {
		t.Errorf("/ after the sign-out: %d", answer.Status)
	}
}

// headDigest matches the head digest a page announces.
var headDigest = regexp.MustCompile(`data-templstack-head="([^"]*)"`)

// TestSignOutFlashInPlace: the sign-out through the runtime's requests, as
// a browser makes them: the procedure's redirect, the fetch of /login
// (csr=false) naming the head of / on screen, which is answered "load as a
// document" and leaves the flash, then the document load, which shows it
// once.
func TestSignOutFlashInPlace(t *testing.T) {
	c := signedIn(t)
	m := headDigest.FindStringSubmatch(c.Get("/").Body)
	if m == nil {
		t.Fatal("/ announces no head digest")
	}
	if answer := c.Call(signOutProc); answer.Status != http.StatusNoContent || answer.Redirect() != "/login" {
		t.Fatalf("sign out: %d %v", answer.Status, answer.Header)
	}
	c.Header.Set("X-Templstack-Head", m[1])
	answer := c.Navigate("/login")
	c.Header.Del("X-Templstack-Head")
	if answer.Status != http.StatusNoContent || answer.Body != "" || answer.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("the fetch of /login: %d %v\n%s", answer.Status, answer.Header, answer.Body)
	}
	flash := `<p class="flash" role="status">Signed out.</p>`
	if page := c.Get("/login").Clean(); !strings.Contains(page, flash) {
		t.Errorf("/login after the sign-out:\n%s", page)
	}
	if page := c.Get("/login").Clean(); strings.Contains(page, flash) {
		t.Errorf("/login again shows the flash:\n%s", page)
	}
}
